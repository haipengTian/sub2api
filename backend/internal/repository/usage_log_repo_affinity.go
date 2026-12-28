package repository

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

const affinityCacheTTL = 10 * time.Second

type affinityPolicyCacheEntry struct {
	enabled            bool
	maxUsersPerAccount int
	expiresAt          time.Time
}

type affinityBindingCacheEntry struct {
	accountID int64
	expiresAt time.Time
}

var (
	affinityCacheMu      sync.RWMutex
	affinityPolicyCache  = make(map[int64]affinityPolicyCacheEntry)
	affinityBindingCache = make(map[string]affinityBindingCacheEntry)
)

func affinityBindingKey(userID, groupID int64) string {
	return fmt.Sprintf("%d:%d", userID, groupID)
}

func invalidateAffinityPolicyCache(groupID int64) {
	affinityCacheMu.Lock()
	delete(affinityPolicyCache, groupID)
	affinityCacheMu.Unlock()
}

func invalidateAffinityBindingCache(userID, groupID int64) {
	affinityCacheMu.Lock()
	delete(affinityBindingCache, affinityBindingKey(userID, groupID))
	affinityCacheMu.Unlock()
}

func invalidateAllGroupAffinityBindingCache(groupID int64) {
	suffix := fmt.Sprintf(":%d", groupID)
	affinityCacheMu.Lock()
	for k := range affinityBindingCache {
		if strings.HasSuffix(k, suffix) {
			delete(affinityBindingCache, k)
		}
	}
	affinityCacheMu.Unlock()
}

// isMissingRelationErr gracefully ignores "relation does not exist" before migration 253 runs.
func isMissingRelationErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "does not exist") || strings.Contains(msg, "42p01")
}

func (r *usageLogRepository) getGroupAffinityPolicyCached(ctx context.Context, groupID int64) (bool, int, error) {
	now := time.Now()
	affinityCacheMu.RLock()
	if entry, ok := affinityPolicyCache[groupID]; ok && now.Before(entry.expiresAt) {
		affinityCacheMu.RUnlock()
		return entry.enabled, entry.maxUsersPerAccount, nil
	}
	affinityCacheMu.RUnlock()

	var enabled bool
	var maxUsers int
	err := scanSingleRow(ctx, r.sql, `
		SELECT enabled, max_users_per_account
		FROM group_affinity_policies
		WHERE group_id = $1
	`, []any{groupID}, &enabled, &maxUsers)
	if err != nil {
		if err == sql.ErrNoRows || isMissingRelationErr(err) {
			affinityCacheMu.Lock()
			affinityPolicyCache[groupID] = affinityPolicyCacheEntry{enabled: false, maxUsersPerAccount: 0, expiresAt: now.Add(affinityCacheTTL)}
			affinityCacheMu.Unlock()
			return false, 0, nil
		}
		return false, 0, err
	}
	affinityCacheMu.Lock()
	affinityPolicyCache[groupID] = affinityPolicyCacheEntry{enabled: enabled, maxUsersPerAccount: maxUsers, expiresAt: now.Add(affinityCacheTTL)}
	affinityCacheMu.Unlock()
	return enabled, maxUsers, nil
}

type affinityCandidateLoad struct {
	accountID  int64
	boundUsers int
	priority   int
}

// pickLeastLoadedAffinityAccount chooses the eligible account with the fewest bound users
// (breaking ties by group/account priority, then account ID for determinism).
func pickLeastLoadedAffinityAccount(candidates []affinityCandidateLoad, excludedIDs map[int64]struct{}) int64 {
	var best *affinityCandidateLoad
	for i := range candidates {
		c := &candidates[i]
		if excludedIDs != nil {
			if _, excluded := excludedIDs[c.accountID]; excluded {
				continue
			}
		}
		if best == nil ||
			c.boundUsers < best.boundUsers ||
			(c.boundUsers == best.boundUsers && c.priority < best.priority) ||
			(c.boundUsers == best.boundUsers && c.priority == best.priority && c.accountID < best.accountID) {
			best = c
		}
	}
	if best == nil {
		return 0
	}
	return best.accountID
}

