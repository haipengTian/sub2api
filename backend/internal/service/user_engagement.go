package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
)

const (
	SettingKeyCheckinEnabled      = "checkin_enabled"
	SettingKeyCheckinMinReward    = "checkin_min_reward"
	SettingKeyCheckinMaxReward    = "checkin_max_reward"
	SettingKeyCheckinStreak7Bonus = "checkin_streak7_bonus"

	userBalanceWebhookSettingPrefix = "user_balance_webhook:"
	userWebhookCacheTTL             = 30 * time.Second
	userWebhookDedupWindow          = 6 * time.Hour
	userWebhookHTTPTimeout          = 8 * time.Second
)

var (
	ErrCheckinDisabled    = infraerrors.Forbidden("CHECKIN_DISABLED", "每日签到暂未开启")
	ErrAlreadyCheckedIn   = infraerrors.Conflict("ALREADY_CHECKED_IN", "今日已签到，明天再来领取吧")
	ErrInvalidWebhookURL  = infraerrors.BadRequest("INVALID_WEBHOOK_URL", "Webhook 地址必须是公网可访问的 HTTPS URL")
	ErrInvalidWebhookType = infraerrors.BadRequest("INVALID_WEBHOOK_TYPE", "不支持的 Webhook 推送渠道类型")
)

type DailyCheckinPolicy struct {
	Enabled      bool    `json:"enabled"`
	MinReward    float64 `json:"min_reward"`
	MaxReward    float64 `json:"max_reward"`
	Streak7Bonus float64 `json:"streak7_bonus"`
}

type DailyCheckinRecord struct {
	Date         string    `json:"date"`
	RewardAmount float64   `json:"reward_amount"`
	BonusAmount  float64   `json:"bonus_amount"`
	TotalAmount  float64   `json:"total_amount"`
	StreakDays   int       `json:"streak_days"`
	CreatedAt    time.Time `json:"created_at"`
}

type DailyCheckinStatus struct {
	Policy          DailyCheckinPolicy   `json:"policy"`
	CheckedInToday  bool                 `json:"checked_in_today"`
	TodayDate       string               `json:"today_date"`
	CurrentStreak   int                  `json:"current_streak"`
	NextBonusInDays int                  `json:"next_bonus_in_days"`
	TotalCheckins   int                  `json:"total_checkins"`
	TotalEarned     float64              `json:"total_earned"`
	TodayRecord     *DailyCheckinRecord  `json:"today_record,omitempty"`
	RecentRecords   []DailyCheckinRecord `json:"recent_records"`
}

type DailyCheckinClaimResult struct {
	Record     DailyCheckinRecord `json:"record"`
	NewBalance float64            `json:"new_balance"`
	Status     DailyCheckinStatus `json:"status"`
}

type UserBalanceWebhookConfig struct {
	Enabled        bool       `json:"enabled"`
	WebhookType    string     `json:"webhook_type"` // serverchan | pushplus | feishu | dingtalk | wecom | telegram | generic
	WebhookURL     string     `json:"webhook_url"`
	Threshold      float64    `json:"threshold"`
	LastNotifiedAt *time.Time `json:"last_notified_at,omitempty"`
}

// userDailyCheckinStore is optionally implemented by UserRepository to persist daily check-ins.
type userDailyCheckinStore interface {
	GetUserDailyCheckinSummary(ctx context.Context, userID int64, limit int) ([]DailyCheckinRecord, int, float64, error)
	InsertUserDailyCheckin(ctx context.Context, userID int64, checkinDate string, rewardAmount, bonusAmount float64, streakDays int) (bool, error)
}

type cachedUserWebhook struct {
	cfg       *UserBalanceWebhookConfig
	expiresAt time.Time
}

var (
	userWebhookCacheMu sync.RWMutex
	userWebhookCache   = make(map[int64]cachedUserWebhook)
)

func invalidateUserWebhookCache(userID int64) {
	userWebhookCacheMu.Lock()
	delete(userWebhookCache, userID)
	userWebhookCacheMu.Unlock()
}

