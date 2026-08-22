package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"sync"
	"time"
)

type Limiter struct {
	mu     sync.Mutex
	window time.Time
	count  int
	Max    int
}

func (l *Limiter) Allow(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.window.IsZero() || now.Sub(l.window) >= time.Minute {
		l.window = now
		l.count = 0
	}
	if l.count >= l.Max {
		return false
	}
	l.count++
	return true
}
func RateLimit(max int) gin.HandlerFunc {
	l := &Limiter{Max: max}
	return func(c *gin.Context) {
		if !l.Allow(time.Now().UTC()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": "rate_limited"})
			return
		}
		c.Next()
	}
}