// ResolveOrAssignUserGroupAccount returns the user's pinned primary account in groupID when
// affinity is enabled. Unassigned users are automatically bound to the eligible account with
// the fewest currently bound users (Least-Users load balancing).
func (r *usageLogRepository) ResolveOrAssignUserGroupAccount(
	ctx context.Context,
	userID, groupID int64,
	excludedIDs map[int64]struct{},
) (int64, bool, error) {
	if userID <= 0 || groupID <= 0 {
		return 0, false, nil
	}
	enabled, _, err := r.getGroupAffinityPolicyCached(ctx, groupID)
	if err != nil || !enabled {
		return 0, false, err
	}

	now := time.Now()
	bKey := affinityBindingKey(userID, groupID)
	affinityCacheMu.RLock()
	if entry, ok := affinityBindingCache[bKey]; ok && now.Before(entry.expiresAt) && entry.accountID > 0 {
		affinityCacheMu.RUnlock()
		return entry.accountID, true, nil
	}
	affinityCacheMu.RUnlock()

	// Check existing durable binding (making sure the account is still in this group & not deleted).
	var existingAccountID int64
	err = scanSingleRow(ctx, r.sql, `
		SELECT uga.account_id
		FROM user_group_account_affinities uga
		JOIN accounts a ON a.id = uga.account_id AND a.deleted_at IS NULL
		JOIN account_groups ag ON ag.account_id = uga.account_id AND ag.group_id = uga.group_id
		WHERE uga.user_id = $1 AND uga.group_id = $2
	`, []any{userID, groupID}, &existingAccountID)
	if err == nil && existingAccountID > 0 {
		affinityCacheMu.Lock()
		affinityBindingCache[bKey] = affinityBindingCacheEntry{accountID: existingAccountID, expiresAt: now.Add(affinityCacheTTL)}
		affinityCacheMu.Unlock()
		return existingAccountID, true, nil
	}
	if err != nil && err != sql.ErrNoRows {
		if isMissingRelationErr(err) {
			return 0, false, nil
		}
		return 0, true, err
	}

	// Auto-assign by Least-Users among active, schedulable accounts in this group.
	rows, err := r.sql.QueryContext(ctx, `
		SELECT
			a.id,
			COALESCE(ag.priority, a.priority) AS eff_priority,
			COUNT(uga.user_id) AS bound_users
		FROM account_groups ag
		JOIN accounts a ON a.id = ag.account_id
		LEFT JOIN user_group_account_affinities uga
			ON uga.group_id = ag.group_id AND uga.account_id = ag.account_id
		WHERE ag.group_id = $1
			AND a.deleted_at IS NULL
			AND a.status = 'active'
			AND a.schedulable = TRUE
		GROUP BY a.id, COALESCE(ag.priority, a.priority)
		ORDER BY bound_users ASC, eff_priority ASC, a.id ASC
	`, groupID)
	if err != nil {
		return 0, true, err
	}
	var candidates []affinityCandidateLoad
	for rows.Next() {
		var c affinityCandidateLoad
		if scanErr := rows.Scan(&c.accountID, &c.priority, &c.boundUsers); scanErr != nil {
			_ = rows.Close()
			return 0, true, scanErr
		}
		candidates = append(candidates, c)
	}
	_ = rows.Close()

	chosen := pickLeastLoadedAffinityAccount(candidates, excludedIDs)
	if chosen <= 0 {
		return 0, true, nil
	}

	// Race-safe insert; if a concurrent request inserted first, keep the winning row.
	_, _ = r.sql.ExecContext(ctx, `
		INSERT INTO user_group_account_affinities (user_id, group_id, account_id, assigned_by, created_at, updated_at)
		VALUES ($1, $2, $3, 'auto', NOW(), NOW())
		ON CONFLICT (user_id, group_id) DO NOTHING
	`, userID, groupID, chosen)

	var finalAccountID int64
	if err := scanSingleRow(ctx, r.sql, `
		SELECT account_id FROM user_group_account_affinities WHERE user_id = $1 AND group_id = $2
	`, []any{userID, groupID}, &finalAccountID); err == nil && finalAccountID > 0 {
		chosen = finalAccountID
	}

	affinityCacheMu.Lock()
	affinityBindingCache[bKey] = affinityBindingCacheEntry{accountID: chosen, expiresAt: now.Add(affinityCacheTTL)}
	affinityCacheMu.Unlock()
	return chosen, true, nil
}

