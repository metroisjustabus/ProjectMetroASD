package api

import (
	"net/http"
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

func (l *authLimiter) allow(now time.Time, key string, max int) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.count == nil || !now.Before(l.reset) {
		l.count = make(map[string]int)
		l.reset = now.Add(authLimitWindow)
	}
	attempts, known := l.count[key]
	if attempts >= max || (!known && len(l.count) >= maxAuthBuckets) {
		return false, l.reset.Sub(now)
	}
	l.count[key] = attempts + 1
	return true, 0
}

func (h *Auth) withinLimit(c *gin.Context, group, id string, max int) bool {
	ok, retry := h.limits.allow(h.now(), group+"\x00"+id, max)
	if !ok {
		c.Header("Retry-After", strconv.FormatInt(int64((retry+time.Second-1)/time.Second), 10))
		writeError(c, http.StatusTooManyRequests, "rate_limited", "Too many attempts. Try again later.")
	}
	return ok
}