func defaultDailyCheckinPolicy() DailyCheckinPolicy {
	return DailyCheckinPolicy{
		Enabled:      true,
		MinReward:    0.05,
		MaxReward:    0.20,
		Streak7Bonus: 0.50,
	}
}

func normalizeDailyCheckinPolicy(p DailyCheckinPolicy) DailyCheckinPolicy {
	if p.MinReward < 0.01 {
		p.MinReward = 0.01
	}
	if p.MinReward > 100 {
		p.MinReward = 100
	}
	if p.MaxReward < p.MinReward {
		p.MaxReward = p.MinReward
	}
	if p.MaxReward > 100 {
		p.MaxReward = 100
	}
	if p.Streak7Bonus < 0 {
		p.Streak7Bonus = 0
	}
	if p.Streak7Bonus > 100 {
		p.Streak7Bonus = 100
	}
	p.MinReward = math.Round(p.MinReward*100) / 100
	p.MaxReward = math.Round(p.MaxReward*100) / 100
	p.Streak7Bonus = math.Round(p.Streak7Bonus*100) / 100
	return p
}

func (s *UserService) GetDailyCheckinPolicy(ctx context.Context) DailyCheckinPolicy {
	p := defaultDailyCheckinPolicy()
	if s == nil || s.settingRepo == nil {
		return p
	}
	vals, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyCheckinEnabled,
		SettingKeyCheckinMinReward,
		SettingKeyCheckinMaxReward,
		SettingKeyCheckinStreak7Bonus,
	})
	if err != nil {
		return p
	}
	if raw, ok := vals[SettingKeyCheckinEnabled]; ok && strings.TrimSpace(raw) != "" {
		p.Enabled = strings.EqualFold(strings.TrimSpace(raw), "true")
	}
	if raw, ok := vals[SettingKeyCheckinMinReward]; ok {
		if v, parseErr := strconv.ParseFloat(strings.TrimSpace(raw), 64); parseErr == nil {
			p.MinReward = v
		}
	}
	if raw, ok := vals[SettingKeyCheckinMaxReward]; ok {
		if v, parseErr := strconv.ParseFloat(strings.TrimSpace(raw), 64); parseErr == nil {
			p.MaxReward = v
		}
	}
	if raw, ok := vals[SettingKeyCheckinStreak7Bonus]; ok {
		if v, parseErr := strconv.ParseFloat(strings.TrimSpace(raw), 64); parseErr == nil {
			p.Streak7Bonus = v
		}
	}
	return normalizeDailyCheckinPolicy(p)
}

func (s *UserService) UpdateDailyCheckinPolicy(ctx context.Context, p DailyCheckinPolicy) (DailyCheckinPolicy, error) {
	if s == nil || s.settingRepo == nil {
		return DailyCheckinPolicy{}, errors.New("setting repository not configured")
	}
	p = normalizeDailyCheckinPolicy(p)
	err := s.settingRepo.SetMultiple(ctx, map[string]string{
		SettingKeyCheckinEnabled:      strconv.FormatBool(p.Enabled),
		SettingKeyCheckinMinReward:    fmt.Sprintf("%.2f", p.MinReward),
		SettingKeyCheckinMaxReward:    fmt.Sprintf("%.2f", p.MaxReward),
		SettingKeyCheckinStreak7Bonus: fmt.Sprintf("%.2f", p.Streak7Bonus),
	})
	if err != nil {
		return DailyCheckinPolicy{}, fmt.Errorf("save checkin policy: %w", err)
	}
	return p, nil
}

func computeRandomCheckinReward(minReward, maxReward float64) float64 {
	minCents := int64(math.Round(minReward * 100))
	maxCents := int64(math.Round(maxReward * 100))
	if maxCents <= minCents {
		return float64(minCents) / 100.0
	}
	span := maxCents - minCents + 1
	n, err := rand.Int(rand.Reader, big.NewInt(span))
	if err != nil {
		return float64(minCents) / 100.0
	}
	return float64(minCents+n.Int64()) / 100.0
}

