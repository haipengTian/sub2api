package service

import (
	"context"
	"fmt"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

// userGroupAffinityResolver is optionally implemented by UsageLogRepository to resolve
// or auto-assign a durable primary account per (user_id, group_id) when group affinity is enabled.
type userGroupAffinityResolver interface {
	ResolveOrAssignUserGroupAccount(ctx context.Context, userID, groupID int64, excludedIDs map[int64]struct{}) (int64, bool, error)
}

type userGroupAffinityManager interface {
	SetGroupAffinityPolicy(ctx context.Context, groupID int64, enabled bool, maxUsersPerAccount int) (*usagestats.GroupAffinityPolicy, error)
	SetUserGroupAccountAffinity(ctx context.Context, userID, groupID, accountID int64) (*usagestats.UserGroupAffinityBinding, error)
	DeleteUserGroupAccountAffinity(ctx context.Context, userID, groupID int64) error
	RebalanceGroupAffinities(ctx context.Context, groupID int64, includeManual bool) (*usagestats.GroupAffinityRebalanceResult, error)
}

func contextUserID(ctx context.Context) int64 {
	if ctx == nil {
		return 0
	}
	if v, ok := ctx.Value(ctxkey.UserID).(int64); ok && v > 0 {
		return v
	}
	return 0
}

// resolveUserGroupAffinitySticky resolves the pinned primary account for (userID, groupID)
// when user-account affinity is enabled on that group. Returns (accountID, sessionHash, hit).
// When the pinned account is excluded or unavailable, callers gracefully fall through to Layer 2 failover.
func resolveUserGroupAffinitySticky(
	ctx context.Context,
	usageRepo UsageLogRepository,
	userID int64,
	groupID *int64,
	sessionHash string,
	excludedIDs map[int64]struct{},
) (int64, string, bool) {
	if usageRepo == nil || groupID == nil || *groupID <= 0 {
		return 0, sessionHash, false
	}
	if userID <= 0 {
		userID = contextUserID(ctx)
	}
	if userID <= 0 {
		return 0, sessionHash, false
	}
	resolver, ok := usageRepo.(userGroupAffinityResolver)
	if !ok {
		return 0, sessionHash, false
	}
	accountID, enabled, err := resolver.ResolveOrAssignUserGroupAccount(ctx, userID, *groupID, excludedIDs)
	if err != nil || !enabled || accountID <= 0 {
		return 0, sessionHash, false
	}
	if excludedIDs != nil {
		if _, excluded := excludedIDs[accountID]; excluded {
			return 0, sessionHash, false
		}
	}
	if sessionHash == "" {
		sessionHash = fmt.Sprintf("user-affinity:%d:%d", userID, *groupID)
	}
	return accountID, sessionHash, true
}
