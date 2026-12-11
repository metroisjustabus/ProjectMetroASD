package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie  = "__Host-metro_session"
	sessionEntropy = 32
	preLifetime    = 10 * time.Minute
	idleLifetime   = 30 * time.Minute
	sessionExpiry  = 8 * time.Hour
	passwordCost   = 10
	maxPassword    = 72
	maxAuthBody    = 8 << 10
)

type AuthSettings struct {
	WebOrigin    string
	TicketingURL string
	// NotificationURL is the Notification service origin (spec 029); empty answers 503.
	NotificationURL string
	JWTSecret       string
}

type Auth struct {
	store        *store.Store
	clock        func() time.Time
	origin       string
	dummyHash    []byte
	limits       authLimiter
	ticketing    ticketingClient
	notification ticketingClient
	publisher    EventPublisher
	pending      sync.WaitGroup
}

func NewAuth(db *store.Store, settings AuthSettings, clock func() time.Time) (*Auth, error) {
	auth := &Auth{store: db, clock: clock}
	auth.ticketing = newTicketingClient(nil, []byte(settings.JWTSecret))
	if settings.TicketingURL != "" {
		u, err := url.Parse(settings.TicketingURL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") ||
			u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return nil, errors.New("TICKETING_URL must be an HTTP service origin")
		}
		auth.ticketing = newTicketingClient(u, []byte(settings.JWTSecret))
	}
	auth.notification = newServiceClient(nil, []byte(settings.JWTSecret), notificationUnavailable)
	if settings.NotificationURL != "" {
		u, err := url.Parse(settings.NotificationURL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") ||
			u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return nil, errors.New("NOTIFICATION_URL must be an HTTP service origin")
		}
		auth.notification = newServiceClient(u, []byte(settings.JWTSecret), notificationUnavailable)
	}
	if settings.WebOrigin == "" && settings.JWTSecret == "" {
		return auth, nil
	}
	u, err := url.Parse(settings.WebOrigin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
		u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return nil, errors.New("AUTH_WEB_ORIGIN must be an HTTPS origin")
	}
	if len(settings.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	auth.origin = u.Scheme + "://" + u.Host
	auth.dummyHash, err = bcrypt.GenerateFromPassword([]byte("unassigned credential for timing"), passwordCost)
	if err != nil {
		return nil, err
	}
	return auth, nil
}

func (h *Auth) Register(router *gin.RouterGroup) {
	group := router.Group("/auth", noStore, h.authAvailable)
	group.GET("/csrf", h.csrf)
	group.POST("/signup", h.signup)
	group.POST("/login", h.login)
	group.GET("/session", h.session)
	group.POST("/logout", h.logout)
	h.registerDisruptionWrites(router)
	h.registerNetworkManagement(router)

	ticketing := router.Group("/ticketing")
	ticketing.GET("/ticket-types", h.catalog)
	ticketing.GET("/validations", noStore, h.authAvailable, h.validationHistory)
	ticketing.POST("/validations", noStore, h.authAvailable, h.validateTicket)
	ticketing.GET("/tickets/me", noStore, h.authAvailable, h.wallet)
	ticketing.POST("/tickets", noStore, h.authAvailable, h.purchase)
	h.registerNotification(router)
}

func (h *Auth) CleanupSessions(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := h.store.DeleteExpiredSessions(ctx, h.now(), idleLifetime); err != nil && ctx.Err() == nil {
				slog.Warn("Auth session cleanup failed")
			}
		}
	}
}

// ProvisionStaff creates the staff account from server configuration (MI-05). It is called at startup
// by the development, test and production profiles. An existing account keeps its password.
func (h *Auth) ProvisionStaff(ctx context.Context, email, password string) error {
	email = normalizeEmail(email)
	if !validEmail(email) || !validNewPassword(password) {
		return errors.New("invalid staff account settings")
	}
	return h.createUser(ctx, email, password, store.RoleStaff)
}

func (h *Auth) now() time.Time {
	return h.clock().UTC().Truncate(time.Second)
}

func noStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Next()
}

func (h *Auth) authAvailable(c *gin.Context) {
	if h.origin == "" {
		c.Abort()
		writeError(c, http.StatusServiceUnavailable, "auth_unavailable", "Authentication is unavailable")
		return
	}
	c.Next()
}

func authFailure(c *gin.Context) {
	requestLogger(c, slog.Default()).Error("Core authentication operation failed", "route", c.FullPath())
	writeError(c, http.StatusInternalServerError, "internal_error", "Could not complete the request")
}

