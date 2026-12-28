package repository

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

const (
	defaultTrafficTopUsers    = 8
	defaultTrafficTopAccounts = 8
	maxTrafficTopLimit        = 100
	trafficOtherNodeID        = int64(-1)
)

func classifyAccountHealth(
	now time.Time,
	status string,
	schedulable bool,
	requests int64,
	rateLimitResetAt, overloadUntil, tempUnschedulableUntil *time.Time,
	errorMessage, tempReason string,
) (string, string) {
	statusNorm := strings.ToLower(strings.TrimSpace(status))
	if statusNorm == "error" {
		reason := strings.TrimSpace(errorMessage)
		if reason == "" {
			reason = "account status is error"
		}
		return "error", reason
	}
	if statusNorm != "active" && statusNorm != "" {
		return "disabled", fmt.Sprintf("status=%s", statusNorm)
	}
	if overloadUntil != nil && overloadUntil.After(now) {
		return "overloaded", fmt.Sprintf("overloaded until %s", overloadUntil.Format("15:04:05"))
	}
	if rateLimitResetAt != nil && rateLimitResetAt.After(now) {
		return "rate_limited", fmt.Sprintf("rate limited until %s", rateLimitResetAt.Format("15:04:05"))
	}
	if tempUnschedulableUntil != nil && tempUnschedulableUntil.After(now) {
		reason := strings.TrimSpace(tempReason)
		if reason == "" {
			reason = fmt.Sprintf("paused until %s", tempUnschedulableUntil.Format("15:04:05"))
		}
		return "temp_unschedulable", reason
	}
	if !schedulable {
		return "disabled", "schedulable=false"
	}
	if requests == 0 {
		return "idle", ""
	}
	return "healthy", ""
}

func computeGrossMarginPct(actualCost, accountCost float64) float64 {
	if actualCost <= 0 {
		if accountCost > 0 {
			return -100
		}
		return 0
	}
	pct := ((actualCost - accountCost) / actualCost) * 100
	if math.IsNaN(pct) || math.IsInf(pct, 0) {
		return 0
	}
	return math.Round(pct*10) / 10
}

func computeBalanceRunway(balance, dailyAvg7d float64) (*float64, string) {
	if balance <= 0 {
		zero := 0.0
		if dailyAvg7d > 0 {
			return &zero, "critical"
		}
		return nil, "warning"
	}
	if dailyAvg7d <= 0.0001 {
		return nil, "ok"
	}
	days := balance / dailyAvg7d
	rounded := math.Round(days*10) / 10
	switch {
	case days < 3:
		return &rounded, "critical"
	case days < 7:
		return &rounded, "warning"
	default:
		return &rounded, "ok"
	}
}

func evaluateCandidateEligibility(
	now time.Time,
	status string,
	schedulable bool,
	rateLimitResetAt, overloadUntil, tempUnschedulableUntil *time.Time,
	errorMessage, tempReason string,
) (bool, []string) {
	reasons := make([]string, 0)
	statusNorm := strings.ToLower(strings.TrimSpace(status))
	if statusNorm != "active" {
		if statusNorm == "error" && strings.TrimSpace(errorMessage) != "" {
			reasons = append(reasons, fmt.Sprintf("账号状态异常: %s", strings.TrimSpace(errorMessage)))
		} else {
			reasons = append(reasons, fmt.Sprintf("账号状态为 %s", statusNorm))
		}
	}
	if !schedulable {
		reasons = append(reasons, "已关闭调度 (schedulable=false)")
	}
	if overloadUntil != nil && overloadUntil.After(now) {
		reasons = append(reasons, fmt.Sprintf("上游过载冷却中（至 %s）", overloadUntil.Format("15:04:05")))
	}
	if rateLimitResetAt != nil && rateLimitResetAt.After(now) {
		reasons = append(reasons, fmt.Sprintf("触发限流冷却中（至 %s）", rateLimitResetAt.Format("15:04:05")))
	}
	if tempUnschedulableUntil != nil && tempUnschedulableUntil.After(now) {
		msg := fmt.Sprintf("临时不可调度（至 %s）", tempUnschedulableUntil.Format("15:04:05"))
		if strings.TrimSpace(tempReason) != "" {
			msg += ": " + strings.TrimSpace(tempReason)
		}
		reasons = append(reasons, msg)
	}
	return len(reasons) == 0, reasons
}

func buildUsageScopeConditions(filter usagestats.TrafficOverviewFilter, startArgIdx int) (string, []any) {
	conds := []string{
		fmt.Sprintf("ul.created_at >= $%d", startArgIdx),
		fmt.Sprintf("ul.created_at < $%d", startArgIdx+1),
	}
	args := []any{filter.StartTime.UTC(), filter.EndTime.UTC()}
	if p := strings.TrimSpace(filter.Platform); p != "" {
		conds = append(conds, fmt.Sprintf("COALESCE(NULLIF(a.platform, ''), NULLIF(g.platform, ''), '') = $%d", len(args)+startArgIdx))
		args = append(args, p)
	}
	if m := strings.TrimSpace(filter.Model); m != "" {
		conds = append(conds, fmt.Sprintf("COALESCE(NULLIF(ul.requested_model, ''), ul.model) = $%d", len(args)+startArgIdx))
		args = append(args, m)
	}
	if filter.GroupID > 0 {
		conds = append(conds, fmt.Sprintf("ul.group_id = $%d", len(args)+startArgIdx))
		args = append(args, filter.GroupID)
	}
	if filter.UserID > 0 {
		conds = append(conds, fmt.Sprintf("ul.user_id = $%d", len(args)+startArgIdx))
		args = append(args, filter.UserID)
	}
	if filter.AccountID > 0 {
		conds = append(conds, fmt.Sprintf("ul.account_id = $%d", len(args)+startArgIdx))
		args = append(args, filter.AccountID)
	}
	return strings.Join(conds, " AND "), args
}