func computeCheckinStreak(recent []DailyCheckinRecord, todayDate, yesterdayDate string) (checkedInToday bool, currentStreak int, nextStreak int, todayRec *DailyCheckinRecord) {
	if len(recent) == 0 {
		return false, 0, 1, nil
	}
	latest := recent[0]
	if latest.Date == todayDate {
		recCopy := latest
		streak := latest.StreakDays
		if streak <= 0 {
			streak = 1
		}
		return true, streak, streak, &recCopy
	}
	if latest.Date == yesterdayDate {
		streak := latest.StreakDays
		if streak <= 0 {
			streak = 1
		}
		return false, streak, streak + 1, nil
	}
	return false, 0, 1, nil
}

func computeNextBonusInDays(currentStreak int, checkedInToday bool) int {
	rem := 7 - (currentStreak % 7)
	if rem == 7 && currentStreak > 0 && checkedInToday {
		return 7
	}
	if rem <= 0 {
		return 7
	}
	return rem
}

func (s *UserService) GetDailyCheckinStatus(ctx context.Context, userID int64) (*DailyCheckinStatus, error) {
	policy := s.GetDailyCheckinPolicy(ctx)
	now := timezone.Now()
	todayDate := now.Format("2006-01-02")
	yesterdayDate := now.AddDate(0, 0, -1).Format("2006-01-02")

	var recent []DailyCheckinRecord
	var totalCheckins int
	var totalEarned float64

	if store, ok := s.userRepo.(userDailyCheckinStore); ok {
		var err error
		recent, totalCheckins, totalEarned, err = store.GetUserDailyCheckinSummary(ctx, userID, 14)
		if err != nil {
			return nil, fmt.Errorf("load daily checkins: %w", err)
		}
	}
	if recent == nil {
		recent = []DailyCheckinRecord{}
	}

	checkedInToday, currentStreak, _, todayRec := computeCheckinStreak(recent, todayDate, yesterdayDate)
	return &DailyCheckinStatus{
		Policy:          policy,
		CheckedInToday:  checkedInToday,
		TodayDate:       todayDate,
		CurrentStreak:   currentStreak,
		NextBonusInDays: computeNextBonusInDays(currentStreak, checkedInToday),
		TotalCheckins:   totalCheckins,
		TotalEarned:     math.Round(totalEarned*100) / 100,
		TodayRecord:     todayRec,
		RecentRecords:   recent,
	}, nil
}

func (s *UserService) ClaimDailyCheckin(ctx context.Context, userID int64) (*DailyCheckinClaimResult, error) {
	policy := s.GetDailyCheckinPolicy(ctx)
	if !policy.Enabled {
		return nil, ErrCheckinDisabled
	}
	store, ok := s.userRepo.(userDailyCheckinStore)
	if !ok {
		return nil, errors.New("daily check-in store unavailable")
	}

	now := timezone.Now()
	todayDate := now.Format("2006-01-02")
	yesterdayDate := now.AddDate(0, 0, -1).Format("2006-01-02")

	recent, _, _, err := store.GetUserDailyCheckinSummary(ctx, userID, 7)
	if err != nil {
		return nil, fmt.Errorf("load check-in streak: %w", err)
	}
	checkedInToday, _, nextStreak, _ := computeCheckinStreak(recent, todayDate, yesterdayDate)
	if checkedInToday {
		return nil, ErrAlreadyCheckedIn
	}

	reward := computeRandomCheckinReward(policy.MinReward, policy.MaxReward)
	bonus := 0.0
	if nextStreak > 0 && nextStreak%7 == 0 && policy.Streak7Bonus > 0 {
		bonus = policy.Streak7Bonus
	}
	total := math.Round((reward+bonus)*100) / 100

	inserted, err := store.InsertUserDailyCheckin(ctx, userID, todayDate, reward, bonus, nextStreak)
	if err != nil {
		return nil, fmt.Errorf("save daily check-in: %w", err)
	}
	if !inserted {
		return nil, ErrAlreadyCheckedIn
	}

	if err := s.userRepo.UpdateBalance(ctx, userID, total); err != nil {
		return nil, fmt.Errorf("credit check-in balance: %w", err)
	}
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
	}
	if s.billingCache != nil {
		go func(uid int64) {
			cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = s.billingCache.InvalidateUserBalance(cacheCtx, uid)
		}(userID)
	}

	newBalance := 0.0
	if u, uErr := s.userRepo.GetByID(ctx, userID); uErr == nil && u != nil {
		newBalance = u.Balance
	}
	status, err := s.GetDailyCheckinStatus(ctx, userID)
	if err != nil {
		return nil, err
	}

	record := DailyCheckinRecord{
		Date:         todayDate,
		RewardAmount: reward,
		BonusAmount:  bonus,
		TotalAmount:  total,
		StreakDays:   nextStreak,
		CreatedAt:    now,
	}
	return &DailyCheckinClaimResult{
		Record:     record,
		NewBalance: newBalance,
		Status:     *status,
	}, nil
}

