package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	loginGuardPrefix       = "login_guard:"
	loginGuardMaxBodyBytes = 64 * 1024
	loginGuardAuditSkipKey = "audit_skip"
)

// LoginGuardConfig defines Redis-backed brute-force lockout thresholds for login routes.
type LoginGuardConfig struct {
	FailWindow          time.Duration
	IPMaxFailures       int64
	IPLockDurations     []time.Duration
	StrikeWindow        time.Duration
	AccountMaxFailures  int64
	AccountLockDuration time.Duration
	IPv6PrefixBits      int
}

// DefaultLoginGuardConfig returns balanced anti-brute-force defaults:
//   - Account lock: 5 failed logins in 15m -> 15m lock
//   - IP progressive lock: 10 failed logins in 15m -> 30m, then 2h, then 12h (strikes tracked 24h)
func DefaultLoginGuardConfig() LoginGuardConfig {
	return LoginGuardConfig{
		FailWindow:          15 * time.Minute,
		IPMaxFailures:       10,
		IPLockDurations:     []time.Duration{30 * time.Minute, 2 * time.Hour, 12 * time.Hour},
		StrikeWindow:        24 * time.Hour,
		AccountMaxFailures:  5,
		AccountLockDuration: 15 * time.Minute,
		IPv6PrefixBits:      64,
	}
}

type loginGuardStore interface {
	GetTTL(ctx context.Context, key string) (time.Duration, error)
	IncrWindow(ctx context.Context, key string, window time.Duration) (int64, error)
	SetLock(ctx context.Context, key string, ttl time.Duration) error
	Del(ctx context.Context, keys ...string) error
}

type redisLoginGuardStore struct {
	client *redis.Client
}

func (s *redisLoginGuardStore) GetTTL(ctx context.Context, key string) (time.Duration, error) {
	ttl, err := s.client.PTTL(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if ttl <= 0 {
		return 0, nil
	}
	return ttl, nil
}

func (s *redisLoginGuardStore) IncrWindow(ctx context.Context, key string, window time.Duration) (int64, error) {
	count, _, err := rateLimitRun(ctx, s.client, key, windowTTLMillis(window))
	return count, err
}

func (s *redisLoginGuardStore) SetLock(ctx context.Context, key string, ttl time.Duration) error {
	return s.client.Set(ctx, key, "1", ttl).Err()
}

func (s *redisLoginGuardStore) Del(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return s.client.Del(ctx, keys...).Err()
}

// LoginGuard protects authentication endpoints against credential stuffing and brute-force attacks
// by enforcing progressive IP lockouts and per-account cooldowns in Redis.
type LoginGuard struct {
	store loginGuardStore
	cfg   LoginGuardConfig
}

// NewLoginGuard creates a LoginGuard backed by Redis with default thresholds.
func NewLoginGuard(redisClient *redis.Client) *LoginGuard {
	return NewLoginGuardWithConfig(redisClient, DefaultLoginGuardConfig())
}

// NewLoginGuardWithConfig creates a LoginGuard with custom thresholds.
func NewLoginGuardWithConfig(redisClient *redis.Client, cfg LoginGuardConfig) *LoginGuard {
	var store loginGuardStore
	if redisClient != nil {
		store = &redisLoginGuardStore{client: redisClient}
	}
	return newLoginGuardWithStore(store, cfg)
}

func newLoginGuardWithStore(store loginGuardStore, cfg LoginGuardConfig) *LoginGuard {
	defaults := DefaultLoginGuardConfig()
	if cfg.FailWindow <= 0 {
		cfg.FailWindow = defaults.FailWindow
	}
	if cfg.IPMaxFailures <= 0 {
		cfg.IPMaxFailures = defaults.IPMaxFailures
	}
	if len(cfg.IPLockDurations) == 0 {
		cfg.IPLockDurations = defaults.IPLockDurations
	}
	if cfg.StrikeWindow <= 0 {
		cfg.StrikeWindow = defaults.StrikeWindow
	}
	if cfg.AccountMaxFailures <= 0 {
		cfg.AccountMaxFailures = defaults.AccountMaxFailures
	}
	if cfg.AccountLockDuration <= 0 {
		cfg.AccountLockDuration = defaults.AccountLockDuration
	}
	if cfg.IPv6PrefixBits < 0 {
		cfg.IPv6PrefixBits = 0
	}
	return &LoginGuard{
		store: store,
		cfg:   cfg,
	}
}

// ProtectLogin enforces both IP progressive lockout and per-email cooldown on password login routes.
func (g *LoginGuard) ProtectLogin() gin.HandlerFunc {
	return g.protect(true)
}

// ProtectIPOnly enforces IP progressive lockout (for routes without an email body such as 2FA).
func (g *LoginGuard) ProtectIPOnly() gin.HandlerFunc {
	return g.protect(false)
}

func (g *LoginGuard) protect(trackAccount bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if g == nil || g.store == nil {
			c.Next()
			return
		}

		ctx := c.Request.Context()
		ipKey := rateLimitClientKey(clientIPForRateLimit(c), g.cfg.IPv6PrefixBits)
		ipLockKey := loginGuardPrefix + "ip_lock:" + ipKey

		if ttl, err := g.store.GetTTL(ctx, ipLockKey); err != nil {
			log.Printf("[LoginGuard] redis ip lock check error: ip=%s err=%v", ipKey, err)
		} else if ttl > 0 {
			abortLoginGuard(c, ttl)
			return
		}

		var acctHash string
		var acctLockKey string
		if trackAccount {
			if email := peekLoginEmail(c); email != "" {
				acctHash = hashLoginAccount(email)
				acctLockKey = loginGuardPrefix + "acct_lock:" + acctHash
				if ttl, err := g.store.GetTTL(ctx, acctLockKey); err != nil {
					log.Printf("[LoginGuard] redis account lock check error: err=%v", err)
				} else if ttl > 0 {
					abortLoginGuard(c, ttl)
					return
				}
			}
		}

		c.Next()

		status := c.Writer.Status()
		switch {
		case status == http.StatusUnauthorized:
			g.recordIPFailure(ctx, ipKey, ipLockKey)
			if acctHash != "" {
				g.recordAccountFailure(ctx, acctHash, acctLockKey)
			}
		case status >= http.StatusOK && status < http.StatusMultipleChoices:
			if acctHash != "" {
				_ = g.store.Del(ctx, loginGuardPrefix+"acct_fail:"+acctHash)
			}
		}
	}
}