// GetTrafficOverview aggregates live account health, user spend/runway, and user->group->account routing.
func (r *usageLogRepository) GetTrafficOverview(ctx context.Context, filter usagestats.TrafficOverviewFilter) (*usagestats.TrafficOverviewResponse, error) {
	now := time.Now()
	if filter.TopUsers <= 0 || filter.TopUsers > maxTrafficTopLimit {
		filter.TopUsers = defaultTrafficTopUsers
	}
	if filter.TopAccounts <= 0 || filter.TopAccounts > maxTrafficTopLimit {
		filter.TopAccounts = defaultTrafficTopAccounts
	}

	resp := &usagestats.TrafficOverviewResponse{
		Flow: usagestats.TrafficFlowGraph{
			Users:             []usagestats.TrafficFlowUserNode{},
			Groups:            []usagestats.TrafficFlowGroupNode{},
			Accounts:          []usagestats.TrafficFlowAccountNode{},
			UserGroupLinks:    []usagestats.TrafficUserGroupLink{},
			GroupAccountLinks: []usagestats.TrafficGroupAccountLink{},
			Paths:             []usagestats.TrafficThreeHopPath{},
			AllPaths:          []usagestats.TrafficThreeHopPath{},
		},
		Accounts: []usagestats.TrafficAccountLedger{},
		Users:    []usagestats.TrafficUserLedger{},
		Alerts:   []usagestats.TrafficOverviewAlert{},
		Models:   []string{},
		Groups:   []usagestats.TrafficGroupOption{},
	}

	// 1. Load active groups catalog for filter options & flow labels.
	groupMap := make(map[int64]usagestats.TrafficGroupOption)
	groupRows, err := r.sql.QueryContext(ctx, `
		SELECT id, name, platform, rate_multiplier, status
		FROM groups
		WHERE deleted_at IS NULL
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query groups: %w", err)
	}
	for groupRows.Next() {
		var g usagestats.TrafficGroupOption
		if err := groupRows.Scan(&g.ID, &g.Name, &g.Platform, &g.RateMultiplier, &g.Status); err != nil {
			_ = groupRows.Close()
			return nil, fmt.Errorf("scan group: %w", err)
		}
		groupMap[g.ID] = g
		resp.Groups = append(resp.Groups, g)
	}
	_ = groupRows.Close()

	// 1b. Load optional group affinity policies & user->account durable bindings.
	if polRows, polErr := r.sql.QueryContext(ctx, `
		SELECT group_id, enabled, max_users_per_account
		FROM group_affinity_policies
	`); polErr == nil {
		for polRows.Next() {
			var gid int64
			var enabled bool
			var maxUsers int
			if scanErr := polRows.Scan(&gid, &enabled, &maxUsers); scanErr == nil {
				if g, ok := groupMap[gid]; ok {
					g.AffinityEnabled = enabled
					g.MaxUsersPerAccount = maxUsers
					groupMap[gid] = g
				}
			}
		}
		_ = polRows.Close()
	}

	type rawAffinityRow struct {
		userID     int64
		groupID    int64
		accountID  int64
		assignedBy string
	}
	var affinityRows []rawAffinityRow
	if affRows, affErr := r.sql.QueryContext(ctx, `
		SELECT user_id, group_id, account_id, assigned_by
		FROM user_group_account_affinities
		ORDER BY group_id ASC, account_id ASC, user_id ASC
	`); affErr == nil {
		for affRows.Next() {
			var row rawAffinityRow
			if scanErr := affRows.Scan(&row.userID, &row.groupID, &row.accountID, &row.assignedBy); scanErr == nil {
				affinityRows = append(affinityRows, row)
				if g, ok := groupMap[row.groupID]; ok {
					g.BoundUsersCount++
					groupMap[row.groupID] = g
				}
			}
		}
		_ = affRows.Close()
	}
	for i := range resp.Groups {
		if g, ok := groupMap[resp.Groups[i].ID]; ok {
			resp.Groups[i] = g
		}
	}

	// 2. Load account -> group names mapping.
	accountGroups := make(map[int64][]string)
	agRows, err := r.sql.QueryContext(ctx, `
		SELECT ag.account_id, g.name
		FROM account_groups ag
		JOIN groups g ON g.id = ag.group_id AND g.deleted_at IS NULL
		ORDER BY ag.priority ASC, g.id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query account groups: %w", err)
	}
	for agRows.Next() {
		var accountID int64
		var groupName string
		if err := agRows.Scan(&accountID, &groupName); err != nil {
			_ = agRows.Close()
			return nil, fmt.Errorf("scan account group: %w", err)
		}
		accountGroups[accountID] = append(accountGroups[accountID], groupName)
	}
	_ = agRows.Close()

	// 3. Aggregate 3-hop usage paths (user_id, group_id, account_id) for the selected window.
	whereClause, whereArgs := buildUsageScopeConditions(filter, 1)
	pathQuery := fmt.Sprintf(`
		SELECT
			ul.user_id,
			COALESCE(ul.group_id, 0) AS group_id,
			ul.account_id,
			COUNT(*) AS requests,
			COUNT(*) FILTER (WHERE ul.actual_cost <= 0) AS failed_requests,
			COALESCE(SUM(ul.input_tokens + ul.output_tokens + ul.cache_creation_tokens + ul.cache_read_tokens), 0) AS tokens,
			COALESCE(SUM(ul.image_count), 0) AS images,
			COALESCE(SUM(ul.actual_cost), 0) AS actual_cost,
			COALESCE(SUM(COALESCE(ul.account_stats_cost, ul.total_cost) * COALESCE(ul.account_rate_multiplier, 1)), 0) AS account_cost
		FROM usage_logs ul
		LEFT JOIN accounts a ON a.id = ul.account_id
		LEFT JOIN groups g ON g.id = ul.group_id
		WHERE %s
		GROUP BY ul.user_id, COALESCE(ul.group_id, 0), ul.account_id
	`, whereClause)

	type pathAgg struct {
		userID      int64
		groupID     int64
		accountID   int64
		requests    int64
		failed      int64
		tokens      int64
		images      int64
		actualCost  float64
		accountCost float64
	}
	var allPaths []pathAgg
	userUsageMap := make(map[int64]*pathAgg)
	accountUsageMap := make(map[int64]*pathAgg)
	groupUsageMap := make(map[int64]*pathAgg)

	pRows, err := r.sql.QueryContext(ctx, pathQuery, whereArgs...)
	if err != nil {
		return nil, fmt.Errorf("query traffic paths: %w", err)
	}
	for pRows.Next() {
		var p pathAgg
		if err := pRows.Scan(
			&p.userID, &p.groupID, &p.accountID,
			&p.requests, &p.failed, &p.tokens, &p.images,
			&p.actualCost, &p.accountCost,
		); err != nil {
			_ = pRows.Close()
			return nil, fmt.Errorf("scan traffic path: %w", err)
		}
		allPaths = append(allPaths, p)

		resp.Summary.TotalRequests += p.requests
		resp.Summary.FailedRequests += p.failed
		resp.Summary.TotalTokens += p.tokens
		resp.Summary.TotalImages += p.images
		resp.Summary.TotalActualCost += p.actualCost
		resp.Summary.TotalAccountCost += p.accountCost

		if u, ok := userUsageMap[p.userID]; ok {
			u.requests += p.requests
			u.failed += p.failed
			u.tokens += p.tokens
			u.images += p.images
			u.actualCost += p.actualCost
			u.accountCost += p.accountCost
		} else {
			cp := p
			userUsageMap[p.userID] = &cp
		}
		if a, ok := accountUsageMap[p.accountID]; ok {
			a.requests += p.requests
			a.failed += p.failed
			a.tokens += p.tokens
			a.images += p.images
			a.actualCost += p.actualCost
			a.accountCost += p.accountCost
		} else {
			cp := p
			accountUsageMap[p.accountID] = &cp
		}
		if g, ok := groupUsageMap[p.groupID]; ok {
			g.requests += p.requests
			g.tokens += p.tokens
			g.actualCost += p.actualCost
			g.accountCost += p.accountCost
		} else {
			cp := p
			groupUsageMap[p.groupID] = &cp
		}
	}
	_ = pRows.Close()

	resp.Summary.SuccessRequests = resp.Summary.TotalRequests - resp.Summary.FailedRequests
	if resp.Summary.TotalRequests > 0 {
		resp.Summary.SuccessRate = math.Round((float64(resp.Summary.SuccessRequests)/float64(resp.Summary.TotalRequests))*1000) / 10
	}
	resp.Summary.GrossProfit = resp.Summary.TotalActualCost - resp.Summary.TotalAccountCost
	resp.Summary.GrossMarginPct = computeGrossMarginPct(resp.Summary.TotalActualCost, resp.Summary.TotalAccountCost)

	// 4. Query latency percentiles per account in the selected window.
	type latencyStat struct {
		avgDurationMs   float64
		avgFirstTokenMs float64
		p95FirstTokenMs float64
	}
	accountLatency := make(map[int64]latencyStat)
	latQuery := fmt.Sprintf(`
		SELECT
			ul.account_id,
			COALESCE(AVG(ul.duration_ms) FILTER (WHERE ul.duration_ms IS NOT NULL AND ul.duration_ms > 0), 0) AS avg_duration_ms,
			COALESCE(AVG(ul.first_token_ms) FILTER (WHERE ul.first_token_ms IS NOT NULL AND ul.first_token_ms > 0), 0) AS avg_first_token_ms,
			COALESCE(PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY ul.first_token_ms) FILTER (WHERE ul.first_token_ms IS NOT NULL AND ul.first_token_ms > 0), 0) AS p95_first_token_ms
		FROM usage_logs ul
		LEFT JOIN accounts a ON a.id = ul.account_id
		LEFT JOIN groups g ON g.id = ul.group_id
		WHERE %s
		GROUP BY ul.account_id
	`, whereClause)
	latRows, err := r.sql.QueryContext(ctx, latQuery, whereArgs...)
	if err != nil {
		return nil, fmt.Errorf("query account latency: %w", err)
	}
	for latRows.Next() {
		var accountID int64
		var ls latencyStat
		if err := latRows.Scan(&accountID, &ls.avgDurationMs, &ls.avgFirstTokenMs, &ls.p95FirstTokenMs); err != nil {
			_ = latRows.Close()
			return nil, fmt.Errorf("scan account latency: %w", err)
		}
		accountLatency[accountID] = ls
	}
	_ = latRows.Close()

	// 5. Query model breakdown per account and per user (and distinct models for filter dropdown).
	accountModels := make(map[int64][]usagestats.TrafficTopModel)
	userModels := make(map[int64][]usagestats.TrafficTopModel)
	modelSeen := make(map[string]struct{})

	modelByAccQuery := fmt.Sprintf(`
		SELECT
			ul.account_id,
			COALESCE(NULLIF(ul.requested_model, ''), ul.model) AS model_name,
			COUNT(*) AS requests,
			COALESCE(SUM(ul.input_tokens + ul.output_tokens + ul.cache_creation_tokens + ul.cache_read_tokens), 0) AS tokens,
			COALESCE(SUM(ul.actual_cost), 0) AS actual_cost
		FROM usage_logs ul
		LEFT JOIN accounts a ON a.id = ul.account_id
		LEFT JOIN groups g ON g.id = ul.group_id
		WHERE %s
		GROUP BY ul.account_id, model_name
		ORDER BY ul.account_id ASC, actual_cost DESC, requests DESC
	`, whereClause)
	mAccRows, err := r.sql.QueryContext(ctx, modelByAccQuery, whereArgs...)
	if err != nil {
		return nil, fmt.Errorf("query account models: %w", err)
	}
	for mAccRows.Next() {
		var accountID int64
		var item usagestats.TrafficTopModel
		if err := mAccRows.Scan(&accountID, &item.Model, &item.Requests, &item.Tokens, &item.ActualCost); err != nil {
			_ = mAccRows.Close()
			return nil, fmt.Errorf("scan account model: %w", err)
		}
		if item.Model != "" {
			modelSeen[item.Model] = struct{}{}
		}
		if len(accountModels[accountID]) < 4 {
			accountModels[accountID] = append(accountModels[accountID], item)
		}
	}
	_ = mAccRows.Close()

	modelByUserQuery := fmt.Sprintf(`
		SELECT
			ul.user_id,
			COALESCE(NULLIF(ul.requested_model, ''), ul.model) AS model_name,
			COUNT(*) AS requests,
			COALESCE(SUM(ul.input_tokens + ul.output_tokens + ul.cache_creation_tokens + ul.cache_read_tokens), 0) AS tokens,
			COALESCE(SUM(ul.actual_cost), 0) AS actual_cost
		FROM usage_logs ul
		LEFT JOIN accounts a ON a.id = ul.account_id
		LEFT JOIN groups g ON g.id = ul.group_id
		WHERE %s
		GROUP BY ul.user_id, model_name
		ORDER BY ul.user_id ASC, actual_cost DESC, requests DESC
	`, whereClause)
	mUserRows, err := r.sql.QueryContext(ctx, modelByUserQuery, whereArgs...)
	if err != nil {
		return nil, fmt.Errorf("query user models: %w", err)
	}
	for mUserRows.Next() {
		var userID int64
		var item usagestats.TrafficTopModel
		if err := mUserRows.Scan(&userID, &item.Model, &item.Requests, &item.Tokens, &item.ActualCost); err != nil {
			_ = mUserRows.Close()
			return nil, fmt.Errorf("scan user model: %w", err)
		}
		if len(userModels[userID]) < 4 {
			userModels[userID] = append(userModels[userID], item)
		}
	}
	_ = mUserRows.Close()

	for m := range modelSeen {
		resp.Models = append(resp.Models, m)
	}
	sort.Strings(resp.Models)

	// 6. Load all non-deleted accounts & build account ledger.
	accountConds := []string{"a.deleted_at IS NULL"}
	var accountArgs []any
	if p := strings.TrimSpace(filter.Platform); p != "" {
		accountConds = append(accountConds, fmt.Sprintf("a.platform = $%d", len(accountArgs)+1))
		accountArgs = append(accountArgs, p)
	}
	if filter.AccountID > 0 {
		accountConds = append(accountConds, fmt.Sprintf("a.id = $%d", len(accountArgs)+1))
		accountArgs = append(accountArgs, filter.AccountID)
	}
	if filter.GroupID > 0 {
		accountConds = append(accountConds, fmt.Sprintf("EXISTS (SELECT 1 FROM account_groups ag WHERE ag.account_id = a.id AND ag.group_id = $%d)", len(accountArgs)+1))
		accountArgs = append(accountArgs, filter.GroupID)
	}

	accountQuery := fmt.Sprintf(`
		SELECT
			a.id, a.name, a.platform, a.type, a.status, a.schedulable,
			a.priority, a.concurrency, a.rate_multiplier,
			a.rate_limit_reset_at, a.overload_until, a.temp_unschedulable_until,
			a.last_used_at, COALESCE(a.error_message, ''), COALESCE(a.temp_unschedulable_reason, '')
		FROM accounts a
		WHERE %s
		ORDER BY a.priority ASC, a.id ASC
	`, strings.Join(accountConds, " AND "))

	accountByID := make(map[int64]*usagestats.TrafficAccountLedger)
	accRows, err := r.sql.QueryContext(ctx, accountQuery, accountArgs...)
	if err != nil {
		return nil, fmt.Errorf("query accounts: %w", err)
	}
	for accRows.Next() {
		var item usagestats.TrafficAccountLedger
		var rateLimitResetAt, overloadUntil, tempUnschedulableAt, lastUsedAt sql.NullTime
		var errMsg, tempReason string
		if err := accRows.Scan(
			&item.ID, &item.Name, &item.Platform, &item.Type, &item.Status, &item.Schedulable,
			&item.Priority, &item.Concurrency, &item.RateMultiplier,
			&rateLimitResetAt, &overloadUntil, &tempUnschedulableAt,
			&lastUsedAt, &errMsg, &tempReason,
		); err != nil {
			_ = accRows.Close()
			return nil, fmt.Errorf("scan account: %w", err)
		}
		if rateLimitResetAt.Valid {
			t := rateLimitResetAt.Time
			item.RateLimitResetAt = &t
		}
		if overloadUntil.Valid {
			t := overloadUntil.Time
			item.OverloadUntil = &t
		}
		if tempUnschedulableAt.Valid {
			t := tempUnschedulableAt.Time
			item.TempUnschedulableAt = &t
		}
		if lastUsedAt.Valid {
			t := lastUsedAt.Time
			item.LastUsedAt = &t
		}
		if usage, ok := accountUsageMap[item.ID]; ok {
			item.Requests = usage.requests
			item.FailedRequests = usage.failed
			if usage.requests > 0 {
				item.SuccessRate = math.Round((float64(usage.requests-usage.failed)/float64(usage.requests))*1000) / 10
			}
			item.Tokens = usage.tokens
			item.Images = usage.images
			item.ActualCost = usage.actualCost
			item.AccountCost = usage.accountCost
			item.GrossProfit = usage.actualCost - usage.accountCost
			item.GrossMarginPct = computeGrossMarginPct(usage.actualCost, usage.accountCost)
		}
		if lat, ok := accountLatency[item.ID]; ok {
			item.AvgDurationMs = math.Round(lat.avgDurationMs)
			item.AvgFirstTokenMs = math.Round(lat.avgFirstTokenMs)
			item.P95FirstTokenMs = math.Round(lat.p95FirstTokenMs)
		}
		item.HealthStatus, item.HealthReason = classifyAccountHealth(
			now, item.Status, item.Schedulable, item.Requests,
			item.RateLimitResetAt, item.OverloadUntil, item.TempUnschedulableAt,
			errMsg, tempReason,
		)
		item.GroupNames = accountGroups[item.ID]
		if item.GroupNames == nil {
			item.GroupNames = []string{}
		}
		item.TopModels = accountModels[item.ID]
		if item.TopModels == nil {
			item.TopModels = []usagestats.TrafficTopModel{}
		}
		item.TopUsers = []usagestats.TrafficAccountTopUser{}
		item.BoundUsers = []usagestats.TrafficAccountBoundUser{}
		item.ConcentrationAlert = "ok"

		resp.Summary.TotalAccounts++
		if item.Requests > 0 {
			resp.Summary.ActiveAccounts++
		}
		switch item.HealthStatus {
		case "healthy":
			resp.Summary.HealthyAccounts++
		case "idle":
			resp.Summary.IdleAccounts++
		default:
			resp.Summary.WarningAccounts++
		}

		cp := item
		accountByID[item.ID] = &cp
	}
	_ = accRows.Close()

	// 7. Load 7-day rolling spend per user for balance runway calculation.
	user7dSpend := make(map[int64]float64)
	sevenDaysAgo := now.AddDate(0, 0, -7).UTC()
	runwayRows, err := r.sql.QueryContext(ctx, `
		SELECT user_id, COALESCE(SUM(actual_cost), 0)
		FROM usage_logs
		WHERE created_at >= $1
		GROUP BY user_id
	`, sevenDaysAgo)
	if err != nil {
		return nil, fmt.Errorf("query 7d user spend: %w", err)
	}
	for runwayRows.Next() {
		var uid int64
		var spend float64
		if err := runwayRows.Scan(&uid, &spend); err != nil {
			_ = runwayRows.Close()
			return nil, fmt.Errorf("scan 7d user spend: %w", err)
		}
		user7dSpend[uid] = spend
	}
	_ = runwayRows.Close()

	// 8. Load user API keys (with bound group names).
	userKeys := make(map[int64][]usagestats.TrafficUserAPIKeyBrief)
	keyRows, err := r.sql.QueryContext(ctx, `
		SELECT ak.id, ak.user_id, ak.name, ak.group_id, COALESCE(g.name, ''), ak.status
		FROM api_keys ak
		LEFT JOIN groups g ON g.id = ak.group_id
		WHERE ak.deleted_at IS NULL
		ORDER BY ak.id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query api keys: %w", err)
	}
	for keyRows.Next() {
		var uid int64
		var kb usagestats.TrafficUserAPIKeyBrief
		var gid sql.NullInt64
		if err := keyRows.Scan(&kb.ID, &uid, &kb.Name, &gid, &kb.GroupName, &kb.Status); err != nil {
			_ = keyRows.Close()
			return nil, fmt.Errorf("scan api key: %w", err)
		}
		if gid.Valid {
			v := gid.Int64
			kb.GroupID = &v
		}
		userKeys[uid] = append(userKeys[uid], kb)
	}
	_ = keyRows.Close()

	// 9. Load users & build user ledger.
	userConds := []string{"u.deleted_at IS NULL"}
	var userArgs []any
	if filter.UserID > 0 {
		userConds = append(userConds, fmt.Sprintf("u.id = $%d", len(userArgs)+1))
		userArgs = append(userArgs, filter.UserID)
	}
	userQuery := fmt.Sprintf(`
		SELECT
			u.id, COALESCE(u.username, ''), u.email, u.status,
			u.balance, u.frozen_balance, u.total_recharged, u.concurrency, u.last_active_at
		FROM users u
		WHERE %s
		ORDER BY u.id ASC
	`, strings.Join(userConds, " AND "))

	userByID := make(map[int64]*usagestats.TrafficUserLedger)
	uRows, err := r.sql.QueryContext(ctx, userQuery, userArgs...)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	for uRows.Next() {
		var u usagestats.TrafficUserLedger
		var lastActive sql.NullTime
		if err := uRows.Scan(
			&u.ID, &u.Username, &u.Email, &u.Status,
			&u.Balance, &u.FrozenBalance, &u.TotalRecharged, &u.Concurrency, &lastActive,
		); err != nil {
			_ = uRows.Close()
			return nil, fmt.Errorf("scan user: %w", err)
		}
		if lastActive.Valid {
			t := lastActive.Time
			u.LastActiveAt = &t
		}
		if usage, ok := userUsageMap[u.ID]; ok {
			u.Requests = usage.requests
			u.FailedRequests = usage.failed
			u.Tokens = usage.tokens
			u.Images = usage.images
			u.ActualCost = usage.actualCost
			u.AccountCost = usage.accountCost
			u.GrossProfit = usage.actualCost - usage.accountCost
			u.GrossMarginPct = computeGrossMarginPct(usage.actualCost, usage.accountCost)
		}
		u.DailyAvgCost7d = math.Round((user7dSpend[u.ID]/7.0)*10000) / 10000
		u.EstimatedDaysLeft, u.BalanceAlert = computeBalanceRunway(u.Balance, u.DailyAvgCost7d)
		u.APIKeys = userKeys[u.ID]
		if u.APIKeys == nil {
			u.APIKeys = []usagestats.TrafficUserAPIKeyBrief{}
		}
		u.TopModels = userModels[u.ID]
		if u.TopModels == nil {
			u.TopModels = []usagestats.TrafficTopModel{}
		}
		u.TopAccounts = []usagestats.TrafficUserTopAccount{}
		u.PinnedAccounts = []usagestats.TrafficUserPinnedAccount{}
		u.StabilityStatus = "stable"

		resp.Summary.TotalUsers++
		if u.Requests > 0 {
			resp.Summary.ActiveUsers++
		}
		if u.BalanceAlert == "critical" || (u.BalanceAlert == "warning" && u.DailyAvgCost7d > 0) {
			resp.Summary.LowBalanceUsers++
		}

		cp := u
		userByID[u.ID] = &cp
	}
	_ = uRows.Close()

	// 10. Populate cross-relations: account.TopUsers & user.TopAccounts from 3-hop paths.
	type pairKey struct{ a, b int64 }
	accUserAgg := make(map[pairKey]*struct {
		requests   int64
		actualCost float64
	})
	for _, p := range allPaths {
		k := pairKey{a: p.accountID, b: p.userID}
		if v, ok := accUserAgg[k]; ok {
			v.requests += p.requests
			v.actualCost += p.actualCost
		} else {
			accUserAgg[k] = &struct {
				requests   int64
				actualCost float64
			}{requests: p.requests, actualCost: p.actualCost}
		}
	}
	for k, v := range accUserAgg {
		if acc, ok := accountByID[k.a]; ok {
			u := userByID[k.b]
			uname, uemail := fmt.Sprintf("#%d", k.b), ""
			if u != nil {
				uname, uemail = u.Username, u.Email
			}
			share := 0.0
			if acc.ActualCost > 0 {
				share = math.Round((v.actualCost/acc.ActualCost)*1000) / 10
			} else if acc.Requests > 0 {
				share = math.Round((float64(v.requests)/float64(acc.Requests))*1000) / 10
			}
			acc.TopUsers = append(acc.TopUsers, usagestats.TrafficAccountTopUser{
				UserID: k.b, Username: uname, Email: uemail,
				Requests: v.requests, ActualCost: v.actualCost, SharePct: share,
			})
		}
		if u, ok := userByID[k.b]; ok {
			acc := accountByID[k.a]
			aname, aplat := fmt.Sprintf("Account #%d", k.a), ""
			if acc != nil {
				aname, aplat = acc.Name, acc.Platform
			}
			share := 0.0
			if u.ActualCost > 0 {
				share = math.Round((v.actualCost/u.ActualCost)*1000) / 10
			} else if u.Requests > 0 {
				share = math.Round((float64(v.requests)/float64(u.Requests))*1000) / 10
			}
			u.TopAccounts = append(u.TopAccounts, usagestats.TrafficUserTopAccount{
				AccountID: k.a, AccountName: aname, Platform: aplat,
				Requests: v.requests, ActualCost: v.actualCost, SharePct: share,
			})
		}
	}

	// Attach durable user->account affinity bindings to account & user ledgers.
	for _, row := range affinityRows {
		gName := groupMap[row.groupID].Name
		if gName == "" {
			gName = fmt.Sprintf("Group #%d", row.groupID)
		}
		if acc, ok := accountByID[row.accountID]; ok {
			u := userByID[row.userID]
			uname, uemail := fmt.Sprintf("#%d", row.userID), ""
			if u != nil {
				uname, uemail = u.Username, u.Email
			}
			acc.BoundUsers = append(acc.BoundUsers, usagestats.TrafficAccountBoundUser{
				UserID: row.userID, GroupID: row.groupID, GroupName: gName,
				Username: uname, Email: uemail, AssignedBy: row.assignedBy,
			})
			acc.BoundUserCount = len(acc.BoundUsers)
		}
		if u, ok := userByID[row.userID]; ok {
			acc := accountByID[row.accountID]
			aname := fmt.Sprintf("Account #%d", row.accountID)
			if acc != nil {
				aname = acc.Name
			}
			u.PinnedAccounts = append(u.PinnedAccounts, usagestats.TrafficUserPinnedAccount{
				GroupID: row.groupID, GroupName: gName,
				AccountID: row.accountID, AccountName: aname, AssignedBy: row.assignedBy,
			})
		}
	}

	// Track per-account unique active users and per-group traffic share.
	accPrimaryGroupShare := make(map[int64]float64)
	accGroupTotals := make(map[int64]float64)
	for _, p := range allPaths {
		if gu := groupUsageMap[p.groupID]; gu != nil && gu.actualCost > 0 {
			accGroupTotals[p.accountID] += p.actualCost
			share := (p.actualCost / gu.actualCost) * 100
			if share > accPrimaryGroupShare[p.accountID] {
				accPrimaryGroupShare[p.accountID] = share
			}
		}
	}

	for _, acc := range accountByID {
		acc.UniqueUsers = len(acc.TopUsers)
		acc.GroupSharePct = math.Round(accPrimaryGroupShare[acc.ID]*10) / 10
		if acc.Requests > 0 && ((acc.GroupSharePct >= 65 && resp.Summary.ActiveAccounts > 1) || acc.UniqueUsers >= 8) {
			acc.ConcentrationAlert = "high"
			resp.Summary.ConcentratedAccounts++
		}
		sort.Slice(acc.TopUsers, func(i, j int) bool {
			if acc.TopUsers[i].ActualCost != acc.TopUsers[j].ActualCost {
				return acc.TopUsers[i].ActualCost > acc.TopUsers[j].ActualCost
			}
			return acc.TopUsers[i].Requests > acc.TopUsers[j].Requests
		})
		if len(acc.TopUsers) > 5 {
			acc.TopUsers = acc.TopUsers[:5]
		}
		resp.Accounts = append(resp.Accounts, *acc)
	}
	sort.Slice(resp.Accounts, func(i, j int) bool {
		if resp.Accounts[i].ActualCost != resp.Accounts[j].ActualCost {
			return resp.Accounts[i].ActualCost > resp.Accounts[j].ActualCost
		}
		if resp.Accounts[i].Requests != resp.Accounts[j].Requests {
			return resp.Accounts[i].Requests > resp.Accounts[j].Requests
		}
		return resp.Accounts[i].Priority < resp.Accounts[j].Priority
	})

	for _, u := range userByID {
		sort.Slice(u.TopAccounts, func(i, j int) bool {
			if u.TopAccounts[i].ActualCost != u.TopAccounts[j].ActualCost {
				return u.TopAccounts[i].ActualCost > u.TopAccounts[j].ActualCost
			}
			return u.TopAccounts[i].Requests > u.TopAccounts[j].Requests
		})
		u.DistinctAccounts = len(u.TopAccounts)
		if len(u.TopAccounts) > 0 {
			u.PrimaryAccountSharePct = u.TopAccounts[0].SharePct
		}
		switch {
		case u.DistinctAccounts >= 3 && u.PrimaryAccountSharePct < 65:
			u.StabilityStatus = "scattered"
			resp.Summary.DriftingUsers++
		case u.DistinctAccounts >= 2 && u.PrimaryAccountSharePct < 80:
			u.StabilityStatus = "drifting"
			resp.Summary.DriftingUsers++
		default:
			u.StabilityStatus = "stable"
		}
		if len(u.TopAccounts) > 5 {
			u.TopAccounts = u.TopAccounts[:5]
		}
		// Keep active users or users with recent 7d activity or low balance alerts in the ledger.
		if u.Requests > 0 || u.DailyAvgCost7d > 0 || len(u.PinnedAccounts) > 0 || filter.UserID > 0 {
			resp.Users = append(resp.Users, *u)
		}
	}
	sort.Slice(resp.Users, func(i, j int) bool {
		if resp.Users[i].ActualCost != resp.Users[j].ActualCost {
			return resp.Users[i].ActualCost > resp.Users[j].ActualCost
		}
		return resp.Users[i].Requests > resp.Users[j].Requests
	})

	// 11. Build full AllPaths (for paginated breakdown table) + Top-N Sankey with "其他" tail buckets.
	sortedAllPaths := make([]usagestats.TrafficThreeHopPath, 0, len(allPaths))
	for _, p := range allPaths {
		sortedAllPaths = append(sortedAllPaths, usagestats.TrafficThreeHopPath{
			UserID: p.userID, GroupID: p.groupID, AccountID: p.accountID,
			Requests: p.requests, Tokens: p.tokens,
			ActualCost: p.actualCost, AccountCost: p.accountCost,
		})
	}
	sort.Slice(sortedAllPaths, func(i, j int) bool {
		if sortedAllPaths[i].ActualCost != sortedAllPaths[j].ActualCost {
			return sortedAllPaths[i].ActualCost > sortedAllPaths[j].ActualCost
		}
		return sortedAllPaths[i].Requests > sortedAllPaths[j].Requests
	})
	if len(sortedAllPaths) > 200 {
		resp.Flow.AllPaths = sortedAllPaths[:200]
	} else {
		resp.Flow.AllPaths = sortedAllPaths
	}

	selectedUsers := make(map[int64]bool)
	var otherUsersNode usagestats.TrafficFlowUserNode
	for _, u := range resp.Users {
		if u.Requests == 0 {
			continue
		}
		if len(resp.Flow.Users) < filter.TopUsers {
			selectedUsers[u.ID] = true
			resp.Flow.Users = append(resp.Flow.Users, usagestats.TrafficFlowUserNode{
				ID: u.ID, Username: u.Username, Email: u.Email,
				Requests: u.Requests, Tokens: u.Tokens,
				ActualCost: u.ActualCost, AccountCost: u.AccountCost,
			})
		} else {
			resp.Flow.OtherUsersCount++
			otherUsersNode.Requests += u.Requests
			otherUsersNode.Tokens += u.Tokens
			otherUsersNode.ActualCost += u.ActualCost
			otherUsersNode.AccountCost += u.AccountCost
		}
	}
	if resp.Flow.OtherUsersCount > 0 {
		otherUsersNode.ID = trafficOtherNodeID
		otherUsersNode.Username = fmt.Sprintf("其他 (%d 位用户)", resp.Flow.OtherUsersCount)
		otherUsersNode.IsOther = true
		resp.Flow.Users = append(resp.Flow.Users, otherUsersNode)
	}

	selectedAccounts := make(map[int64]bool)
	var otherAccountsNode usagestats.TrafficFlowAccountNode
	for _, acc := range resp.Accounts {
		if acc.Requests == 0 {
			continue
		}
		if len(resp.Flow.Accounts) < filter.TopAccounts {
			selectedAccounts[acc.ID] = true
			resp.Flow.Accounts = append(resp.Flow.Accounts, usagestats.TrafficFlowAccountNode{
				ID: acc.ID, Name: acc.Name, Platform: acc.Platform, Type: acc.Type,
				Status: acc.Status, HealthStatus: acc.HealthStatus,
				Requests: acc.Requests, Tokens: acc.Tokens,
				ActualCost: acc.ActualCost, AccountCost: acc.AccountCost,
			})
		} else {
			resp.Flow.OtherAccountsCount++
			otherAccountsNode.Requests += acc.Requests
			otherAccountsNode.Tokens += acc.Tokens
			otherAccountsNode.ActualCost += acc.ActualCost
			otherAccountsNode.AccountCost += acc.AccountCost
		}
	}
	if resp.Flow.OtherAccountsCount > 0 {
		otherAccountsNode.ID = trafficOtherNodeID
		otherAccountsNode.Name = fmt.Sprintf("其他 (%d 个账号)", resp.Flow.OtherAccountsCount)
		otherAccountsNode.HealthStatus = "healthy"
		otherAccountsNode.IsOther = true
		resp.Flow.Accounts = append(resp.Flow.Accounts, otherAccountsNode)
	}

	type tripleKey struct{ u, g, a int64 }
	bucketedPaths := make(map[tripleKey]*usagestats.TrafficThreeHopPath)
	ugMap := make(map[pairKey]*usagestats.TrafficUserGroupLink)
	gaMap := make(map[pairKey]*usagestats.TrafficGroupAccountLink)
	usedGroups := make(map[int64]bool)
	for _, p := range allPaths {
		mappedU := p.userID
		if !selectedUsers[mappedU] {
			if resp.Flow.OtherUsersCount == 0 {
				continue
			}
			mappedU = trafficOtherNodeID
		}
		mappedA := p.accountID
		if !selectedAccounts[mappedA] {
			if resp.Flow.OtherAccountsCount == 0 {
				continue
			}
			mappedA = trafficOtherNodeID
		}
		usedGroups[p.groupID] = true

		tk := tripleKey{u: mappedU, g: p.groupID, a: mappedA}
		if bp, ok := bucketedPaths[tk]; ok {
			bp.Requests += p.requests
			bp.Tokens += p.tokens
			bp.ActualCost += p.actualCost
			bp.AccountCost += p.accountCost
		} else {
			bucketedPaths[tk] = &usagestats.TrafficThreeHopPath{
				UserID: mappedU, GroupID: p.groupID, AccountID: mappedA,
				Requests: p.requests, Tokens: p.tokens,
				ActualCost: p.actualCost, AccountCost: p.accountCost,
			}
		}

		ugk := pairKey{a: mappedU, b: p.groupID}
		if l, ok := ugMap[ugk]; ok {
			l.Requests += p.requests
			l.Tokens += p.tokens
			l.ActualCost += p.actualCost
			l.AccountCost += p.accountCost
		} else {
			ugMap[ugk] = &usagestats.TrafficUserGroupLink{
				UserID: mappedU, GroupID: p.groupID,
				Requests: p.requests, Tokens: p.tokens,
				ActualCost: p.actualCost, AccountCost: p.accountCost,
			}
		}
		gak := pairKey{a: p.groupID, b: mappedA}
		if l, ok := gaMap[gak]; ok {
			l.Requests += p.requests
			l.Tokens += p.tokens
			l.ActualCost += p.actualCost
			l.AccountCost += p.accountCost
		} else {
			gaMap[gak] = &usagestats.TrafficGroupAccountLink{
				GroupID: p.groupID, AccountID: mappedA,
				Requests: p.requests, Tokens: p.tokens,
				ActualCost: p.actualCost, AccountCost: p.accountCost,
			}
		}
	}
	for _, bp := range bucketedPaths {
		resp.Flow.Paths = append(resp.Flow.Paths, *bp)
	}
	for gid := range usedGroups {
		gopt := groupMap[gid]
		gname := gopt.Name
		if gid == 0 || gname == "" {
			gname = "未分组"
		}
		gu := groupUsageMap[gid]
		node := usagestats.TrafficFlowGroupNode{
			ID: gid, Name: gname, Platform: gopt.Platform, RateMultiplier: gopt.RateMultiplier,
		}
		if gu != nil {
			node.Requests = gu.requests
			node.Tokens = gu.tokens
			node.ActualCost = gu.actualCost
			node.AccountCost = gu.accountCost
		}
		resp.Flow.Groups = append(resp.Flow.Groups, node)
	}
	sort.Slice(resp.Flow.Groups, func(i, j int) bool {
		if resp.Flow.Groups[i].ActualCost != resp.Flow.Groups[j].ActualCost {
			return resp.Flow.Groups[i].ActualCost > resp.Flow.Groups[j].ActualCost
		}
		return resp.Flow.Groups[i].Requests > resp.Flow.Groups[j].Requests
	})
	for _, l := range ugMap {
		resp.Flow.UserGroupLinks = append(resp.Flow.UserGroupLinks, *l)
	}
	for _, l := range gaMap {
		resp.Flow.GroupAccountLinks = append(resp.Flow.GroupAccountLinks, *l)
	}

	// 12. Generate prioritized actionable alerts.
	for _, acc := range resp.Accounts {
		switch acc.HealthStatus {
		case "error":
			resp.Alerts = append(resp.Alerts, usagestats.TrafficOverviewAlert{
				Severity: "critical", Kind: "account_error", EntityType: "account",
				EntityID: acc.ID, EntityName: acc.Name, Message: acc.HealthReason,
			})
		case "overloaded":
			resp.Alerts = append(resp.Alerts, usagestats.TrafficOverviewAlert{
				Severity: "warning", Kind: "account_overloaded", EntityType: "account",
				EntityID: acc.ID, EntityName: acc.Name, Message: acc.HealthReason,
			})
		case "rate_limited":
			resp.Alerts = append(resp.Alerts, usagestats.TrafficOverviewAlert{
				Severity: "warning", Kind: "account_rate_limited", EntityType: "account",
				EntityID: acc.ID, EntityName: acc.Name, Message: acc.HealthReason,
			})
		}
		if acc.ConcentrationAlert == "high" {
			resp.Alerts = append(resp.Alerts, usagestats.TrafficOverviewAlert{
				Severity: "warning", Kind: "user_concentration", EntityType: "account",
				EntityID: acc.ID, EntityName: acc.Name,
				Message: fmt.Sprintf("负载偏集中：承载 %d 位用户，占所在分组 %.1f%% 流量", acc.UniqueUsers, acc.GroupSharePct),
			})
		}
		if acc.Requests > 0 && acc.GrossProfit < -0.01 {
			resp.Alerts = append(resp.Alerts, usagestats.TrafficOverviewAlert{
				Severity: "warning", Kind: "negative_margin", EntityType: "account",
				EntityID: acc.ID, EntityName: acc.Name,
				Message: fmt.Sprintf("毛利倒挂 $%.2f（实收 $%.2f / 上游成本 $%.2f）", acc.GrossProfit, acc.ActualCost, acc.AccountCost),
			})
		}
	}
	for _, u := range resp.Users {
		name := u.Username
		if name == "" {
			name = u.Email
		}
		if u.StabilityStatus == "scattered" {
			resp.Alerts = append(resp.Alerts, usagestats.TrafficOverviewAlert{
				Severity: "warning", Kind: "user_drifting", EntityType: "user",
				EntityID: u.ID, EntityName: name,
				Message: fmt.Sprintf("频繁跳号：命中 %d 个账号，主号仅占 %.1f%%", u.DistinctAccounts, u.PrimaryAccountSharePct),
			})
		}
		if u.BalanceAlert == "critical" && u.DailyAvgCost7d > 0 {
			days := 0.0
			if u.EstimatedDaysLeft != nil {
				days = *u.EstimatedDaysLeft
			}
			resp.Alerts = append(resp.Alerts, usagestats.TrafficOverviewAlert{
				Severity: "critical", Kind: "low_balance", EntityType: "user",
				EntityID: u.ID, EntityName: name,
				Message: fmt.Sprintf("余额 $%.2f，按近7天日均 $%.2f 预计仅剩 %.1f 天", u.Balance, u.DailyAvgCost7d, days),
			})
		}
	}

	return resp, nil
}

// DiagnoseRoute simulates candidate account selection and compares against recent 24h actual hits.
func (r *usageLogRepository) DiagnoseRoute(ctx context.Context, filter usagestats.RouteDiagnoseFilter) (*usagestats.RouteDiagnoseResponse, error) {
	now := time.Now()
	resp := &usagestats.RouteDiagnoseResponse{
		Model:         strings.TrimSpace(filter.Model),
		AvailableKeys: []usagestats.TrafficUserAPIKeyBrief{},
		Candidates:    []usagestats.RouteDiagnoseCandidate{},
		RecentHits:    []usagestats.RouteDiagnoseActualHit{},
	}

	resolvedGroupID := filter.GroupID
	resolvedUserID := filter.UserID

	if filter.APIKeyID > 0 {
		var kb usagestats.RouteDiagnoseAPIKey
		var uid int64
		var gid sql.NullInt64
		err := scanSingleRow(ctx, r.sql, `
			SELECT ak.id, ak.user_id, ak.name, ak.group_id, COALESCE(g.name, ''), ak.status
			FROM api_keys ak
			LEFT JOIN groups g ON g.id = ak.group_id
			WHERE ak.id = $1 AND ak.deleted_at IS NULL
		`, []any{filter.APIKeyID}, &kb.ID, &uid, &kb.Name, &gid, &kb.GroupName, &kb.Status)
		if err != nil && err != sql.ErrNoRows {
			return nil, fmt.Errorf("query api key: %w", err)
		}
		if err == nil {
			if gid.Valid {
				v := gid.Int64
				kb.GroupID = &v
				if resolvedGroupID == 0 {
					resolvedGroupID = v
				}
			}
			resp.APIKey = &kb
			if resolvedUserID == 0 {
				resolvedUserID = uid
			}
		}
	}

	if resolvedUserID > 0 {
		var u usagestats.RouteDiagnoseUser
		err := scanSingleRow(ctx, r.sql, `
			SELECT id, COALESCE(username, ''), email, balance, status
			FROM users
			WHERE id = $1 AND deleted_at IS NULL
		`, []any{resolvedUserID}, &u.ID, &u.Username, &u.Email, &u.Balance, &u.Status)
		if err != nil && err != sql.ErrNoRows {
			return nil, fmt.Errorf("query user: %w", err)
		}
		if err == nil {
			resp.User = &u
		}

		keyRows, err := r.sql.QueryContext(ctx, `
			SELECT ak.id, ak.name, ak.group_id, COALESCE(g.name, ''), ak.status
			FROM api_keys ak
			LEFT JOIN groups g ON g.id = ak.group_id
			WHERE ak.user_id = $1 AND ak.deleted_at IS NULL
			ORDER BY ak.id ASC
		`, resolvedUserID)
		if err != nil {
			return nil, fmt.Errorf("query user api keys: %w", err)
		}
		for keyRows.Next() {
			var kb usagestats.TrafficUserAPIKeyBrief
			var gid sql.NullInt64
			if err := keyRows.Scan(&kb.ID, &kb.Name, &gid, &kb.GroupName, &kb.Status); err != nil {
				_ = keyRows.Close()
				return nil, fmt.Errorf("scan user api key: %w", err)
			}
			if gid.Valid {
				v := gid.Int64
				kb.GroupID = &v
				if resolvedGroupID == 0 && kb.Status == "active" {
					resolvedGroupID = v
				}
			}
			resp.AvailableKeys = append(resp.AvailableKeys, kb)
		}
		_ = keyRows.Close()
	}

	if resolvedGroupID > 0 {
		var g usagestats.RouteDiagnoseGroup
		err := scanSingleRow(ctx, r.sql, `
			SELECT id, name, platform, rate_multiplier, is_exclusive, status
			FROM groups
			WHERE id = $1 AND deleted_at IS NULL
		`, []any{resolvedGroupID}, &g.ID, &g.Name, &g.Platform, &g.RateMultiplier, &g.IsExclusive, &g.Status)
		if err != nil && err != sql.ErrNoRows {
			return nil, fmt.Errorf("query group: %w", err)
		}
		if err == nil {
			resp.Group = &g
		}
	}

	since24h := now.Add(-24 * time.Hour).UTC()

	// Load candidate accounts for the resolved group (or all active accounts if no group chosen).
	candQuery := `
		SELECT
			a.id, a.name, a.platform, a.type,
			a.priority, COALESCE(ag.priority, a.priority) AS group_priority,
			a.concurrency, a.rate_multiplier, a.status, a.schedulable,
			a.rate_limit_reset_at, a.overload_until, a.temp_unschedulable_until,
			COALESCE(a.error_message, ''), COALESCE(a.temp_unschedulable_reason, ''),
			COALESCE(s.req_24h, 0), COALESCE(s.err_24h, 0), COALESCE(s.avg_ttft_ms, 0)
		FROM accounts a
		LEFT JOIN account_groups ag ON ag.account_id = a.id AND ag.group_id = $1
		LEFT JOIN (
			SELECT
				account_id,
				COUNT(*) AS req_24h,
				COUNT(*) FILTER (WHERE actual_cost <= 0) AS err_24h,
				COALESCE(AVG(first_token_ms) FILTER (WHERE first_token_ms IS NOT NULL AND first_token_ms > 0), 0) AS avg_ttft_ms
			FROM usage_logs
			WHERE created_at >= $2
			GROUP BY account_id
		) s ON s.account_id = a.id
		WHERE a.deleted_at IS NULL
			AND ($1 = 0 OR ag.group_id IS NOT NULL)
		ORDER BY COALESCE(ag.priority, a.priority) ASC, a.priority ASC, a.id ASC
	`
	cRows, err := r.sql.QueryContext(ctx, candQuery, resolvedGroupID, since24h)
	if err != nil {
		return nil, fmt.Errorf("query route candidates: %w", err)
	}
	for cRows.Next() {
		var cand usagestats.RouteDiagnoseCandidate
		var rateReset, overloadUntil, tempUntil sql.NullTime
		var errMsg, tempReason string
		if err := cRows.Scan(
			&cand.AccountID, &cand.Name, &cand.Platform, &cand.Type,
			&cand.AccountPriority, &cand.GroupPriority,
			&cand.Concurrency, &cand.RateMultiplier, &cand.Status, &cand.Schedulable,
			&rateReset, &overloadUntil, &tempUntil,
			&errMsg, &tempReason,
			&cand.Recent24hRequests, &cand.Recent24hErrors, &cand.Recent24hAvgTTFTMs,
		); err != nil {
			_ = cRows.Close()
			return nil, fmt.Errorf("scan route candidate: %w", err)
		}
		cand.EffectivePriority = cand.GroupPriority
		cand.Recent24hAvgTTFTMs = math.Round(cand.Recent24hAvgTTFTMs)
		if rateReset.Valid {
			t := rateReset.Time
			cand.RateLimitResetAt = &t
		}
		if overloadUntil.Valid {
			t := overloadUntil.Time
			cand.OverloadUntil = &t
		}
		var tempPtr *time.Time
		if tempUntil.Valid {
			t := tempUntil.Time
			tempPtr = &t
		}
		cand.HealthStatus, _ = classifyAccountHealth(
			now, cand.Status, cand.Schedulable, cand.Recent24hRequests,
			cand.RateLimitResetAt, cand.OverloadUntil, tempPtr,
			errMsg, tempReason,
		)
		cand.Eligible, cand.SkipReasons = evaluateCandidateEligibility(
			now, cand.Status, cand.Schedulable,
			cand.RateLimitResetAt, cand.OverloadUntil, tempPtr,
			errMsg, tempReason,
		)
		if cand.Eligible {
			resp.EligibleCount++
		} else {
			resp.SkippedCount++
		}
		resp.Candidates = append(resp.Candidates, cand)
	}
	_ = cRows.Close()

	// Query last 24h actual hits for comparison.
	hitConds := []string{"ul.created_at >= $1"}
	hitArgs := []any{since24h}
	if resolvedUserID > 0 {
		hitConds = append(hitConds, fmt.Sprintf("ul.user_id = $%d", len(hitArgs)+1))
		hitArgs = append(hitArgs, resolvedUserID)
	}
	if resolvedGroupID > 0 {
		hitConds = append(hitConds, fmt.Sprintf("ul.group_id = $%d", len(hitArgs)+1))
		hitArgs = append(hitArgs, resolvedGroupID)
	}
	if resp.Model != "" {
		hitConds = append(hitConds, fmt.Sprintf("COALESCE(NULLIF(ul.requested_model, ''), ul.model) = $%d", len(hitArgs)+1))
		hitArgs = append(hitArgs, resp.Model)
	}
	hitQuery := fmt.Sprintf(`
		SELECT
			ul.account_id,
			COALESCE(a.name, CONCAT('Account #', ul.account_id::text)) AS account_name,
			COUNT(*) AS requests,
			COALESCE(SUM(ul.actual_cost), 0) AS actual_cost,
			COALESCE(AVG(ul.first_token_ms) FILTER (WHERE ul.first_token_ms IS NOT NULL AND ul.first_token_ms > 0), 0) AS avg_ttft_ms
		FROM usage_logs ul
		LEFT JOIN accounts a ON a.id = ul.account_id
		WHERE %s
		GROUP BY ul.account_id, a.name
		ORDER BY requests DESC
		LIMIT 20
	`, strings.Join(hitConds, " AND "))

	var totalHits int64
	hRows, err := r.sql.QueryContext(ctx, hitQuery, hitArgs...)
	if err != nil {
		return nil, fmt.Errorf("query recent hits: %w", err)
	}
	for hRows.Next() {
		var hit usagestats.RouteDiagnoseActualHit
		if err := hRows.Scan(&hit.AccountID, &hit.AccountName, &hit.Requests, &hit.ActualCost, &hit.AvgTTFTMs); err != nil {
			_ = hRows.Close()
			return nil, fmt.Errorf("scan recent hit: %w", err)
		}
		hit.AvgTTFTMs = math.Round(hit.AvgTTFTMs)
		totalHits += hit.Requests
		resp.RecentHits = append(resp.RecentHits, hit)
	}
	_ = hRows.Close()
	if totalHits > 0 {
		for i := range resp.RecentHits {
			resp.RecentHits[i].SharePct = math.Round((float64(resp.RecentHits[i].Requests)/float64(totalHits))*1000) / 10
		}
	}

	if resp.Group != nil {
		resp.SummaryMessage = fmt.Sprintf(
			"分组「%s」共有 %d 个候选账号：%d 个当前可调度，%d 个被跳过",
			resp.Group.Name, len(resp.Candidates), resp.EligibleCount, resp.SkippedCount,
		)
	} else {
		resp.SummaryMessage = fmt.Sprintf(
			"未指定分组，共检视 %d 个账号：%d 个可调度，%d 个被跳过",
			len(resp.Candidates), resp.EligibleCount, resp.SkippedCount,
		)
	}

	return resp, nil
}