var allowedWebhookTypes = map[string]bool{
	"serverchan": true,
	"pushplus":   true,
	"feishu":     true,
	"dingtalk":   true,
	"wecom":      true,
	"telegram":   true,
	"generic":    true,
}

func isSafePublicIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	if ip4 := ip.To4(); ip4 != nil {
		// Block 100.64.0.0/10 (CGNAT) and 0.0.0.0/8
		if ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
			return false
		}
		if ip4[0] == 0 {
			return false
		}
	}
	return true
}

func validateWebhookURL(rawURL string) (*url.URL, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" || len(rawURL) > 1024 {
		return nil, ErrInvalidWebhookURL
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" {
		return nil, ErrInvalidWebhookURL
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return nil, ErrInvalidWebhookURL
	}
	if ip := net.ParseIP(host); ip != nil && !isSafePublicIP(ip) {
		return nil, ErrInvalidWebhookURL
	}
	return parsed, nil
}

func buildWebhookPayload(webhookType, title, body string, balance, threshold float64, siteName, rechargeURL string) map[string]any {
	fullText := title + "\n" + body
	switch webhookType {
	case "feishu":
		return map[string]any{
			"msg_type": "text",
			"content":  map[string]any{"text": fullText},
		}
	case "dingtalk":
		return map[string]any{
			"msgtype": "text",
			"text":    map[string]any{"content": fullText},
		}
	case "wecom":
		return map[string]any{
			"msgtype": "text",
			"text":    map[string]any{"content": fullText},
		}
	case "serverchan":
		return map[string]any{
			"title": title,
			"desp":  body,
		}
	case "pushplus":
		return map[string]any{
			"title":    title,
			"content":  body,
			"template": "txt",
		}
	case "telegram":
		return map[string]any{
			"text": fullText,
		}
	default:
		return map[string]any{
			"event":        "balance_low",
			"title":        title,
			"message":      body,
			"balance":      balance,
			"threshold":    threshold,
			"site_name":    siteName,
			"recharge_url": rechargeURL,
			"timestamp":    time.Now().UTC().Format(time.RFC3339),
		}
	}
}

