package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

const (
	serviceTokenTTL   = 2 * time.Minute
	maxTicketReply    = 1 << 20
	ticketTimeout     = 4 * time.Second
	validationTimeout = 9 * time.Second
	ticketBackoff     = 100 * time.Millisecond
)

// ticketingClient forwards a request to another service with the service token. It serves
// Ticketing and, since spec 029, Notification; unavailable answers that service's 503.
type ticketingClient struct {
	base        *url.URL
	http        *http.Client
	secret      []byte
	unavailable func(*gin.Context)
}

func newTicketingClient(base *url.URL, secret []byte) ticketingClient {
	return newServiceClient(base, secret, ticketingUnavailable)
}

func newServiceClient(base *url.URL, secret []byte, unavailable func(*gin.Context)) ticketingClient {
	return ticketingClient{
		base: base, secret: secret, unavailable: unavailable,
		http: &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// serviceToken is used solely on the Core-to-Ticketing connection (NFR6).
func (h *Auth) serviceToken(session store.AuthSession) (string, error) {
	now := h.now()
	expiry := now.Add(serviceTokenTTL)
	for _, limit := range []time.Time{session.ExpiresAt, session.LastSeenAt.Add(idleLifetime)} {
		if limit.Before(expiry) {
			expiry = limit
		}
	}
	if !now.Before(expiry) {
		return "", store.ErrNotFound
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": session.UserID, "role": session.Role, "exp": expiry.Unix(),
	})
	return token.SignedString(h.ticketing.secret)
}

func (h *Auth) catalog(c *gin.Context) {
	h.ticketing.forward(c, "/api/ticket-types", nil, nil, "", "")
}

func (h *Auth) requirePassenger(c *gin.Context) (store.AuthSession, bool) {
	session, ok := h.requireSession(c)
	if !ok {
		return session, false
	}
	if session.Role != store.RolePassenger {
		writeError(c, http.StatusForbidden, "forbidden", "This operation requires a passenger account")
		return session, false
	}
	return session, true
}

func (h *Auth) wallet(c *gin.Context) {
	session, ok := h.requirePassenger(c)
	if ok {
		h.forwardSession(c, &session, "/api/tickets/me", nil, nil, "")
	}
}

func (h *Auth) purchase(c *gin.Context) {
	session, ok := h.requirePassenger(c)
	if !ok || !h.checkCSRF(c, session) {
		return
	}
	keys := c.Request.Header.Values("Idempotency-Key")
	if len(keys) != 1 || strings.TrimSpace(keys[0]) == "" || len(keys[0]) > 128 {
		writeError(c, http.StatusBadRequest, "invalid_idempotency_key", "A valid Idempotency-Key is required")
		return
	}
	var order struct {
		TicketTypeID string `json:"ticket_type_id"`
	}
	if !decodeAuthRequest(c, &order) {
		return
	}
	if strings.TrimSpace(order.TicketTypeID) == "" {
		writeError(c, http.StatusBadRequest, "invalid_ticket_type", "Choose a ticket type")
		return
	}
	body, err := json.Marshal(order)
	if err != nil {
		authFailure(c)
		return
	}
	h.forwardSession(c, &session, "/api/tickets", nil, body, keys[0])
}

// FR14: preserve Staff inspection through the same-origin Core session.
func (h *Auth) validationHistory(c *gin.Context) {
	session, ok := h.requireSession(c)
	if !ok {
		return
	}
	if session.Role != store.RoleStaff {
		writeError(c, http.StatusForbidden, "forbidden", "This operation requires a staff account")
		return
	}
	query := make(url.Values)
	for _, name := range []string{"ticket_id", "trip_instance_id"} {
		if value := c.Query(name); value != "" {
			query.Set(name, value)
		}
	}
	h.forwardSession(c, &session, "/api/validations", query, nil, "")
}

// FR13/NFR3: the same-origin Staff session authorizes the real Ticketing validation.
// Ticketing owns the idempotency key and transaction; Core only forwards the exact attempt.
func (h *Auth) validateTicket(c *gin.Context) {
	session, ok := h.requireSession(c)
	if !ok {
		return
	}
	if session.Role != store.RoleStaff {
		writeError(c, http.StatusForbidden, "forbidden", "This operation requires a staff account")
		return
	}
	if !h.checkCSRF(c, session) {
		return
	}
	keys := c.Request.Header.Values("Idempotency-Key")
	if len(keys) != 1 || strings.TrimSpace(keys[0]) == "" || len(keys[0]) > 128 {
		writeError(c, http.StatusBadRequest, "invalid_idempotency_key", "A valid Idempotency-Key is required")
		return
	}
	var input struct {
		TicketID       string  `json:"ticket_id"`
		TripInstanceID string  `json:"trip_instance_id"`
		StopID         *string `json:"stop_id,omitempty"`
	}
	if !decodeAuthRequest(c, &input) {
		return
	}
	if _, err := uuid.Parse(input.TicketID); err != nil || len(input.TicketID) != 36 || strings.TrimSpace(input.TripInstanceID) == "" {
		writeError(c, http.StatusBadRequest, "invalid_input", "Choose a valid ticket and trip")
		return
	}
	body, err := json.Marshal(input)
	if err != nil {
		authFailure(c)
		return
	}
	h.forwardSession(c, &session, "/api/validations", nil, body, keys[0])
}

func (h *Auth) forwardSession(c *gin.Context, session *store.AuthSession, path string, query url.Values, body []byte, key string) {
	h.forwardSessionTo(c, h.ticketing, session, path, query, body, key)
}

func (h *Auth) forwardSessionTo(c *gin.Context, client ticketingClient, session *store.AuthSession, path string, query url.Values, body []byte, key string) {
	if client.base == nil {
		client.unavailable(c)
		return
	}
	if !h.touch(c, session) {
		return
	}
	token, err := h.serviceToken(*session)
	switch {
	case errors.Is(err, store.ErrNotFound):
		unauthenticated(c)
	case err != nil:
		authFailure(c)
	default:
		client.forward(c, path, query, body, token, key)
	}
}

func (t ticketingClient) forward(c *gin.Context, path string, query url.Values, body []byte, token, key string) {
	if t.base == nil {
		t.unavailable(c)
		return
	}
	target := *t.base
	target.Path = path
	target.RawPath = ""
	target.RawQuery = query.Encode()
	timeout := ticketTimeout
	// NFR2: validation may confirm the trip with Core through Ticketing's bounded retries.
	if path == "/api/validations" && c.Request.Method == http.MethodPost {
		timeout = validationTimeout
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, c.Request.Method, target.String(), bytes.NewReader(body))
	if err != nil {
		t.unavailable(c)
		return
	}
	request.Header.Set("Accept", "application/json")
	if len(body) > 0 {
		request.Header.Set("Content-Type", "application/json")
		if key != "" {
			request.Header.Set("Idempotency-Key", key)
		}
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := t.send(request)
	if err != nil {
		t.unavailable(c)
		return
	}
	defer response.Body.Close()
	status := response.StatusCode
	if status >= 500 || (status >= 300 && status < 400) {
		t.unavailable(c)
		return
	}
	if status == http.StatusNoContent {
		c.Status(status)
		return
	}
	result, err := io.ReadAll(io.LimitReader(response.Body, maxTicketReply+1))
	if err != nil || len(result) > maxTicketReply || !json.Valid(result) {
		t.unavailable(c)
		return
	}
	c.Data(status, "application/json", result)
}

// NFR2 / NFR3: retry once within the same deadline, with the original purchase key.
func (t ticketingClient) send(request *http.Request) (*http.Response, error) {
	response, err := t.http.Do(request)
	if err == nil && response.StatusCode != http.StatusBadGateway &&
		response.StatusCode != http.StatusServiceUnavailable && response.StatusCode != http.StatusGatewayTimeout {
		return response, nil
	}
	if response != nil {
		response.Body.Close()
	}
	ctx := request.Context()
	timer := time.NewTimer(ticketBackoff)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
	}
	retry := request.Clone(ctx)
	retry.Body, err = request.GetBody()
	if err != nil {
		return nil, err
	}
	return t.http.Do(retry)
}

func ticketingUnavailable(c *gin.Context) {
	writeError(c, http.StatusServiceUnavailable, "ticketing_unavailable", "Ticketing is temporarily unavailable")
}