func csrfDenied(c *gin.Context) {
	requestLogger(c, slog.Default()).Info("Auth request rejected", "reason", "csrf_check", "route", c.FullPath())
	writeError(c, http.StatusForbidden, "invalid_csrf", "Refresh the form and try again")
}

func unauthenticated(c *gin.Context) {
	writeError(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue")
}

func opaqueToken() (string, error) {
	var raw [sessionEntropy]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

func sessionHash(id string) string {
	hash := sha256.Sum256([]byte(id))
	return hex.EncodeToString(hash[:])
}

func sessionTokenValid(id string) bool {
	if len(id) != base64.RawURLEncoding.EncodedLen(sessionEntropy) {
		return false
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(id)
	return err == nil && len(raw) == sessionEntropy
}

func createSession(userID string, now time.Time, lifetime time.Duration) (string, store.AuthSession, error) {
	id, err := opaqueToken()
	if err != nil {
		return "", store.AuthSession{}, err
	}
	csrf, err := opaqueToken()
	if err != nil {
		return "", store.AuthSession{}, err
	}
	return id, store.AuthSession{
		IDHash: sessionHash(id), UserID: userID, CSRFToken: csrf,
		CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(lifetime),
	}, nil
}

func setSessionCookie(c *gin.Context, id string, expires time.Time, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: sessionCookie, Value: id, Path: "/", Expires: expires, MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func (h *Auth) loadSession(c *gin.Context) (store.AuthSession, error) {
	cookie, err := c.Request.Cookie(sessionCookie)
	if err != nil || !sessionTokenValid(cookie.Value) {
		return store.AuthSession{}, store.ErrNotFound
	}
	session, err := h.store.AuthSession(c.Request.Context(), sessionHash(cookie.Value))
	if err != nil {
		return session, err
	}
	now := h.now()
	if !now.Before(session.ExpiresAt) || (session.UserID != "" && !now.Before(session.LastSeenAt.Add(idleLifetime))) {
		return store.AuthSession{}, store.ErrNotFound
	}
	return session, nil
}

func (h *Auth) csrf(c *gin.Context) {
	session, err := h.loadSession(c)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"csrf_token": session.CSRFToken})
		return
	case !errors.Is(err, store.ErrNotFound):
		authFailure(c)
		return
	}
	if !h.withinLimit(c, "csrf-ip", clientNetwork(c), 30) {
		return
	}
	now := h.now()
	id, session, err := createSession("", now, preLifetime)
	if err != nil || h.store.CreatePreSession(c.Request.Context(), session) != nil {
		authFailure(c)
		return
	}
	setSessionCookie(c, id, session.ExpiresAt, int(preLifetime/time.Second))
	c.JSON(http.StatusOK, gin.H{"csrf_token": session.CSRFToken})
}

func (h *Auth) checkCSRF(c *gin.Context, session store.AuthSession) bool {
	origins := c.Request.Header.Values("Origin")
	tokens := c.Request.Header.Values("X-CSRF-Token")
	if len(origins) != 1 || origins[0] != h.origin || len(tokens) != 1 ||
		subtle.ConstantTimeCompare([]byte(session.CSRFToken), []byte(tokens[0])) != 1 {
		csrfDenied(c)
		return false
	}
	return true
}

func (h *Auth) preSession(c *gin.Context) (store.AuthSession, bool) {
	session, err := h.loadSession(c)
	switch {
	case err == nil && session.UserID == "":
		return session, h.checkCSRF(c, session)
	case err == nil || errors.Is(err, store.ErrNotFound):
		csrfDenied(c)
	default:
		authFailure(c)
	}
	return store.AuthSession{}, false
}

func (h *Auth) requireSession(c *gin.Context) (store.AuthSession, bool) {
	session, err := h.loadSession(c)
	switch {
	case err == nil && session.UserID != "":
		return session, true
	case err == nil || errors.Is(err, store.ErrNotFound):
		unauthenticated(c)
	default:
		authFailure(c)
	}
	return store.AuthSession{}, false
}

func (h *Auth) touch(c *gin.Context, session *store.AuthSession) bool {
	now := h.now()
	err := h.store.TouchSession(c.Request.Context(), session.IDHash, now, idleLifetime)
	switch {
	case err == nil:
		if session.LastSeenAt.Before(now) {
			session.LastSeenAt = now
		}
		return true
	case errors.Is(err, store.ErrNotFound):
		unauthenticated(c)
	default:
		authFailure(c)
	}
	return false
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func normalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func validEmail(email string) bool {
	if len(email) == 0 || len(email) > 254 {
		return false
	}
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && address.Name == ""
}

func validNewPassword(password string) bool {
	return len(password) <= maxPassword && utf8.RuneCountInString(password) >= 15
}

func jsonContentType(c *gin.Context) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	return err == nil && mediaType == "application/json"
}

func decodeAuthRequest(c *gin.Context, input any) bool {
	if !jsonContentType(c) {
		writeError(c, http.StatusBadRequest, "invalid_input", "Send one JSON object with the required fields")
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAuthBody)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeError(c, http.StatusBadRequest, "invalid_input", "Send one JSON object with the required fields")
		return false
	}
	return true
}