// SetGroupAffinityPolicy enables/disables user->account affinity for a group.
func (r *usageLogRepository) SetGroupAffinityPolicy(ctx context.Context, groupID int64, enabled bool, maxUsersPerAccount int) (*usagestats.GroupAffinityPolicy, error) {
	if groupID <= 0 {
		return nil, fmt.Errorf("invalid group_id")
	}
	if maxUsersPerAccount < 0 {
		maxUsersPerAccount = 0
	}
	_, err := r.sql.ExecContext(ctx, `
		INSERT INTO group_affinity_policies (group_id, enabled, max_users_per_account, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (group_id) DO UPDATE
		SET enabled = EXCLUDED.enabled,
			max_users_per_account = EXCLUDED.max_users_per_account,
			updated_at = NOW()
	`, groupID, enabled, maxUsersPerAccount)
	if err != nil {
		return nil, fmt.Errorf("upsert group affinity policy: %w", err)
	}
	invalidateAffinityPolicyCache(groupID)
	return &usagestats.GroupAffinityPolicy{
		GroupID:            groupID,
		Enabled:            enabled,
		MaxUsersPerAccount: maxUsersPerAccount,
	}, nil
}

// SetUserGroupAccountAffinity manually binds/migrates a user in a group to a specific account.
func (r *usageLogRepository) SetUserGroupAccountAffinity(ctx context.Context, userID, groupID, accountID int64) (*usagestats.UserGroupAffinityBinding, error) {
	if userID <= 0 || groupID <= 0 || accountID <= 0 {
		return nil, fmt.Errorf("user_id, group_id and account_id are required")
	}
	// Verify account belongs to the group and is active/not deleted.
	var exists int
	if err := scanSingleRow(ctx, r.sql, `
		SELECT 1
		FROM account_groups ag
		JOIN accounts a ON a.id = ag.account_id AND a.deleted_at IS NULL
		WHERE ag.group_id = $1 AND ag.account_id = $2
	`, []any{groupID, accountID}, &exists); err != nil {
		return nil, fmt.Errorf("target account does not belong to group %d", groupID)
	}

	_, err := r.sql.ExecContext(ctx, `
		INSERT INTO user_group_account_affinities (user_id, group_id, account_id, assigned_by, created_at, updated_at)
		VALUES ($1, $2, $3, 'manual', NOW(), NOW())
		ON CONFLICT (user_id, group_id) DO UPDATE
		SET account_id = EXCLUDED.account_id,
			assigned_by = 'manual',
			updated_at = NOW()
	`, userID, groupID, accountID)
	if err != nil {
		return nil, fmt.Errorf("upsert user group account affinity: %w", err)
	}
	invalidateAffinityBindingCache(userID, groupID)
	return &usagestats.UserGroupAffinityBinding{
		UserID:     userID,
		GroupID:    groupID,
		AccountID:  accountID,
		AssignedBy: "manual",
	}, nil
}

// DeleteUserGroupAccountAffinity removes a user's binding in a group so the next request auto-balances.
func (r *usageLogRepository) DeleteUserGroupAccountAffinity(ctx context.Context, userID, groupID int64) error {
	if userID <= 0 || groupID <= 0 {
		return fmt.Errorf("user_id and group_id are required")
	}
	_, err := r.sql.ExecContext(ctx, `
		DELETE FROM user_group_account_affinities
		WHERE user_id = $1 AND group_id = $2
	`, userID, groupID)
	if err != nil {
		return fmt.Errorf("delete user group account affinity: %w", err)
	}
	invalidateAffinityBindingCache(userID, groupID)
	return nil
}

// planBalancedAssignments computes a minimal-churn even distribution of userIDs across accountIDs
// respecting fixed (manual) counts already pinned on each account.
func planBalancedAssignments(userIDs []int64, accountIDs []int64, fixedCounts map[int64]int) map[int64]int64 {
	result := make(map[int64]int64, len(userIDs))
	if len(userIDs) == 0 || len(accountIDs) == 0 {
		return result
	}
	counts := make(map[int64]int, len(accountIDs))
	for _, aid := range accountIDs {
		counts[aid] = fixedCounts[aid]
	}
	sortedUsers := append([]int64(nil), userIDs...)
	sort.Slice(sortedUsers, func(i, j int) bool { return sortedUsers[i] < sortedUsers[j] })
	sortedAccounts := append([]int64(nil), accountIDs...)
	sort.Slice(sortedAccounts, func(i, j int) bool { return sortedAccounts[i] < sortedAccounts[j] })

	for _, uid := range sortedUsers {
		bestAcc := sortedAccounts[0]
		bestCount := counts[bestAcc]
		for _, aid := range sortedAccounts[1:] {
			if counts[aid] < bestCount {
				bestAcc = aid
				bestCount = counts[aid]
			}
		}
		result[uid] = bestAcc
		counts[bestAcc]++
	}
	return result
}

