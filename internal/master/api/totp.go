package api

import (
	"happyrelay/internal/master/service"

	"github.com/gin-gonic/gin"
)

// HandleTOTPSetup 生成两步验证密钥与 otpauth URI
func HandleTOTPSetup(c *gin.Context) {
	user, ok := RequireUser(c)
	if !ok {
		return
	}
	data, err := service.SetupTOTP(c.Request.Context(), user.ID)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	c.Header("Cache-Control", "no-store")
	Success(c, data)
}

// HandleTOTPEnable 校验 6 位验证码并开启两步验证
func HandleTOTPEnable(c *gin.Context) {
	user, ok := RequireUser(c)
	if !ok {
		return
	}
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, "请输入 6 位动态验证码")
		return
	}
	codes, err := service.EnableTOTP(c.Request.Context(), user.ID, req.Code)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	c.Header("Cache-Control", "no-store")
	SuccessMsg(c, "两步验证已开启，请妥善保存备用恢复码", gin.H{"recovery_codes": codes})
}

// HandleTOTPDisable 校验当前密码与动态口令/恢复码后关闭两步验证
func HandleTOTPDisable(c *gin.Context) {
	user, ok := RequireUser(c)
	if !ok {
		return
	}
	var req struct {
		Password string `json:"password" binding:"required"`
		Code     string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, "请输入当前密码与验证码")
		return
	}
	if err := service.DisableTOTP(c.Request.Context(), user.ID, req.Password, req.Code); err != nil {
		Fail(c, err.Error())
		return
	}
	SuccessMsg(c, "两步验证已关闭")
}
