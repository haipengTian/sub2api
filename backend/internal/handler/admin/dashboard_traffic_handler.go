package admin

import (
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/gin-gonic/gin"
)

// GetTrafficOverview returns aggregated account health, user spend/runway, and user->group->account routing.
// GET /api/v1/admin/dashboard/traffic-overview
func (h *DashboardHandler) GetTrafficOverview(c *gin.Context) {
	startTime, endTime := parseTimeRange(c)

	parseOptionalInt64 := func(name string) int64 {
		raw := strings.TrimSpace(c.Query(name))
		if raw == "" {
			return 0
		}
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			return 0
		}
		return v
	}
	parseOptionalInt := func(name string) int {
		raw := strings.TrimSpace(c.Query(name))
		if raw == "" {
			return 0
		}
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			return 0
		}
		return v
	}

	filter := usagestats.TrafficOverviewFilter{
		StartTime:   startTime,
		EndTime:     endTime,
		Platform:    strings.TrimSpace(c.Query("platform")),
		Model:       strings.TrimSpace(c.Query("model")),
		GroupID:     parseOptionalInt64("group_id"),
		UserID:      parseOptionalInt64("user_id"),
		AccountID:   parseOptionalInt64("account_id"),
		TopUsers:    parseOptionalInt("top_users"),
		TopAccounts: parseOptionalInt("top_accounts"),
	}

	result, err := h.dashboardService.GetTrafficOverview(c.Request.Context(), filter)
	if err != nil {
		response.Error(c, 500, "Failed to load traffic overview")
		return
	}
	response.Success(c, result)
}

// DiagnoseRoute simulates candidate account routing for a user/api_key/group + model and compares with 24h actual hits.
// GET /api/v1/admin/dashboard/route-diagnose
func (h *DashboardHandler) DiagnoseRoute(c *gin.Context) {
	parseOptionalInt64 := func(name string) int64 {
		raw := strings.TrimSpace(c.Query(name))
		if raw == "" {
			return 0
		}
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			return 0
		}
		return v
	}

	filter := usagestats.RouteDiagnoseFilter{
		UserID:   parseOptionalInt64("user_id"),
		APIKeyID: parseOptionalInt64("api_key_id"),
		GroupID:  parseOptionalInt64("group_id"),
		Model:    strings.TrimSpace(c.Query("model")),
	}

	result, err := h.dashboardService.DiagnoseRoute(c.Request.Context(), filter)
	if err != nil {
		response.Error(c, 500, "Failed to diagnose route")
		return
	}
	response.Success(c, result)
}

// SetGroupAffinityPolicy toggles user-to-account affinity for a group.
// PUT /api/v1/admin/dashboard/affinity/policy
func (h *DashboardHandler) SetGroupAffinityPolicy(c *gin.Context) {
	var req struct {
		GroupID            int64 `json:"group_id" binding:"required"`
		Enabled            bool  `json:"enabled"`
		MaxUsersPerAccount int   `json:"max_users_per_account"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid affinity policy payload")
		return
	}
	res, err := h.dashboardService.SetGroupAffinityPolicy(c.Request.Context(), req.GroupID, req.Enabled, req.MaxUsersPerAccount)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

// SetUserGroupAccountAffinity pins or migrates a user to a target account in a group.
// PUT /api/v1/admin/dashboard/affinity/binding
func (h *DashboardHandler) SetUserGroupAccountAffinity(c *gin.Context) {
	var req struct {
		UserID    int64 `json:"user_id" binding:"required"`
		GroupID   int64 `json:"group_id" binding:"required"`
		AccountID int64 `json:"account_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid affinity binding payload")
		return
	}
	res, err := h.dashboardService.SetUserGroupAccountAffinity(c.Request.Context(), req.UserID, req.GroupID, req.AccountID)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, res)
}

// DeleteUserGroupAccountAffinity removes a user's binding in a group so the next request auto-balances.
// DELETE /api/v1/admin/dashboard/affinity/binding?user_id=...&group_id=...
func (h *DashboardHandler) DeleteUserGroupAccountAffinity(c *gin.Context) {
	userID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("user_id")), 10, 64)
	groupID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("group_id")), 10, 64)
	if userID <= 0 || groupID <= 0 {
		response.BadRequest(c, "user_id and group_id are required")
		return
	}
	if err := h.dashboardService.DeleteUserGroupAccountAffinity(c.Request.Context(), userID, groupID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// RebalanceGroupAffinities evenly redistributes users across healthy accounts in a group.
// POST /api/v1/admin/dashboard/affinity/rebalance
func (h *DashboardHandler) RebalanceGroupAffinities(c *gin.Context) {
	var req struct {
		GroupID        int64 `json:"group_id" binding:"required"`
		IncludeManual  bool  `json:"include_manual"`
		PreserveManual *bool `json:"preserve_manual"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid rebalance payload")
		return
	}
	includeManual := req.IncludeManual
	if req.PreserveManual != nil {
		includeManual = !*req.PreserveManual
	}
	res, err := h.dashboardService.RebalanceGroupAffinities(c.Request.Context(), req.GroupID, includeManual)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, res)
}
