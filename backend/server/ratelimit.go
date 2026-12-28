package server

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	loginFailWindow   = 15 * time.Minute
	loginFailPerKey   = 10
	loginFailPerIP    = 30
	resetFailWindow   = 15 * time.Minute
	resetFailPerKey   = 5
	resetFailPerIP    = 20
	anonSessionWindow = 5 * time.Minute
	anonSessionPerIP  = 30
	maxLimiterBuckets = 4096
)

type windowCounter struct {
	hits []time.Time
}

type authLimiter struct {
	mu               sync.Mutex
	now              func() time.Time
	loginKey         map[string]*windowCounter
	loginIP          map[string]*windowCounter
	resetKey         map[string]*windowCounter
	resetIP          map[string]*windowCounter
	anonIP           map[string]*windowCounter
	loginKeyInFlight map[string]int
	loginIPInFlight  map[string]int
	resetKeyInFlight map[string]int
	resetIPInFlight  map[string]int
	lastCleanup      time.Time
}

func newAuthLimiter() *authLimiter {
	return &authLimiter{
		now:              time.Now,
		loginKey:         make(map[string]*windowCounter),
		loginIP:          make(map[string]*windowCounter),
		resetKey:         make(map[string]*windowCounter),
		resetIP:          make(map[string]*windowCounter),
		anonIP:           make(map[string]*windowCounter),
		loginKeyInFlight: make(map[string]int),
		loginIPInFlight:  make(map[string]int),
		resetKeyInFlight: make(map[string]int),
		resetIPInFlight:  make(map[string]int),
	}
}

func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		// Standard reverse proxies (e.g. Render, Nginx, Caddy) append the real client IP
		// to the right of any client-supplied X-Forwarded-For value.
		xffValues := r.Header.Values("X-Forwarded-For")
		for i := len(xffValues) - 1; i >= 0; i-- {
			parts := strings.Split(xffValues[i], ",")
			for j := len(parts) - 1; j >= 0; j-- {
				if ip := net.ParseIP(strings.TrimSpace(parts[j])); ip != nil {
					return ip.String()
				}
			}
		}
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			if ip := net.ParseIP(xri); ip != nil {
				return ip.String()
			}
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if addr := strings.TrimSpace(r.RemoteAddr); addr != "" {
		return addr
	}
	return "unknown"
}

func authKey(ip, username string) string {
	return ip + "\x00" + strings.ToLower(strings.TrimSpace(username))
}

func prune(c *windowCounter, cutoff time.Time) {
	if c == nil || len(c.hits) == 0 {
		return
	}
	i := 0
	for i < len(c.hits) && !c.hits[i].After(cutoff) {
		i++
	}
	if i > 0 {
		c.hits = append(c.hits[:0], c.hits[i:]...)
	}
}

func countActive(m map[string]*windowCounter, key string, cutoff time.Time) int {
	c := m[key]
	if c == nil {
		return 0
	}
	prune(c, cutoff)
	if len(c.hits) == 0 {
		delete(m, key)
		return 0
	}
	return len(c.hits)
}

func recordHit(m map[string]*windowCounter, key string, now, cutoff time.Time) int {
	c := m[key]
	if c == nil {
		if len(m) >= maxLimiterBuckets {
			for k, v := range m {
				prune(v, cutoff)
				if len(v.hits) == 0 {
					delete(m, k)
				}
			}
			if len(m) >= maxLimiterBuckets {
				for k := range m {
					delete(m, k)
					break
				}
			}
		}
		c = &windowCounter{}
		m[key] = c
	} else {
		prune(c, cutoff)
	}
	c.hits = append(c.hits, now)
	return len(c.hits)
}

func (l *authLimiter) cleanupLocked(now time.Time) {
	if !l.lastCleanup.IsZero() && now.Sub(l.lastCleanup) < 5*time.Minute {
		return
	}
	l.lastCleanup = now
	clean := func(m map[string]*windowCounter, win time.Duration) {
		cutoff := now.Add(-win)
		for k, v := range m {
			prune(v, cutoff)
			if len(v.hits) == 0 {
				delete(m, k)
			}
		}
	}
	clean(l.loginKey, loginFailWindow)
	clean(l.loginIP, loginFailWindow)
	clean(l.resetKey, resetFailWindow)
	clean(l.resetIP, resetFailWindow)
	clean(l.anonIP, anonSessionWindow)
}

