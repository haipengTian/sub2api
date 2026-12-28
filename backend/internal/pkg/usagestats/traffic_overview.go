package usagestats

import "time"

// TrafficOverviewFilter defines query filters for the admin traffic & routing overview.
type TrafficOverviewFilter struct {
	StartTime   time.Time
	EndTime     time.Time
	Platform    string
	Model       string
	GroupID     int64
	UserID      int64
	AccountID   int64
	TopUsers    int
	TopAccounts int
}

// TrafficOverviewResponse aggregates account health, user spend/runway, and user->group->account routing.
type TrafficOverviewResponse struct {
	Summary  TrafficOverviewSummary `json:"summary"`
	Flow     TrafficFlowGraph       `json:"flow"`
	Accounts []TrafficAccountLedger `json:"accounts"`
	Users    []TrafficUserLedger    `json:"users"`
	Alerts   []TrafficOverviewAlert `json:"alerts"`
	Models   []string               `json:"models"`
	Groups   []TrafficGroupOption   `json:"groups"`
}

type TrafficGroupOption struct {
	ID                 int64   `json:"id"`
	Name               string  `json:"name"`
	Platform           string  `json:"platform"`
	RateMultiplier     float64 `json:"rate_multiplier"`
	Status             string  `json:"status"`
	AffinityEnabled    bool    `json:"affinity_enabled"`
	MaxUsersPerAccount int     `json:"max_users_per_account"`
	BoundUsersCount    int     `json:"bound_users_count"`
}

type GroupAffinityPolicy struct {
	GroupID            int64 `json:"group_id"`
	Enabled            bool  `json:"enabled"`
	MaxUsersPerAccount int   `json:"max_users_per_account"`
}

type UserGroupAffinityBinding struct {
	UserID     int64  `json:"user_id"`
	GroupID    int64  `json:"group_id"`
	AccountID  int64  `json:"account_id"`
	AssignedBy string `json:"assigned_by"`
}

type GroupAffinityRebalanceResult struct {
	GroupID            int64 `json:"group_id"`
	HealthyAccounts    int   `json:"healthy_accounts"`
	TotalUsersBalanced int   `json:"total_users_balanced"`
	ReassignedCount    int   `json:"reassigned_count"`
	PreservedManual    int   `json:"preserved_manual"`
}

