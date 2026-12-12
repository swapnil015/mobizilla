package httpx

import (
	"context"
	"sync"
	"time"
)

// Limiter is an in-memory token-bucket rate limiter keyed by an arbitrary string
// (client IP, IP+email, session id...). It is safe for concurrent use.
type Limiter struct {
	mu       sync.Mutex
	capacity float64
	rate     float64 // tokens per second
	window   time.Duration
	buckets  map[string]*bucket
	maxKeys  int
	now      func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewLimiter allows `capacity` events per `per`, refilling continuously.
func NewLimiter(capacity int, per time.Duration) *Limiter {
	return &Limiter{
		capacity: float64(capacity),
		rate:     float64(capacity) / per.Seconds(),
		window:   per,
		buckets:  make(map[string]*bucket),
		maxKeys:  200_000,
		now:      time.Now,
	}
}

// Allow consumes one token for key. When denied it returns how long until a token is available.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	if len(key) > 512 {
		key = key[:512]
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= l.maxKeys {
			l.sweepLocked(now)
			if len(l.buckets) >= l.maxKeys {
				// Fail closed under key-flooding rather than grow without bound.
				return false, l.window
			}
		}
		b = &bucket{tokens: l.capacity, last: now}
		l.buckets[key] = b
	} else {
		elapsed := now.Sub(b.last).Seconds()
		if elapsed > 0 {
			b.tokens = min(l.capacity, b.tokens+elapsed*l.rate)
			b.last = now
		}
	}
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
	if wait < time.Second {
		wait = time.Second
	}
	return false, wait
}

// sweepLocked drops buckets that have refilled completely (idle for a full window).
func (l *Limiter) sweepLocked(now time.Time) {
	for k, b := range l.buckets {
		if now.Sub(b.last) >= l.window {
			delete(l.buckets, k)
		}
	}
}

// Sweep removes idle buckets.
func (l *Limiter) Sweep() {
	l.mu.Lock()
	l.sweepLocked(l.now())
	l.mu.Unlock()
}

// Len returns the number of tracked keys (for tests/metrics).
func (l *Limiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

// StartSweeper runs Sweep on every limiter each interval until ctx is done.
func StartSweeper(ctx context.Context, interval time.Duration, limiters ...*Limiter) {
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				for _, l := range limiters {
					l.Sweep()
				}
			}
		}
	}()
}

// Limits groups the per-route limiters described in the API contract.
type Limits struct {
	Global       *Limiter // 120 / min / IP
	LoginIPEmail *Limiter // 5 / 15 min / IP+email
	LoginIP      *Limiter // 30 / 15 min / IP (credential stuffing across emails)
	Register     *Limiter // 5 / hour / IP
	Booking      *Limiter // 10 / hour / IP
	TradeIn      *Limiter // 10 / hour / IP
	Chat         *Limiter // 20 / min / session
	Orders       *Limiter // 10 / hour / IP
	Track        *Limiter // 20 / 10 min / IP (ref+phone guessing)
	NewSession   *Limiter // 30 / 10 min / IP (guest-session row creation)
}

// DefaultLimits returns the production limits.
func DefaultLimits() *Limits {
	return &Limits{
		Global:       NewLimiter(120, time.Minute),
		LoginIPEmail: NewLimiter(5, 15*time.Minute),
		LoginIP:      NewLimiter(30, 15*time.Minute),
		Register:     NewLimiter(5, time.Hour),
		Booking:      NewLimiter(10, time.Hour),
		TradeIn:      NewLimiter(10, time.Hour),
		Chat:         NewLimiter(20, time.Minute),
		Orders:       NewLimiter(10, time.Hour),
		Track:        NewLimiter(20, 10*time.Minute),
		NewSession:   NewLimiter(30, 10*time.Minute),
	}
}

// All returns every limiter (for the sweeper).
func (l *Limits) All() []*Limiter {
	return []*Limiter{l.Global, l.LoginIPEmail, l.LoginIP, l.Register, l.Booking, l.TradeIn, l.Chat, l.Orders, l.Track, l.NewSession}
}

// Check applies limiter to key and returns a 429 *Error when exhausted.
func Check(l *Limiter, key string) error {
	if ok, wait := l.Allow(key); !ok {
		return RateLimited(wait)
	}
	return nil
}