func newSSRFProtectedWebhookClient() *http.Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, ipAddr := range ips {
				if isSafePublicIP(ipAddr.IP) {
					return dialer.DialContext(ctx, network, net.JoinHostPort(ipAddr.IP.String(), port))
				}
			}
			return nil, ErrInvalidWebhookURL
		},
	}
	return &http.Client{
		Timeout:   userWebhookHTTPTimeout,
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func sendBalanceWebhookNotification(
	ctx context.Context,
	cfg UserBalanceWebhookConfig,
	siteName, username string,
	balance, threshold float64,
	rechargeURL string,
	isTest bool,
) error {
	if _, err := validateWebhookURL(cfg.WebhookURL); err != nil {
		return err
	}
	if siteName == "" {
		siteName = defaultSiteName
	}
	title := fmt.Sprintf("[%s] 余额不足预警", siteName)
	body := fmt.Sprintf("用户 %s 当前余额为 $%.2f，已低于您设置的预警阈值 $%.2f，请及时前往控制台充值以免影响使用。", username, balance, threshold)
	if isTest {
		title = fmt.Sprintf("[%s] 余额预警推送测试", siteName)
		body = fmt.Sprintf("您好 %s，这是一条来自 %s 的测试通知。当前余额 $%.2f，预警阈值 $%.2f，Webhook 推送已配置成功！", username, siteName, balance, threshold)
	}
	if rechargeURL != "" {
		body += "\n充值地址：" + rechargeURL
	}

	payload := buildWebhookPayload(cfg.WebhookType, title, body, balance, threshold, siteName, rechargeURL)
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSpace(cfg.WebhookURL), bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "Sub2API-BalanceNotify/1.0")

	client := newSSRFProtectedWebhookClient()
	//nolint:gosec // URL scheme, host, redirects and resolved dial IPs are validated by validateWebhookURL + custom DialContext.
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func loadUserBalanceWebhookConfig(ctx context.Context, settingRepo SettingRepository, userID int64) (*UserBalanceWebhookConfig, error) {
	if settingRepo == nil || userID <= 0 {
		return &UserBalanceWebhookConfig{WebhookType: "serverchan", Threshold: 5.0}, nil
	}
	now := time.Now()
	userWebhookCacheMu.RLock()
	if entry, ok := userWebhookCache[userID]; ok && now.Before(entry.expiresAt) {
		userWebhookCacheMu.RUnlock()
		if entry.cfg == nil {
			return &UserBalanceWebhookConfig{WebhookType: "serverchan", Threshold: 5.0}, nil
		}
		cp := *entry.cfg
		return &cp, nil
	}
	userWebhookCacheMu.RUnlock()

	raw, err := settingRepo.GetValue(ctx, userBalanceWebhookSettingPrefix+strconv.FormatInt(userID, 10))
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			userWebhookCacheMu.Lock()
			userWebhookCache[userID] = cachedUserWebhook{cfg: nil, expiresAt: now.Add(userWebhookCacheTTL)}
			userWebhookCacheMu.Unlock()
			return &UserBalanceWebhookConfig{WebhookType: "serverchan", Threshold: 5.0}, nil
		}
		return nil, err
	}
	var cfg UserBalanceWebhookConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return &UserBalanceWebhookConfig{WebhookType: "serverchan", Threshold: 5.0}, nil
	}
	if !allowedWebhookTypes[cfg.WebhookType] {
		cfg.WebhookType = "generic"
	}
	cp := cfg
	userWebhookCacheMu.Lock()
	userWebhookCache[userID] = cachedUserWebhook{cfg: &cp, expiresAt: now.Add(userWebhookCacheTTL)}
	userWebhookCacheMu.Unlock()
	return &cfg, nil
}

