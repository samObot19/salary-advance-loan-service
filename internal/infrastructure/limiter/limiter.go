package limiter

import (
    "sync"
    "time"
)

// Limiter tracks attempts per key (e.g., IP)
type Limiter struct {
    mu       sync.Mutex
    attempts map[string][]time.Time
    max      int
    window   time.Duration
}

func NewLimiter(max int, window time.Duration) *Limiter {
    return &Limiter{
        attempts: make(map[string][]time.Time),
        max:      max,
        window:   window,
    }
}

func (l *Limiter) Allow(key string) bool {
    l.mu.Lock()
    defer l.mu.Unlock()
    now := time.Now()
    attempts := l.attempts[key]
    var recent []time.Time
    for _, t := range attempts {
        if now.Sub(t) < l.window {
            recent = append(recent, t)
        }
    }
    if len(recent) >= l.max {
        return false
    }
    l.attempts[key] = append(recent, now)
    return true
}
