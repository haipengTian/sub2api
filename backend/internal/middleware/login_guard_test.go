package middleware

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type fakeLoginGuardStore struct {
	mu       sync.Mutex
	now      time.Time
	counters map[string]fakeCounter
	locks    map[string]time.Time
}

type fakeCounter struct {
	count   int64
	expires time.Time
}

func newFakeLoginGuardStore() *fakeLoginGuardStore {
	return &fakeLoginGuardStore{
		now:      time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC),
		counters: make(map[string]fakeCounter),
		locks:    make(map[string]time.Time),
	}
}

func (s *fakeLoginGuardStore) advance(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now = s.now.Add(d)
}

func (s *fakeLoginGuardStore) GetTTL(_ context.Context, key string) (time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.locks[key]
	if !ok {
		return 0, nil
	}
	rem := exp.Sub(s.now)
	if rem <= 0 {
		delete(s.locks, key)
		return 0, nil
	}
	return rem, nil
}

func (s *fakeLoginGuardStore) IncrWindow(_ context.Context, key string, window time.Duration) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.counters[key]
	if !ok || !entry.expires.After(s.now) {
		entry = fakeCounter{count: 1, expires: s.now.Add(window)}
	} else {
		entry.count++
	}
	s.counters[key] = entry
	return entry.count, nil
}

func (s *fakeLoginGuardStore) SetLock(_ context.Context, key string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.locks[key] = s.now.Add(ttl)
	return nil
}

func (s *fakeLoginGuardStore) Del(_ context.Context, keys ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range keys {
		delete(s.counters, key)
		delete(s.locks, key)
	}
	return nil
}

func postJSON(router *gin.Engine, path, remoteAddr, body string) (*httptest.ResponseRecorder, bool) {
	var skippedAudit bool
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec, skippedAudit
}

func TestLoginGuardAccountLockoutAndBodyRestore(t *testing.T) {
	gin.SetMode(gin.TestMode)

	store := newFakeLoginGuardStore()
	guard := newLoginGuardWithStore(store, LoginGuardConfig{
		FailWindow:          15 * time.Minute,
		IPMaxFailures:       10,
		IPLockDurations:     []time.Duration{30 * time.Minute},
		StrikeWindow:        24 * time.Hour,
		AccountMaxFailures:  3,
		AccountLockDuration: 15 * time.Minute,
		IPv6PrefixBits:      64,
	})

	var lastAuditSkip bool
	router := gin.New()
	router.POST("/api/v1/auth/login",
		func(c *gin.Context) {
			c.Next()
			v, _ := c.Get(loginGuardAuditSkipKey)
			lastAuditSkip, _ = v.(bool)
		},
		guard.ProtectLogin(),
		func(c *gin.Context) {
			var req struct {
				Email    string `json:"email"`
				Password string `json:"password"`
			}
			require.NoError(t, c.ShouldBindJSON(&req))
			require.NotEmpty(t, req.Email)
			require.NotEmpty(t, req.Password)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		},
	)

	// 3 failures from different IPs targeting the same email (case-insensitive) trigger account lock.
	for i, addr := range []string{"198.51.100.1:1001", "198.51.100.2:1002", "198.51.100.3:1003"} {
		rec, _ := postJSON(router, "/api/v1/auth/login", addr, `{"email":"Admin@Example.com","password":"wrong"}`)
		require.Equal(t, http.StatusUnauthorized, rec.Code, "attempt %d", i+1)
		require.False(t, lastAuditSkip)
	}

	// 4th attempt is blocked with 429 + Retry-After + audit_skip=true.
	rec, _ := postJSON(router, "/api/v1/auth/login", "198.51.100.4:1004", `{"email":"admin@example.com","password":"wrong"}`)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	require.NotEmpty(t, rec.Header().Get("Retry-After"))
	require.True(t, lastAuditSkip)

	// A different email from a clean IP is unaffected.
	recOther, _ := postJSON(router, "/api/v1/auth/login", "198.51.100.5:1005", `{"email":"other@example.com","password":"wrong"}`)
	require.Equal(t, http.StatusUnauthorized, recOther.Code)

	// After 15 minutes cooldown expires, account can attempt again.
	store.advance(16 * time.Minute)
	recAfter, _ := postJSON(router, "/api/v1/auth/login", "198.51.100.6:1006", `{"email":"admin@example.com","password":"wrong"}`)
	require.Equal(t, http.StatusUnauthorized, recAfter.Code)
}