func (l *authLimiter) allowAnonSession(ip string) bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.cleanupLocked(now)
	cutoff := now.Add(-anonSessionWindow)
	if countActive(l.anonIP, ip, cutoff) >= anonSessionPerIP {
		return false
	}
	recordHit(l.anonIP, ip, now, cutoff)
	return true
}

func decInFlight(m map[string]int, key string) {
	if n := m[key]; n <= 1 {
		delete(m, key)
	} else {
		m[key] = n - 1
	}
}

func (l *authLimiter) acquireLogin(ip, username string) (func(), bool) {
	if l == nil {
		return func() {}, true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.cleanupLocked(now)
	cutoff := now.Add(-loginFailWindow)
	key := authKey(ip, username)
	if countActive(l.loginIP, ip, cutoff)+l.loginIPInFlight[ip] >= loginFailPerIP {
		return nil, false
	}
	if countActive(l.loginKey, key, cutoff)+l.loginKeyInFlight[key] >= loginFailPerKey {
		return nil, false
	}
	l.loginIPInFlight[ip]++
	l.loginKeyInFlight[key]++
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			decInFlight(l.loginIPInFlight, ip)
			decInFlight(l.loginKeyInFlight, key)
			l.mu.Unlock()
		})
	}, true
}

func (l *authLimiter) allowLogin(ip, username string) bool {
	release, ok := l.acquireLogin(ip, username)
	if ok {
		release()
	}
	return ok
}

func (l *authLimiter) recordLoginFailure(ip, username string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cutoff := now.Add(-loginFailWindow)
	recordHit(l.loginIP, ip, now, cutoff)
	recordHit(l.loginKey, authKey(ip, username), now, cutoff)
}

func (l *authLimiter) clearLogin(ip, username string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.loginKey, authKey(ip, username))
}

func (l *authLimiter) acquireReset(ip, username string) (func(), bool) {
	if l == nil {
		return func() {}, true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.cleanupLocked(now)
	cutoff := now.Add(-resetFailWindow)
	key := authKey(ip, username)
	if countActive(l.resetIP, ip, cutoff)+l.resetIPInFlight[ip] >= resetFailPerIP {
		return nil, false
	}
	if countActive(l.resetKey, key, cutoff)+l.resetKeyInFlight[key] >= resetFailPerKey {
		return nil, false
	}
	l.resetIPInFlight[ip]++
	l.resetKeyInFlight[key]++
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			decInFlight(l.resetIPInFlight, ip)
			decInFlight(l.resetKeyInFlight, key)
			l.mu.Unlock()
		})
	}, true
}

func (l *authLimiter) allowReset(ip, username string) bool {
	release, ok := l.acquireReset(ip, username)
	if ok {
		release()
	}
	return ok
}

func (l *authLimiter) recordResetIPFailure(ip string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cutoff := now.Add(-resetFailWindow)
	recordHit(l.resetIP, ip, now, cutoff)
}

// recordResetFailure records a failed recovery attempt and returns true when the lockout threshold is reached.
func (l *authLimiter) recordResetFailure(ip, username string) bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cutoff := now.Add(-resetFailWindow)
	ipCount := recordHit(l.resetIP, ip, now, cutoff)
	keyCount := recordHit(l.resetKey, authKey(ip, username), now, cutoff)
	return keyCount >= resetFailPerKey || ipCount >= resetFailPerIP
}

func (l *authLimiter) clearReset(ip, username string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.resetKey, authKey(ip, username))
}

func (l *authLimiter) clearResetForUsername(username string) {
	if l == nil {
		return
	}
	suffix := "\x00" + strings.ToLower(strings.TrimSpace(username))
	l.mu.Lock()
	defer l.mu.Unlock()
	for k := range l.resetKey {
		if strings.HasSuffix(k, suffix) {
			delete(l.resetKey, k)
		}
	}
}
