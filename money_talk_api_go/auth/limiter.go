package auth

import (
	"sync"
	"time"
)

// loginLimiter bloque un e-mail après max échecs de connexion sur la fenêtre window
// (protection contre le bruteforce de mot de passe).
type loginLimiter struct {
	mu       sync.Mutex
	failures map[string]attempts
	max      int
	window   time.Duration
}

type attempts struct {
	count int
	first time.Time
}

// maxTrackedEmails borne la mémoire : au-delà, les entrées expirées sont purgées.
const maxTrackedEmails = 10000

func newLoginLimiter(maxFailures int, window time.Duration) *loginLimiter {
	return &loginLimiter{failures: map[string]attempts{}, max: maxFailures, window: window}
}

func (l *loginLimiter) blocked(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.failures[key]
	if !ok {
		return false
	}
	if now.Sub(a.first) > l.window {
		delete(l.failures, key)
		return false
	}
	return a.count >= l.max
}

func (l *loginLimiter) fail(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.failures) >= maxTrackedEmails {
		l.purge(now)
	}
	a := l.failures[key]
	if a.count == 0 || now.Sub(a.first) > l.window {
		a = attempts{first: now}
	}
	a.count++
	l.failures[key] = a
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}

func (l *loginLimiter) purge(now time.Time) {
	for key, a := range l.failures {
		if now.Sub(a.first) > l.window {
			delete(l.failures, key)
		}
	}
}
