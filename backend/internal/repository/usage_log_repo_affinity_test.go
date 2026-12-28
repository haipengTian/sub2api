package repository

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPickLeastLoadedAffinityAccount(t *testing.T) {
	candidates := []affinityCandidateLoad{
		{accountID: 10, boundUsers: 5, priority: 10},
		{accountID: 20, boundUsers: 2, priority: 20},
		{accountID: 30, boundUsers: 2, priority: 10},
	}

	// Picks fewest bound users; breaks ties by priority asc (account 30 over 20).
	require.Equal(t, int64(30), pickLeastLoadedAffinityAccount(candidates, nil))

	// Respects exclusions (e.g. failed attempt failover).
	require.Equal(t, int64(20), pickLeastLoadedAffinityAccount(candidates, map[int64]struct{}{30: {}}))
	require.Equal(t, int64(10), pickLeastLoadedAffinityAccount(candidates, map[int64]struct{}{20: {}, 30: {}}))
	require.Equal(t, int64(0), pickLeastLoadedAffinityAccount(candidates, map[int64]struct{}{10: {}, 20: {}, 30: {}}))
}

func TestPlanBalancedAssignments(t *testing.T) {
	users := []int64{1, 2, 3, 4, 5, 6}
	accounts := []int64{101, 102, 103}
	// Account 101 already has 2 manual users pinned.
	fixed := map[int64]int{101: 2}

	plan := planBalancedAssignments(users, accounts, fixed)
	require.Len(t, plan, 6)

	totals := map[int64]int{101: 2, 102: 0, 103: 0}
	for _, aid := range plan {
		totals[aid]++
	}
	// Final distribution across 8 total users (2 fixed + 6 auto) over 3 accounts must be 3/3/2 (max diff <= 1).
	require.Equal(t, 3, totals[101])
	require.Equal(t, 3, totals[102])
	require.Equal(t, 2, totals[103])
}
