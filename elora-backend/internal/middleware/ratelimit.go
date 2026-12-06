package middleware

import (
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"

	"elora/internal/httpx"
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter is a small in-memory token bucket keyed by client IP.
type Limiter struct {
	mu          sync.Mutex
	buckets     map[string]*bucket
	rate        float64
	burst       float64
	now         func() time.Time
	lastCleanup time.Time
}

const maxBuckets = 20000

func NewLimiter(perMinute int) *Limiter {
	return &Limiter{
		buckets: make(map[string]*bucket),
		rate:    float64(perMinute) / 60.0,
		burst:   float64(perMinute),
		now:     time.Now,
	}
}

// Allow reports whether a request is permitted and, if not, how long to wait.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if now.Sub(l.lastCleanup) > time.Minute {
		for k, v := range l.buckets {
			if now.Sub(v.last) > 10*time.Minute {
				delete(l.buckets, k)
			}
		}
		l.lastCleanup = now
	}
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= maxBuckets {
			for k := range l.buckets {
				delete(l.buckets, k)
				break
			}
		}
		l.buckets[key] = &bucket{tokens: l.burst - 1, last: now}
		return true, 0
	}

	elapsed := now.Sub(b.last).Seconds()
	b.tokens += elapsed * l.rate
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration(((1 - b.tokens) / l.rate) * float64(time.Second))
	if wait < time.Second {
		wait = time.Second
	}
	return false, wait
}

func RateLimit(limiter *Limiter) fiber.Handler {
	return func(c fiber.Ctx) error {
		ok, wait := limiter.Allow(c.IP())
		if !ok {
			seconds := int(math.Ceil(wait.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			c.Set("Retry-After", strconv.Itoa(seconds))
			return httpx.Fail(c, httpx.RateLimited())
		}
		return c.Next()
	}
}