func TestLoginGuardProgressiveIPLockoutAndIPv6Prefix(t *testing.T) {
	gin.SetMode(gin.TestMode)

	store := newFakeLoginGuardStore()
	guard := newLoginGuardWithStore(store, LoginGuardConfig{
		FailWindow:          15 * time.Minute,
		IPMaxFailures:       3,
		IPLockDurations:     []time.Duration{30 * time.Minute, 2 * time.Hour, 12 * time.Hour},
		StrikeWindow:        24 * time.Hour,
		AccountMaxFailures:  10,
		AccountLockDuration: 15 * time.Minute,
		IPv6PrefixBits:      64,
	})

	router := gin.New()
	router.POST("/api/v1/auth/login", guard.ProtectLogin(), func(c *gin.Context) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid"})
	})

	// Strike 1: 3 failures rotating IPv6 addresses inside the same /64 subnet.
	for _, addr := range []string{"[2001:db8:1:2::1]:1111", "[2001:db8:1:2::2]:2222", "[2001:db8:1:2::3]:3333"} {
		rec, _ := postJSON(router, "/api/v1/auth/login", addr, `{"email":"u1@example.com","password":"bad"}`)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	}
	rec, _ := postJSON(router, "/api/v1/auth/login", "[2001:db8:1:2::99]:4444", `{"email":"u2@example.com","password":"bad"}`)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	require.Equal(t, "1800", rec.Header().Get("Retry-After"))

	// Advance past 30m lock and trigger Strike 2 -> 2h lock (7200s).
	store.advance(31 * time.Minute)
	for i := 0; i < 3; i++ {
		rec, _ = postJSON(router, "/api/v1/auth/login", "[2001:db8:1:2::10]:1111", `{"email":"u3@example.com","password":"bad"}`)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	}
	rec, _ = postJSON(router, "/api/v1/auth/login", "[2001:db8:1:2::10]:1111", `{"email":"u4@example.com","password":"bad"}`)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	require.Equal(t, "7200", rec.Header().Get("Retry-After"))
}

func TestLoginGuardSuccessResetsAccountFailures(t *testing.T) {
	gin.SetMode(gin.TestMode)

	store := newFakeLoginGuardStore()
	guard := newLoginGuardWithStore(store, LoginGuardConfig{
		FailWindow:          15 * time.Minute,
		IPMaxFailures:       10,
		IPLockDurations:     []time.Duration{30 * time.Minute},
		StrikeWindow:        24 * time.Hour,
		AccountMaxFailures:  3,
		AccountLockDuration: 15 * time.Minute,
		IPv6PrefixBits:      64,
	})

	router := gin.New()
	router.POST("/api/v1/auth/login", guard.ProtectLogin(), func(c *gin.Context) {
		var req struct {
			Password string `json:"password"`
		}
		_ = c.ShouldBindJSON(&req)
		if req.Password == "correct" {
			c.JSON(http.StatusOK, gin.H{"ok": true})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid"})
	})

	for i := 0; i < 2; i++ {
		rec, _ := postJSON(router, "/api/v1/auth/login", "203.0.113.10:1234", `{"email":"user@example.com","password":"wrong"}`)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	}
	recOK, _ := postJSON(router, "/api/v1/auth/login", "203.0.113.10:1234", `{"email":"user@example.com","password":"correct"}`)
	require.Equal(t, http.StatusOK, recOK.Code)

	// Two more wrong attempts should NOT lock because the counter was reset on success.
	for i := 0; i < 2; i++ {
		rec, _ := postJSON(router, "/api/v1/auth/login", "203.0.113.11:1234", `{"email":"user@example.com","password":"wrong"}`)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	}
}

func TestLoginGuardNilRedisFailsOpen(t *testing.T) {
	gin.SetMode(gin.TestMode)
	guard := NewLoginGuard(nil)

	router := gin.New()
	router.POST("/api/v1/auth/login", guard.ProtectLogin(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	rec, _ := postJSON(router, "/api/v1/auth/login", "127.0.0.1:1234", `{"email":"a@b.com","password":"x"}`)
	require.Equal(t, http.StatusOK, rec.Code)
}