func saveUserBalanceWebhookConfig(ctx context.Context, settingRepo SettingRepository, userID int64, cfg UserBalanceWebhookConfig) (*UserBalanceWebhookConfig, error) {
	if settingRepo == nil || userID <= 0 {
		return nil, errors.New("setting repository not configured")
	}
	cfg.WebhookType = strings.ToLower(strings.TrimSpace(cfg.WebhookType))
	if cfg.WebhookType == "" {
		cfg.WebhookType = "generic"
	}
	if !allowedWebhookTypes[cfg.WebhookType] {
		return nil, ErrInvalidWebhookType
	}
	cfg.WebhookURL = strings.TrimSpace(cfg.WebhookURL)
	if cfg.Threshold < 0 {
		cfg.Threshold = 0
	}
	if cfg.Enabled {
		if _, err := validateWebhookURL(cfg.WebhookURL); err != nil {
			return nil, err
		}
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	if err := settingRepo.Set(ctx, userBalanceWebhookSettingPrefix+strconv.FormatInt(userID, 10), string(raw)); err != nil {
		return nil, fmt.Errorf("save webhook config: %w", err)
	}
	invalidateUserWebhookCache(userID)
	return &cfg, nil
}

func (s *UserService) GetUserBalanceWebhookConfig(ctx context.Context, userID int64) (*UserBalanceWebhookConfig, error) {
	return loadUserBalanceWebhookConfig(ctx, s.settingRepo, userID)
}

func (s *UserService) SaveUserBalanceWebhookConfig(ctx context.Context, userID int64, cfg UserBalanceWebhookConfig) (*UserBalanceWebhookConfig, error) {
	return saveUserBalanceWebhookConfig(ctx, s.settingRepo, userID, cfg)
}

func (s *UserService) TestUserBalanceWebhook(ctx context.Context, userID int64, cfg UserBalanceWebhookConfig) error {
	cfg.WebhookType = strings.ToLower(strings.TrimSpace(cfg.WebhookType))
	if cfg.WebhookType == "" {
		cfg.WebhookType = "generic"
	}
	if !allowedWebhookTypes[cfg.WebhookType] {
		return ErrInvalidWebhookType
	}
	if cfg.WebhookURL == "" {
		saved, err := s.GetUserBalanceWebhookConfig(ctx, userID)
		if err != nil {
			return err
		}
		cfg.WebhookURL = saved.WebhookURL
		if cfg.Threshold <= 0 {
			cfg.Threshold = saved.Threshold
		}
	}
	username := fmt.Sprintf("#%d", userID)
	balance := 0.0
	if u, err := s.userRepo.GetByID(ctx, userID); err == nil && u != nil {
		if u.Username != "" {
			username = u.Username
		} else if u.Email != "" {
			username = u.Email
		}
		balance = u.Balance
	}
	siteName := defaultSiteName
	if s.settingRepo != nil {
		if name, err := s.settingRepo.GetValue(ctx, SettingKeySiteName); err == nil && strings.TrimSpace(name) != "" {
			siteName = strings.TrimSpace(name)
		}
	}
	return sendBalanceWebhookNotification(ctx, cfg, siteName, username, balance, cfg.Threshold, "", true)
}

// dispatchBalanceLowWebhookAsync fires the user's self-service low-balance webhook when their balance
// crosses below their webhook threshold (independent of SMTP/email configuration).
func (s *BalanceNotifyService) dispatchBalanceLowWebhookAsync(ctx context.Context, user *User, oldBalance, newBalance float64) {
	if s == nil || s.settingRepo == nil || user == nil || user.ID <= 0 {
		return
	}
	cfg, err := loadUserBalanceWebhookConfig(ctx, s.settingRepo, user.ID)
	if err != nil || cfg == nil || !cfg.Enabled || cfg.WebhookURL == "" || cfg.Threshold <= 0 {
		return
	}
	if !crossedDownward(oldBalance, newBalance, cfg.Threshold) {
		return
	}
	if cfg.LastNotifiedAt != nil && time.Since(*cfg.LastNotifiedAt) < userWebhookDedupWindow {
		return
	}
	siteName := s.getSiteName(ctx)
	_, _, rechargeURL := s.getBalanceNotifyConfig(ctx)
	username := user.Username
	if username == "" {
		username = user.Email
	}
	userID := user.ID
	cfgCopy := *cfg
	go func() {
		sendCtx, cancel := context.WithTimeout(context.Background(), userWebhookHTTPTimeout+2*time.Second)
		defer cancel()
		if sendErr := sendBalanceWebhookNotification(sendCtx, cfgCopy, siteName, username, newBalance, cfgCopy.Threshold, rechargeURL, false); sendErr != nil {
			slog.Warn("balance webhook notify failed", "user_id", userID, "type", cfgCopy.WebhookType, "err", sendErr.Error())
			return
		}
		now := time.Now().UTC()
		cfgCopy.LastNotifiedAt = &now
		_, _ = saveUserBalanceWebhookConfig(sendCtx, s.settingRepo, userID, cfgCopy)
	}()
}
