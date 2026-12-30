package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GetDailyCheckinStatus GET /api/v1/user/checkin
func (h *UserHandler) GetDailyCheckinStatus(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	status, err := h.userService.GetDailyCheckinStatus(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

// ClaimDailyCheckin POST /api/v1/user/checkin
func (h *UserHandler) ClaimDailyCheckin(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	res, err := h.userService.ClaimDailyCheckin(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// GetBalanceWebhookConfig GET /api/v1/user/balance-webhook
func (h *UserHandler) GetBalanceWebhookConfig(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	cfg, err := h.userService.GetUserBalanceWebhookConfig(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// SaveBalanceWebhookConfig PUT /api/v1/user/balance-webhook
func (h *UserHandler) SaveBalanceWebhookConfig(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req service.UserBalanceWebhookConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid webhook payload")
		return
	}
	cfg, err := h.userService.SaveUserBalanceWebhookConfig(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// TestBalanceWebhook POST /api/v1/user/balance-webhook/test
func (h *UserHandler) TestBalanceWebhook(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req service.UserBalanceWebhookConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid webhook test payload")
		return
	}
	if err := h.userService.TestUserBalanceWebhook(c.Request.Context(), subject.UserID, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"sent": true})
}

// AdminGetDailyCheckinPolicy GET /api/v1/admin/checkin-policy
func (h *UserHandler) AdminGetDailyCheckinPolicy(c *gin.Context) {
	policy := h.userService.GetDailyCheckinPolicy(c.Request.Context())
	response.Success(c, policy)
}

// AdminUpdateDailyCheckinPolicy PUT /api/v1/admin/checkin-policy
func (h *UserHandler) AdminUpdateDailyCheckinPolicy(c *gin.Context) {
	var req service.DailyCheckinPolicy
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid check-in policy payload")
		return
	}
	policy, err := h.userService.UpdateDailyCheckinPolicy(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, policy)
}
