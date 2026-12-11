package api

import (
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	authLimitWindow = 15 * time.Minute
	maxAuthBuckets  = 4096
)

type authLimiter struct {
	mu    sync.Mutex
	reset time.Time
	count map[string]int
}

// allow counts one attempt for key. It returns whether the attempt is allowed, how long until the
// window resets, and how many attempts are left in the window after this one (spec 038, D1).
func (l *authLimiter) allow(now time.Time, key string, max int) (bool, time.Duration, int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.count == nil || !now.Before(l.reset) {
		l.count = make(map[string]int)
		l.reset = now.Add(authLimitWindow)
	}
	attempts, known := l.count[key]
	if attempts >= max || (!known && len(l.count) >= maxAuthBuckets) {
		return false, l.reset.Sub(now), 0
	}
	l.count[key] = attempts + 1
	return true, l.reset.Sub(now), max - attempts - 1
}

// retrySeconds rounds a wait up to whole seconds, as Retry-After does.
func retrySeconds(wait time.Duration) int64 {
	return int64((wait + time.Second - 1) / time.Second)
}

// clientNetwork identifies a client for the per-IP limits. An IPv6 client normally owns a whole /64,
// so its addresses share one bucket; otherwise changing address would bypass the limit.
func clientNetwork(c *gin.Context) string {
	ip, err := netip.ParseAddr(c.ClientIP())
	if err != nil {
		return c.ClientIP()
	}
	if ip = ip.Unmap(); ip.Is6() {
		if prefix, err := ip.WithZone("").Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return ip.String()
}

func (h *Auth) withinLimit(c *gin.Context, group, id string, max int) bool {
	ok, _, _ := h.attempt(c, group, id, max)
	return ok
}

// attempt is withinLimit that also reports the attempts left and the time until the window resets.
// A 429 carries retry_after_seconds in the body too, because the WebApp reads JSON (spec 038, D3).
func (h *Auth) attempt(c *gin.Context, group, id string, max int) (bool, int, time.Duration) {
	ok, wait, left := h.limits.allow(h.now(), group+"\x00"+id, max)
	if !ok {
		seconds := retrySeconds(wait)
		c.Header("Retry-After", strconv.FormatInt(seconds, 10))
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": "rate_limited", "message": "Too many attempts. Try again later.", "retry_after_seconds": seconds,
		})
	}
	return ok, left, wait
}