type TrafficAccountBoundUser struct {
	UserID     int64  `json:"user_id"`
	GroupID    int64  `json:"group_id"`
	GroupName  string `json:"group_name"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	AssignedBy string `json:"assigned_by"`
}

type TrafficUserPinnedAccount struct {
	GroupID     int64  `json:"group_id"`
	GroupName   string `json:"group_name"`
	AccountID   int64  `json:"account_id"`
	AccountName string `json:"account_name"`
	AssignedBy  string `json:"assigned_by"`
}

type TrafficOverviewSummary struct {
	TotalRequests        int64   `json:"total_requests"`
	SuccessRequests      int64   `json:"success_requests"`
	FailedRequests       int64   `json:"failed_requests"`
	SuccessRate          float64 `json:"success_rate"`
	TotalTokens          int64   `json:"total_tokens"`
	TotalImages          int64   `json:"total_images"`
	TotalActualCost      float64 `json:"total_actual_cost"`
	TotalAccountCost     float64 `json:"total_account_cost"`
	GrossProfit          float64 `json:"gross_profit"`
	GrossMarginPct       float64 `json:"gross_margin_pct"`
	ActiveUsers          int     `json:"active_users"`
	TotalUsers           int     `json:"total_users"`
	ActiveAccounts       int     `json:"active_accounts"`
	TotalAccounts        int     `json:"total_accounts"`
	HealthyAccounts      int     `json:"healthy_accounts"`
	WarningAccounts      int     `json:"warning_accounts"`
	IdleAccounts         int     `json:"idle_accounts"`
	LowBalanceUsers      int     `json:"low_balance_users"`
	DriftingUsers        int     `json:"drifting_users"`
	ConcentratedAccounts int     `json:"concentrated_accounts"`
}

type TrafficFlowGraph struct {
	Users              []TrafficFlowUserNode     `json:"users"`
	Groups             []TrafficFlowGroupNode    `json:"groups"`
	Accounts           []TrafficFlowAccountNode  `json:"accounts"`
	UserGroupLinks     []TrafficUserGroupLink    `json:"user_group_links"`
	GroupAccountLinks  []TrafficGroupAccountLink `json:"group_account_links"`
	Paths              []TrafficThreeHopPath     `json:"paths"`
	AllPaths           []TrafficThreeHopPath     `json:"all_paths"`
	OtherUsersCount    int                       `json:"other_users_count"`
	OtherAccountsCount int                       `json:"other_accounts_count"`
}

type TrafficFlowUserNode struct {
	ID          int64   `json:"id"`
	Username    string  `json:"username"`
	Email       string  `json:"email"`
	IsOther     bool    `json:"is_other,omitempty"`
	Requests    int64   `json:"requests"`
	Tokens      int64   `json:"tokens"`
	ActualCost  float64 `json:"actual_cost"`
	AccountCost float64 `json:"account_cost"`
}

type TrafficFlowGroupNode struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	Platform       string  `json:"platform"`
	RateMultiplier float64 `json:"rate_multiplier"`
	Requests       int64   `json:"requests"`
	Tokens         int64   `json:"tokens"`
	ActualCost     float64 `json:"actual_cost"`
	AccountCost    float64 `json:"account_cost"`
}

type TrafficFlowAccountNode struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Platform     string  `json:"platform"`
	Type         string  `json:"type"`
	Status       string  `json:"status"`
	HealthStatus string  `json:"health_status"`
	IsOther      bool    `json:"is_other,omitempty"`
	Requests     int64   `json:"requests"`
	Tokens       int64   `json:"tokens"`
	ActualCost   float64 `json:"actual_cost"`
	AccountCost  float64 `json:"account_cost"`
}

type TrafficUserGroupLink struct {
	UserID      int64   `json:"user_id"`
	GroupID     int64   `json:"group_id"`
	Requests    int64   `json:"requests"`
	Tokens      int64   `json:"tokens"`
	ActualCost  float64 `json:"actual_cost"`
	AccountCost float64 `json:"account_cost"`
}

type TrafficGroupAccountLink struct {
	GroupID     int64   `json:"group_id"`
	AccountID   int64   `json:"account_id"`
	Requests    int64   `json:"requests"`
	Tokens      int64   `json:"tokens"`
	ActualCost  float64 `json:"actual_cost"`
	AccountCost float64 `json:"account_cost"`
}

type TrafficThreeHopPath struct {
	UserID      int64   `json:"user_id"`
	GroupID     int64   `json:"group_id"`
	AccountID   int64   `json:"account_id"`
	Requests    int64   `json:"requests"`
	Tokens      int64   `json:"tokens"`
	ActualCost  float64 `json:"actual_cost"`
	AccountCost float64 `json:"account_cost"`
}

type TrafficAccountTopUser struct {
	UserID     int64   `json:"user_id"`
	Username   string  `json:"username"`
	Email      string  `json:"email"`
	Requests   int64   `json:"requests"`
	ActualCost float64 `json:"actual_cost"`
	SharePct   float64 `json:"share_pct"`
}

type TrafficTopModel struct {
	Model      string  `json:"model"`
	Requests   int64   `json:"requests"`
	Tokens     int64   `json:"tokens"`
	ActualCost float64 `json:"actual_cost"`
}

type TrafficAccountLedger struct {
	ID                  int64                     `json:"id"`
	Name                string                    `json:"name"`
	Platform            string                    `json:"platform"`
	Type                string                    `json:"type"`
	Status              string                    `json:"status"`
	Schedulable         bool                      `json:"schedulable"`
	Priority            int                       `json:"priority"`
	Concurrency         int                       `json:"concurrency"`
	RateMultiplier      float64                   `json:"rate_multiplier"`
	HealthStatus        string                    `json:"health_status"`
	HealthReason        string                    `json:"health_reason,omitempty"`
	RateLimitResetAt    *time.Time                `json:"rate_limit_reset_at,omitempty"`
	OverloadUntil       *time.Time                `json:"overload_until,omitempty"`
	TempUnschedulableAt *time.Time                `json:"temp_unschedulable_until,omitempty"`
	LastUsedAt          *time.Time                `json:"last_used_at,omitempty"`
	GroupNames          []string                  `json:"group_names"`
	Requests            int64                     `json:"requests"`
	FailedRequests      int64                     `json:"failed_requests"`
	SuccessRate         float64                   `json:"success_rate"`
	Tokens              int64                     `json:"tokens"`
	Images              int64                     `json:"images"`
	AvgDurationMs       float64                   `json:"avg_duration_ms"`
	AvgFirstTokenMs     float64                   `json:"avg_first_token_ms"`
	P95FirstTokenMs     float64                   `json:"p95_first_token_ms"`
	ActualCost          float64                   `json:"actual_cost"`
	AccountCost         float64                   `json:"account_cost"`
	GrossProfit         float64                   `json:"gross_profit"`
	GrossMarginPct      float64                   `json:"gross_margin_pct"`
	UniqueUsers         int                       `json:"unique_users"`
	GroupSharePct       float64                   `json:"group_share_pct"`
	ConcentrationAlert  string                    `json:"concentration_alert"` // "high" | "ok"
	BoundUserCount      int                       `json:"bound_user_count"`
	BoundUsers          []TrafficAccountBoundUser `json:"bound_users"`
	TopUsers            []TrafficAccountTopUser   `json:"top_users"`
	TopModels           []TrafficTopModel         `json:"top_models"`
}

type TrafficUserAPIKeyBrief struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	GroupID   *int64 `json:"group_id,omitempty"`
	GroupName string `json:"group_name"`
	Status    string `json:"status"`
}

type TrafficUserTopAccount struct {
	AccountID   int64   `json:"account_id"`
	AccountName string  `json:"account_name"`
	Platform    string  `json:"platform"`
	Requests    int64   `json:"requests"`
	ActualCost  float64 `json:"actual_cost"`
	SharePct    float64 `json:"share_pct"`
}

type TrafficUserLedger struct {
	ID                     int64                      `json:"id"`
	Username               string                     `json:"username"`
	Email                  string                     `json:"email"`
	Status                 string                     `json:"status"`
	Balance                float64                    `json:"balance"`
	FrozenBalance          float64                    `json:"frozen_balance"`
	TotalRecharged         float64                    `json:"total_recharged"`
	Concurrency            int                        `json:"concurrency"`
	LastActiveAt           *time.Time                 `json:"last_active_at,omitempty"`
	Requests               int64                      `json:"requests"`
	FailedRequests         int64                      `json:"failed_requests"`
	Tokens                 int64                      `json:"tokens"`
	Images                 int64                      `json:"images"`
	ActualCost             float64                    `json:"actual_cost"`
	AccountCost            float64                    `json:"account_cost"`
	GrossProfit            float64                    `json:"gross_profit"`
	GrossMarginPct         float64                    `json:"gross_margin_pct"`
	DailyAvgCost7d         float64                    `json:"daily_avg_cost_7d"`
	EstimatedDaysLeft      *float64                   `json:"estimated_days_left,omitempty"`
	BalanceAlert           string                     `json:"balance_alert"`
	DistinctAccounts       int                        `json:"distinct_accounts"`
	PrimaryAccountSharePct float64                    `json:"primary_account_share_pct"`
	StabilityStatus        string                     `json:"stability_status"` // "stable" | "drifting" | "scattered"
	PinnedAccounts         []TrafficUserPinnedAccount `json:"pinned_accounts"`
	APIKeys                []TrafficUserAPIKeyBrief   `json:"api_keys"`
	TopModels              []TrafficTopModel          `json:"top_models"`
	TopAccounts            []TrafficUserTopAccount    `json:"top_accounts"`
}

type TrafficOverviewAlert struct {
	Severity   string `json:"severity"` // "critical" | "warning" | "info"
	Kind       string `json:"kind"`     // "account_error" | "account_rate_limited" | "account_overloaded" | "negative_margin" | "low_balance" | "idle_account"
	EntityType string `json:"entity_type"`
	EntityID   int64  `json:"entity_id"`
	EntityName string `json:"entity_name"`
	Message    string `json:"message"`
}

// RouteDiagnoseFilter defines parameters for simulating & inspecting a route.
type RouteDiagnoseFilter struct {
	UserID   int64
	APIKeyID int64
	GroupID  int64
	Model    string
}

type RouteDiagnoseResponse struct {
	Model          string                   `json:"model"`
	User           *RouteDiagnoseUser       `json:"user,omitempty"`
	APIKey         *RouteDiagnoseAPIKey     `json:"api_key,omitempty"`
	Group          *RouteDiagnoseGroup      `json:"group,omitempty"`
	AvailableKeys  []TrafficUserAPIKeyBrief `json:"available_keys"`
	Candidates     []RouteDiagnoseCandidate `json:"candidates"`
	RecentHits     []RouteDiagnoseActualHit `json:"recent_hits"`
	EligibleCount  int                      `json:"eligible_count"`
	SkippedCount   int                      `json:"skipped_count"`
	SummaryMessage string                   `json:"summary_message"`
}

type RouteDiagnoseUser struct {
	ID       int64   `json:"id"`
	Username string  `json:"username"`
	Email    string  `json:"email"`
	Balance  float64 `json:"balance"`
	Status   string  `json:"status"`
}

type RouteDiagnoseAPIKey struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	GroupID   *int64 `json:"group_id,omitempty"`
	GroupName string `json:"group_name"`
	Status    string `json:"status"`
}

type RouteDiagnoseGroup struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	Platform       string  `json:"platform"`
	RateMultiplier float64 `json:"rate_multiplier"`
	IsExclusive    bool    `json:"is_exclusive"`
	Status         string  `json:"status"`
}

type RouteDiagnoseCandidate struct {
	AccountID          int64      `json:"account_id"`
	Name               string     `json:"name"`
	Platform           string     `json:"platform"`
	Type               string     `json:"type"`
	EffectivePriority  int        `json:"effective_priority"`
	AccountPriority    int        `json:"account_priority"`
	GroupPriority      int        `json:"group_priority"`
	Concurrency        int        `json:"concurrency"`
	RateMultiplier     float64    `json:"rate_multiplier"`
	Status             string     `json:"status"`
	Schedulable        bool       `json:"schedulable"`
	HealthStatus       string     `json:"health_status"`
	Eligible           bool       `json:"eligible"`
	SkipReasons        []string   `json:"skip_reasons"`
	RateLimitResetAt   *time.Time `json:"rate_limit_reset_at,omitempty"`
	OverloadUntil      *time.Time `json:"overload_until,omitempty"`
	Recent24hRequests  int64      `json:"recent_24h_requests"`
	Recent24hErrors    int64      `json:"recent_24h_errors"`
	Recent24hAvgTTFTMs float64    `json:"recent_24h_avg_ttft_ms"`
}

type RouteDiagnoseActualHit struct {
	AccountID   int64   `json:"account_id"`
	AccountName string  `json:"account_name"`
	Requests    int64   `json:"requests"`
	SharePct    float64 `json:"share_pct"`
	ActualCost  float64 `json:"actual_cost"`
	AvgTTFTMs   float64 `json:"avg_ttft_ms"`
}
