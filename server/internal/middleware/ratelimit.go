package middleware

import (
	"sync"
	"time"
)

type failureState struct {
	count       int
	lockedUntil time.Time
	lastFailure time.Time
}

// LoginGuard limits repeated failed login attempts per key (IP + account).
type LoginGuard struct {
	mu     sync.Mutex
	states map[string]*failureState
	max    int
	lock   time.Duration
}

func NewLoginGuard(maxFailures int, lockDuration time.Duration) *LoginGuard {
	if maxFailures <= 0 {
		maxFailures = 5
	}
	if lockDuration <= 0 {
		lockDuration = 5 * time.Minute
	}
	return &LoginGuard{
		states: make(map[string]*failureState),
		max:    maxFailures,
		lock:   lockDuration,
	}
}

func (g *LoginGuard) Blocked(key string, now time.Time) (bool, time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	st, ok := g.states[key]
	if !ok {
		return false, 0
	}
	if !st.lockedUntil.IsZero() {
		if now.Before(st.lockedUntil) {
			return true, st.lockedUntil.Sub(now)
		}
		delete(g.states, key)
		return false, 0
	}
	if now.Sub(st.lastFailure) > g.lock {
		delete(g.states, key)
	}
	return false, 0
}

func (g *LoginGuard) RecordFailure(key string, now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	// Opportunistically drop stale entries to keep the map bounded.
	if len(g.states) > 2048 {
		for k, st := range g.states {
			if st.lockedUntil.IsZero() && now.Sub(st.lastFailure) > g.lock {
				delete(g.states, k)
			}
		}
	}
	st, ok := g.states[key]
	if !ok || (!st.lockedUntil.IsZero() && now.After(st.lockedUntil)) || now.Sub(st.lastFailure) > g.lock {
		st = &failureState{}
		g.states[key] = st
	}
	st.count++
	st.lastFailure = now
	if st.count >= g.max {
		st.lockedUntil = now.Add(g.lock)
	}
}

func (g *LoginGuard) Reset(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.states, key)
}
