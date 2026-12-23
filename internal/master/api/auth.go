package api

import (
	"errors"
	"net/http"
	"strings"

	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/model"
	"happyrelay/internal/master/service"

	"github.com/gin-gonic/gin"
)

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	TOTPCode string `json:"totp_code"`
}

// HandleLogin 登录
func HandleLogin(accountLimit *middleware.AuthRateLimit) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginReq
		if err := c.ShouldBindJSON(&req); err != nil || len(req.Username) > 255 || len(req.Password) > 1024 {
			Fail(c, "用户名或密码格式无效")
			return
		}
		if !accountLimit.Allow(c, strings.ToLower(strings.TrimSpace(req.Username))) {
			return
		}

		_, token, err := service.DefaultUserService.LoginWithTOTP(c.Request.Context(), req.Username, req.Password, req.TOTPCode)
		if err != nil {
			if errors.Is(err, service.ErrTOTPRequired) {
				c.Header("Cache-Control", "no-store")
				c.JSON(http.StatusOK, gin.H{
					"code": 4020,
					"msg":  err.Error(),
					"data": gin.H{"totp_required": true},
				})
				return
			}
			failAuth(c, err)
			return
		}
		c.Header("Cache-Control", "no-store")
		SuccessMsg(c, "登录成功", token)
	}
}

func failAuth(c *gin.Context, err error) {
	if errors.Is(err, service.ErrAuthUnavailable) {
		FailStatus(c, http.StatusServiceUnavailable, 503, err.Error())
		return
	}
	Fail(c, err.Error())
}

// HandleLogout 登出
func HandleLogout(c *gin.Context) {
	if err := service.DefaultUserService.Logout(c.Request.Context(), middleware.RequestSessionToken(c)); err != nil {
		failAuth(c, service.ErrAuthUnavailable)
		return
	}
	SuccessMsg(c, "已成功登出")
}

// HandleGetUserInfo 获取当前登录用户信息
func HandleGetUserInfo(c *gin.Context) {
	uVal, exists := c.Get(middleware.ContextUserKey)
	if !exists {
		Unauthorized(c)
		return
	}
	authUser := uVal.(*model.User)

	user, err := service.DefaultUserService.GetUserInfo(c.Request.Context(), authUser.ID)
	if err != nil {
		Fail(c, err.Error())
		return
	}

	Success(c, user)
}

// HandleResetPassword 重置密码 (支持普通用户自改密码与管理员为指定用户重置密码)
func HandleResetPassword(c *gin.Context) {
	uVal, exists := c.Get(middleware.ContextUserKey)
	if !exists {
		Unauthorized(c)
		return
	}
	currentUser := uVal.(*model.User)

	var req struct {
		OldPassword     string `json:"old_password"`
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	_ = c.ShouldBindJSON(&req)

	// 2. 普通用户自行修改密码: POST /api/v1/user/reset_password
	if req.OldPassword == "" && req.CurrentPassword != "" {
		req.OldPassword = req.CurrentPassword
	}

	token := c.GetHeader("Authorization")
	if scheme, value, found := strings.Cut(token, " "); found && strings.EqualFold(scheme, "Bearer") {
		token = value
	}
	if token == "" {
		token = c.GetHeader("Token")
	}
	if token == "" {
		token = c.Query("token")
	}

	newPwd, err := service.DefaultUserService.ChangePassword(c.Request.Context(), currentUser.ID, req.OldPassword, req.NewPassword, token)
	if err != nil {
		Fail(c, err.Error())
		return
	}

	if req.NewPassword == "" {
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "密码修改成功",
			"data": gin.H{"password": newPwd},
		})
		return
	}
	SuccessMsg(c, "密码修改成功")
}

// HandleSystemInfo 系统基础信息与脱机企业永久商业授权模拟
func HandleSystemInfo(c *gin.Context) {
	info := service.DefaultTelemetryService.GetSystemInfo(c.Request.Context())
	Success(c, info)
}

// HandleQueueInfo 系统分布式队列状态信息
func HandleQueueInfo(c *gin.Context) {
	info, err := service.DefaultTelemetryService.GetQueueInfo(c.Request.Context())
	if err != nil {
		Fail(c, err.Error())
		return
	}
	Success(c, info)
}

// HandleUserStatistic 用户流量统计总览 (Station 17 / Dashboard)
func HandleUserStatistic(c *gin.Context) {
	uVal, _ := c.Get(middleware.ContextUserKey)
	authUser := uVal.(*model.User)

	stats, err := service.DefaultUserService.GetUserStatistic(c.Request.Context(), authUser.ID)
	if err != nil {
		Fail(c, err.Error())
		return
	}

	Success(c, stats)
}
