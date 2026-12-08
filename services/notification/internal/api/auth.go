package api

// Same token format as Ticketing (decision D3 of spec 003): HS256 with JWT_SECRET, claims sub,
// role, exp. Copied, not imported: services never share code (NFR4).

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Roles carried in the JWT "role" claim (FR1).
const (
	RolePassenger = "PASSENGER"
	RoleStaff     = "STAFF"
)

const (
	ctxUserID = "userID"
	ctxRole   = "role"
)

type claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// authenticate verifies "Authorization: Bearer <JWT>" (HS256, JWT_SECRET, claims sub/role/exp,
// decision D3) and stores the user id and role in the context. Any failure is 401.
// The user id always comes from the token, never from the request (AGENTS.md section 6).
func (s *Server) authenticate(c *gin.Context) {
	header := c.GetHeader("Authorization")
	raw, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || raw == "" || len(s.cfg.JWTSecret) == 0 {
		writeError(c, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
		return
	}
	var cl claims
	_, err := jwt.ParseWithClaims(raw, &cl, func(*jwt.Token) (any, error) { return s.cfg.JWTSecret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(s.cfg.Now))
	if err != nil || cl.Subject == "" || (cl.Role != RolePassenger && cl.Role != RoleStaff) {
		writeError(c, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
		return
	}
	c.Set(ctxUserID, cl.Subject)
	c.Set(ctxRole, cl.Role)
	c.Next()
}

// requireRole answers 403 when the authenticated role is not the one required.
func requireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString(ctxRole) != role {
			writeError(c, http.StatusForbidden, "forbidden", "this endpoint requires role "+role)
			return
		}
		c.Next()
	}
}
