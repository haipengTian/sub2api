package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClassifyAccountHealth(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	future := now.Add(10 * time.Minute)
	past := now.Add(-10 * time.Minute)

	status, reason := classifyAccountHealth(now, "error", true, 5, nil, nil, nil, "401 unauthorized", "")
	require.Equal(t, "error", status)
	require.Equal(t, "401 unauthorized", reason)

	status, _ = classifyAccountHealth(now, "active", true, 5, nil, &future, nil, "", "")
	require.Equal(t, "overloaded", status)

	status, _ = classifyAccountHealth(now, "active", true, 5, &future, nil, nil, "", "")
	require.Equal(t, "rate_limited", status)

	status, reason = classifyAccountHealth(now, "active", true, 5, &past, nil, &future, "", "upstream 502 spike")
	require.Equal(t, "temp_unschedulable", status)
	require.Equal(t, "upstream 502 spike", reason)

	status, _ = classifyAccountHealth(now, "active", false, 5, nil, nil, nil, "", "")
	require.Equal(t, "disabled", status)

	status, _ = classifyAccountHealth(now, "active", true, 0, nil, nil, nil, "", "")
	require.Equal(t, "idle", status)

	status, _ = classifyAccountHealth(now, "active", true, 42, nil, nil, nil, "", "")
	require.Equal(t, "healthy", status)
}

func TestComputeGrossMarginPct(t *testing.T) {
	require.Equal(t, 0.0, computeGrossMarginPct(0, 0))
	require.Equal(t, -100.0, computeGrossMarginPct(0, 12.5))
	require.Equal(t, 40.0, computeGrossMarginPct(100, 60))
	require.Equal(t, -25.0, computeGrossMarginPct(80, 100))
}

func TestComputeBalanceRunway(t *testing.T) {
	days, alert := computeBalanceRunway(10, 5)
	require.NotNil(t, days)
	require.Equal(t, 2.0, *days)
	require.Equal(t, "critical", alert)

	days, alert = computeBalanceRunway(25, 5)
	require.NotNil(t, days)
	require.Equal(t, 5.0, *days)
	require.Equal(t, "warning", alert)

	days, alert = computeBalanceRunway(100, 5)
	require.NotNil(t, days)
	require.Equal(t, 20.0, *days)
	require.Equal(t, "ok", alert)

	days, alert = computeBalanceRunway(0, 2)
	require.NotNil(t, days)
	require.Equal(t, 0.0, *days)
	require.Equal(t, "critical", alert)

	days, alert = computeBalanceRunway(50, 0)
	require.Nil(t, days)
	require.Equal(t, "ok", alert)
}

func TestEvaluateCandidateEligibility(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	future := now.Add(5 * time.Minute)

	ok, reasons := evaluateCandidateEligibility(now, "active", true, nil, nil, nil, "", "")
	require.True(t, ok)
	require.Empty(t, reasons)

	ok, reasons = evaluateCandidateEligibility(now, "active", false, &future, nil, nil, "", "")
	require.False(t, ok)
	require.Len(t, reasons, 2)
}
