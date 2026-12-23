package api

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
	"strings"

	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/model"
	"happyrelay/internal/master/service"

	"github.com/gin-gonic/gin"
)

func inferAuditTarget(c *gin.Context) (string, string) {
	fullPath := c.FullPath()
	if fullPath == "" {
		fullPath = c.Request.URL.Path
	}
	for _, key := range []string{"id", "rule_id", "key", "handle", "order_no", "gid"} {
		if v := strings.TrimSpace(c.Param(key)); v != "" {
			return inferAuditResource(fullPath), v
		}
	}
	return inferAuditResource(fullPath), ""
}

func inferAuditResource(path string) string {
	switch {
	case strings.Contains(path, "/kv/"):
		return "setting"
	case strings.Contains(path, "/backup/"):
		return "backup"
	case strings.Contains(path, "/terminal"):
		return "node_terminal"
	case strings.Contains(path, "/node/"):
		return "node"
	case strings.Contains(path, "/devicegroup"):
		return "device_group"
	case strings.Contains(path, "/forward"):
		return "forward_rule"
	case strings.Contains(path, "/user"):
		return "user"
	default:
		return "panel"
	}
}

// AuditMiddleware 记录面板成功的写操作。
func AuditMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method != http.MethodPost && method != http.MethodPut && method != http.MethodDelete && method != http.MethodPatch {
			c.Next()
			return
		}
		// 跳过纯只读搜索 POST 接口
		if strings.HasSuffix(c.FullPath(), "/search_rules") || strings.HasSuffix(c.FullPath(), "/diagnose") {
			c.Next()
			return
		}

		var rawBody []byte
		// 备份包含节点令牌和代理配置，审计只记录操作本身。
		if c.Request.Body != nil && !strings.HasPrefix(c.FullPath(), "/api/v1/panel/backup/") {
			rawBody, _ = io.ReadAll(io.LimitReader(c.Request.Body, 16<<10))
			c.Request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(rawBody), c.Request.Body))
		}

		c.Next()

		if c.Writer.Status() >= 400 {
			return
		}
		uVal, exists := c.Get(middleware.ContextUserKey)
		if !exists {
			return
		}
		operator, ok := uVal.(*model.User)
		if !ok {
			return
		}
		route := c.FullPath()
		if route == "" {
			route = c.Request.URL.Path
		}
		action := method + " " + strings.TrimPrefix(route, "/api/v1")
		targetType, targetID := inferAuditTarget(c)
		detail := service.SanitizeAuditPayload(rawBody)
		service.RecordAuditLog(c.Request.Context(), operator.ID, operator.Username, action, targetType, targetID, detail, c.ClientIP())
	}
}

// HandleAuditLogs 分页查询面板操作审计日志。
func HandleAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	rows, total, err := service.ListAuditLogs(c.Request.Context(), service.AuditLogQuery{
		Actor:   c.Query("actor"),
		Action:  c.Query("action"),
		Keyword: c.Query("keyword"),
		Page:    page,
		Size:    size,
	})
	if err != nil {
		Fail(c, "查询审计日志失败")
		return
	}
	Success(c, gin.H{
		"list":  rows,
		"total": total,
		"page":  max(1, page),
		"size":  min(100, max(1, size)),
	})
}
