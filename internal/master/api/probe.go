package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"happyrelay/internal/master/config"
	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/model"
	"happyrelay/internal/master/service"

	"github.com/gin-gonic/gin"
)

// HandleNodeRuleStatus 查询指定节点转发规则下发与健康遥测状态 (Station 15, Station 18)
func HandleNodeRuleStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		FailStatus(c, http.StatusBadRequest, 400, "无效设备组")
		return
	}

	user := c.MustGet(middleware.ContextUserKey).(*model.User)
	status, err := service.DefaultTelemetryService.GetNodeRuleStatus(c.Request.Context(), user.ID, uint(id))
	if err != nil {
		FailStatus(c, http.StatusNotFound, 404, err.Error())
		return
	}

	Success(c, status)
}

// HandleNodeTerminalSession 针对指定节点分配终端会话
// HandleNodeTerminalSession 针对指定节点分配终端会话。
func HandleNodeTerminalSession(c *gin.Context) {
	handle := c.Param("handle")
	if handle == "" {
		var body struct{ Handle string }
		if c.ShouldBindJSON(&body) != nil {
			Fail(c, "请选择一个节点")
			return
		}
		handle = body.Handle
	}
	user := c.MustGet(middleware.ContextUserKey).(*model.User)
	session := c.MustGet(middleware.ContextSessionKey).(model.UserSession)
	id, err := service.GlobalNodeManager.CreateTerminal(c.Request.Context(), handle, user.ID, session.ID)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	c.Header("Cache-Control", "no-store")
	Success(c, id)
}

func HandleNodeTerminalWS(c *gin.Context) {
	user := c.MustGet(middleware.ContextUserKey).(*model.User)
	session := c.MustGet(middleware.ContextSessionKey).(model.UserSession)
	service.GlobalNodeManager.ServeTerminal(c.Writer, c.Request, c.Param("sessionId"), user.ID, session)
}

// HandleSetNodeWeight 调整节点权重
// HandleSetNodeWeight 调整节点权重。
func HandleSetNodeWeight(c *gin.Context) {
	user := c.MustGet(middleware.ContextUserKey).(*model.User)
	handle := c.Param("handle")

	var req struct {
		Value interface{} `json:"value"`
	}
	_ = c.ShouldBindJSON(&req)

	weight := 1
	if req.Value != nil {
		switch v := req.Value.(type) {
		case float64:
			weight = int(v)
		case int:
			weight = v
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				weight = n
			}
		}
	}

	if err := service.DefaultTelemetryService.SetNodeWeight(c.Request.Context(), user.ID, handle, weight); err != nil {
		FailStatus(c, http.StatusNotFound, 404, err.Error())
		return
	}

	SuccessMsg(c, "设置权重成功。")
}

// HandleKickNode 只断开在线实例，不删除节点或探针记录。
func HandleKickNode(c *gin.Context) {
	user := c.MustGet(middleware.ContextUserKey).(*model.User)
	if err := service.DefaultTelemetryService.KickNode(c.Request.Context(), user, c.Param("handle")); err != nil {
		failProbeAction(c, err)
		return
	}
	SuccessMsg(c, "已断开节点连接")
}

// HandleKickOfflineNodes 在提交时重新判断单个或全部实例是否离线。
func HandleKickOfflineNodes(c *gin.Context) {
	user := c.MustGet(middleware.ContextUserKey).(*model.User)
	count, err := service.DefaultTelemetryService.ClearOfflineProbes(c.Request.Context(), user, c.Param("handle"))
	if err != nil {
		failProbeAction(c, err)
		return
	}
	SuccessMsg(c, fmt.Sprintf("已清理 %d 条离线探针记录", count), gin.H{"count": count})
}

func failProbeAction(c *gin.Context, err error) {
	if errors.Is(err, service.ErrProbeChanged) {
		FailStatus(c, http.StatusConflict, 409, err.Error())
		return
	}
	FailStatus(c, http.StatusServiceUnavailable, 503, err.Error())
}

// HandleUpdateNodeClient 下发节点端更新指令
// HandleUpdateNodeClient 下发节点端更新指令。
func HandleUpdateNodeClient(c *gin.Context) {
	var req struct {
		Target []string `json:"target"`
	}
	if c.ShouldBindJSON(&req) != nil {
		Fail(c, "请选择要更新的节点")
		return
	}
	user := c.MustGet(middleware.ContextUserKey).(*model.User)
	jobs, err := service.GlobalNodeManager.QueueNodeUpdates(c.Request.Context(), config.GlobalConfig.HTMLPath, user.ID, req.Target)
	if err != nil {
		Fail(c, err.Error())
		return
	}
	for _, job := range jobs {
		if job.State == "queued" {
			c.JSON(http.StatusAccepted, gin.H{"code": 0, "msg": "已提交更新请求，等待节点确认", "data": jobs})
			return
		}
	}
	Fail(c, "节点控制通道不可用，更新任务未能下发")
}

func HandleNodeUpdateStatus(c *gin.Context) {
	user := c.MustGet(middleware.ContextUserKey).(*model.User)
	job, ok := service.GlobalNodeManager.GetNodeUpdate(c.Param("id"), user.ID)
	if !ok {
		FailStatus(c, http.StatusNotFound, 404, "更新任务不存在或已过期")
		return
	}
	c.Header("Cache-Control", "no-store")
	Success(c, job)
}