// RebalanceGroupAffinities evenly redistributes active users in a group across healthy accounts.
// By default preserves 'manual' bindings; pass includeManual=true to rebalance all users.
func (r *usageLogRepository) RebalanceGroupAffinities(ctx context.Context, groupID int64, includeManual bool) (*usagestats.GroupAffinityRebalanceResult, error) {
	if groupID <= 0 {
		return nil, fmt.Errorf("invalid group_id")
	}

	// 1. Collect healthy schedulable accounts in the group.
	accRows, err := r.sql.QueryContext(ctx, `
		SELECT a.id
		FROM account_groups ag
		JOIN accounts a ON a.id = ag.account_id
		WHERE ag.group_id = $1
			AND a.deleted_at IS NULL
			AND a.status = 'active'
			AND a.schedulable = TRUE
		ORDER BY COALESCE(ag.priority, a.priority) ASC, a.id ASC
	`, groupID)
	if err != nil {
		return nil, fmt.Errorf("query group healthy accounts: %w", err)
	}
	var healthyAccounts []int64
	healthySet := make(map[int64]bool)
	for accRows.Next() {
		var aid int64
		if err := accRows.Scan(&aid); err != nil {
			_ = accRows.Close()
			return nil, err
		}
		healthyAccounts = append(healthyAccounts, aid)
		healthySet[aid] = true
	}
	_ = accRows.Close()
	if len(healthyAccounts) == 0 {
		return nil, fmt.Errorf("分组内没有健康可调度的账号")
	}

	// 2. Collect users to balance: existing bindings in group + users who have active API keys or recent 30d usage in this group.
	fixedCounts := make(map[int64]int)
	fixedUsers := make(map[int64]bool)
	existingMap := make(map[int64]int64)

	bindRows, err := r.sql.QueryContext(ctx, `
		SELECT user_id, account_id, assigned_by
		FROM user_group_account_affinities
		WHERE group_id = $1
	`, groupID)
	if err != nil {
		return nil, fmt.Errorf("query existing group affinities: %w", err)
	}
	userSet := make(map[int64]bool)
	for bindRows.Next() {
		var uid, aid int64
		var assignedBy string
		if err := bindRows.Scan(&uid, &aid, &assignedBy); err != nil {
			_ = bindRows.Close()
			return nil, err
		}
		existingMap[uid] = aid
		if assignedBy == "manual" && !includeManual && healthySet[aid] {
			fixedUsers[uid] = true
			fixedCounts[aid]++
		} else {
			userSet[uid] = true
		}
	}
	_ = bindRows.Close()

	extraUserRows, err := r.sql.QueryContext(ctx, `
		SELECT DISTINCT ak.user_id
		FROM api_keys ak
		JOIN users u ON u.id = ak.user_id AND u.deleted_at IS NULL AND u.status = 'active'
		WHERE ak.group_id = $1 AND ak.deleted_at IS NULL AND ak.status = 'active'
	`, groupID)
	if err == nil {
		for extraUserRows.Next() {
			var uid int64
			if scanErr := extraUserRows.Scan(&uid); scanErr == nil && !fixedUsers[uid] {
				userSet[uid] = true
			}
		}
		_ = extraUserRows.Close()
	}

	var toAssign []int64
	for uid := range userSet {
		toAssign = append(toAssign, uid)
	}

	plan := planBalancedAssignments(toAssign, healthyAccounts, fixedCounts)
	reassigned := 0
	for uid, targetAcc := range plan {
		if prev, ok := existingMap[uid]; !ok || prev != targetAcc {
			reassigned++
		}
		_, err := r.sql.ExecContext(ctx, `
			INSERT INTO user_group_account_affinities (user_id, group_id, account_id, assigned_by, created_at, updated_at)
			VALUES ($1, $2, $3, 'auto', NOW(), NOW())
			ON CONFLICT (user_id, group_id) DO UPDATE
			SET account_id = EXCLUDED.account_id,
				assigned_by = 'auto',
				updated_at = NOW()
		`, uid, groupID, targetAcc)
		if err != nil {
			return nil, fmt.Errorf("save rebalanced affinity: %w", err)
		}
	}

	invalidateAllGroupAffinityBindingCache(groupID)
	return &usagestats.GroupAffinityRebalanceResult{
		GroupID:            groupID,
		HealthyAccounts:    len(healthyAccounts),
		TotalUsersBalanced: len(plan),
		ReassignedCount:    reassigned,
		PreservedManual:    len(fixedUsers),
	}, nil
}