func (h *Auth) createUser(ctx context.Context, email, password, role string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	if err != nil {
		return err
	}
	return h.store.CreateUser(ctx, store.User{
		ID: uuid.NewString(), Email: email, PasswordHash: string(hash), Role: role,
	}, h.now())
}

func (h *Auth) signup(c *gin.Context) {
	if _, ok := h.preSession(c); !ok || !h.withinLimit(c, "signup-ip", clientNetwork(c), 5) {
		return
	}
	var input credentials
	if !decodeAuthRequest(c, &input) {
		return
	}
	email := normalizeEmail(input.Email)
	if !validEmail(email) || !validNewPassword(input.Password) {
		writeError(c, http.StatusBadRequest, "invalid_registration", "Enter a valid email and a password of at least 15 characters and at most 72 bytes")
		return
	}
	if err := h.createUser(c.Request.Context(), email, input.Password, store.RolePassenger); err != nil {
		authFailure(c)
		return
	}
	requestLogger(c, slog.Default()).Info("Registration request processed")
	c.JSON(http.StatusOK, gin.H{"message": "Registration request processed. You can try to sign in."})
}

func (h *Auth) login(c *gin.Context) {
	pre, ok := h.preSession(c)
	if !ok {
		return
	}
	ok, left, wait := h.attempt(c, "login-ip", clientNetwork(c), 30)
	if !ok {
		return
	}
	var input credentials
	if !decodeAuthRequest(c, &input) {
		return
	}
	email := normalizeEmail(input.Email)
	if !validEmail(email) || len(input.Password) == 0 || len(input.Password) > maxPassword {
		loginDenied(c, left, wait)
		return
	}
	ok, emailLeft, emailWait := h.attempt(c, "login-email", email, 5)
	if !ok {
		return
	}
	if emailLeft < left {
		left, wait = emailLeft, emailWait
	}
	user, err := h.store.UserByEmail(c.Request.Context(), email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		authFailure(c)
		return
	}
	hash := h.dummyHash
	if err == nil {
		hash = []byte(user.PasswordHash)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(input.Password)) != nil || user.ID == "" {
		loginDenied(c, left, wait)
		return
	}

	now := h.now()
	id, session, err := createSession(user.ID, now, sessionExpiry)
	if err != nil {
		authFailure(c)
		return
	}
	err = h.store.AuthenticateSession(c.Request.Context(), pre.IDHash, session)
	switch {
	case errors.Is(err, store.ErrNotFound):
		csrfDenied(c)
	case err != nil:
		authFailure(c)
	default:
		setSessionCookie(c, id, session.ExpiresAt, int(sessionExpiry/time.Second))
		requestLogger(c, slog.Default()).Info("Login accepted")
		c.JSON(http.StatusOK, gin.H{"user_id": user.ID, "role": user.Role})
	}
}

// loginDenied tells the client how many attempts are left before sign-in is blocked, and when the
// last one is used, how long the block lasts (spec 038, LA-01, LA-03). The counter is per email
// address whether or not the account exists, so the response does not reveal accounts (LA-02).
func loginDenied(c *gin.Context, left int, wait time.Duration) {
	requestLogger(c, slog.Default()).Info("Login rejected", "reason", "invalid_credentials", "attempts_left", left)
	body := gin.H{"error": "invalid_credentials", "message": "Email or password is incorrect", "attempts_left": left}
	if left == 0 {
		body["retry_after_seconds"] = retrySeconds(wait)
	}
	c.JSON(http.StatusUnauthorized, body)
}

func (h *Auth) session(c *gin.Context) {
	session, ok := h.requireSession(c)
	if ok && h.touch(c, &session) {
		c.JSON(http.StatusOK, gin.H{"user_id": session.UserID, "role": session.Role})
	}
}

func (h *Auth) logout(c *gin.Context) {
	session, ok := h.requireSession(c)
	if !ok || !h.checkCSRF(c, session) {
		return
	}
	if err := h.store.DeleteSession(c.Request.Context(), session.IDHash); err != nil {
		authFailure(c)
		return
	}
	setSessionCookie(c, "", time.Unix(1, 0).UTC(), -1)
	requestLogger(c, slog.Default()).Info("Logout accepted")
	c.Status(http.StatusNoContent)
}