func (g *LoginGuard) recordIPFailure(ctx context.Context, ipKey, ipLockKey string) {
	failKey := loginGuardPrefix + "ip_fail:" + ipKey
	count, err := g.store.IncrWindow(ctx, failKey, g.cfg.FailWindow)
	if err != nil {
		log.Printf("[LoginGuard] redis ip fail incr error: ip=%s err=%v", ipKey, err)
		return
	}
	if count < g.cfg.IPMaxFailures {
		return
	}

	strikeKey := loginGuardPrefix + "ip_strikes:" + ipKey
	strikes, err := g.store.IncrWindow(ctx, strikeKey, g.cfg.StrikeWindow)
	if err != nil {
		log.Printf("[LoginGuard] redis ip strike incr error: ip=%s err=%v", ipKey, err)
		strikes = 1
	}
	idx := int(strikes - 1)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(g.cfg.IPLockDurations) {
		idx = len(g.cfg.IPLockDurations) - 1
	}
	lockDuration := g.cfg.IPLockDurations[idx]
	if err := g.store.SetLock(ctx, ipLockKey, lockDuration); err != nil {
		log.Printf("[LoginGuard] redis ip lock set error: ip=%s err=%v", ipKey, err)
		return
	}
	_ = g.store.Del(ctx, failKey)
	log.Printf("[LoginGuard] locked ip=%s strikes=%d duration=%s", ipKey, strikes, lockDuration)
}

func (g *LoginGuard) recordAccountFailure(ctx context.Context, acctHash, acctLockKey string) {
	failKey := loginGuardPrefix + "acct_fail:" + acctHash
	count, err := g.store.IncrWindow(ctx, failKey, g.cfg.FailWindow)
	if err != nil {
		log.Printf("[LoginGuard] redis account fail incr error: err=%v", err)
		return
	}
	if count < g.cfg.AccountMaxFailures {
		return
	}
	if err := g.store.SetLock(ctx, acctLockKey, g.cfg.AccountLockDuration); err != nil {
		log.Printf("[LoginGuard] redis account lock set error: err=%v", err)
		return
	}
	_ = g.store.Del(ctx, failKey)
}

func abortLoginGuard(c *gin.Context, retryAfter time.Duration) {
	// Skip audit log persistence for already-locked flood attempts to avoid table bloat.
	c.Set(loginGuardAuditSkipKey, true)
	seconds := int64(retryAfter / time.Second)
	if retryAfter%time.Second > 0 {
		seconds++
	}
	if seconds < 1 {
		seconds = 1
	}
	c.Header("Retry-After", strconv.FormatInt(seconds, 10))
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"code":    "TOO_MANY_LOGIN_ATTEMPTS",
		"error":   "too many failed login attempts",
		"message": "Too many failed login attempts, please try again later",
	})
}

func peekLoginEmail(c *gin.Context) string {
	if c == nil || c.Request == nil || c.Request.Body == nil {
		return ""
	}
	limited := io.LimitReader(c.Request.Body, loginGuardMaxBodyBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return ""
	}
	// Restore the full unread request stream so downstream JSON binding behaves identically.
	if len(raw) > loginGuardMaxBodyBytes {
		c.Request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(raw), c.Request.Body))
		return ""
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(raw))

	var payload struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(payload.Email))
}

func hashLoginAccount(normalizedEmail string) string {
	sum := sha256.Sum256([]byte(normalizedEmail))
	return hex.EncodeToString(sum[:16])
}
