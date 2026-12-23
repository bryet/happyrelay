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

// HandleChangeUsername 修改当前会话对应的面板用户名。
func HandleChangeUsername(c *gin.Context) {
	var req struct {
		NewUsername     string `json:"new_username" binding:"required"`
		CurrentPassword string `json:"current_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.CurrentPassword) > 1024 {
		Fail(c, "请输入新用户名和当前密码")
		return
	}
	user := c.MustGet(middleware.ContextUserKey).(*model.User)
	name, err := service.DefaultUserService.ChangeUsername(c.Request.Context(), user, req.NewUsername, req.CurrentPassword)
	if err != nil {
		failAuth(c, err)
		return
	}
	SuccessMsg(c, "用户名已修改，请使用新用户名和原密码重新登录。", gin.H{"username": name})
}

// HandleResetPassword 修改当前账号密码。
func HandleResetPassword(c *gin.Context) {
	currentUser, ok := RequireUser(c)
	if !ok {
		return
	}

	var req struct {
		OldPassword     string `json:"old_password"`
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, "密码格式无效")
		return
	}
	if req.OldPassword == "" {
		req.OldPassword = req.CurrentPassword
	}

	newPwd, err := service.DefaultUserService.ChangePassword(c.Request.Context(), currentUser, req.OldPassword, req.NewPassword)
	if err != nil {
		failAuth(c, err)
		return
	}

	const message = "密码已修改，请使用新密码重新登录。"
	if req.NewPassword == "" {
		c.Header("Cache-Control", "no-store")
		SuccessMsg(c, message, gin.H{"password": newPwd})
		return
	}
	SuccessMsg(c, message)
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
