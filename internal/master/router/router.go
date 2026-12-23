package router

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"happyrelay/internal/master/api"
	"happyrelay/internal/master/config"
	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/model"
	"happyrelay/internal/master/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// SetupRouter 构建并配置完整的 Gin HTTP 引擎与路由树
func SetupRouter(cfg *config.Config) *gin.Engine {
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		_ = r.SetTrustedProxies(nil)
		logrus.Warn("Invalid trusted proxies; using the direct peer address")
	}
	r.Use(middleware.SafeAccessLog(nil), middleware.SafeRecovery(nil), middleware.BrowserPolicy(cfg.AllowOrigins), middleware.ConfigBodyLimit())

	loginSource := middleware.NewAuthRateLimit(30, 15)
	loginAccount := middleware.NewAuthRateLimit(8, 15)

	// 挂载 REST API
	v1 := r.Group("/api/v1")
	{
		// 游客及公开配置
		v1.GET("/guest/kv/:key", api.HandleGuestKV)
		v1.POST("/auth/login", loginSource.BySource, api.HandleLogin(loginAccount))
		v1.POST("/auth/logout", api.HandleLogout)

		// 系统与状态
		v1.GET("/system/info", api.HandleSystemInfo)
		v1.GET("/system/info/queue", middleware.AuthRequired(), api.HandleQueueInfo)
		v1.GET("/system/node/status", middleware.AuthRequired(), func(c *gin.Context) {
			user := c.MustGet(middleware.ContextUserKey).(*model.User)
			c.Header("Cache-Control", "no-store")
			rows, err := service.GlobalNodeManager.GetStatusList(c.Request.Context(), user)
			if err != nil {
				api.FailStatus(c, http.StatusServiceUnavailable, 503, err.Error())
				return
			}
			api.Success(c, rows)
		})

		// 控制台节点页面的实时状态通道。
		v1.GET("/system/node/status_ws_pull", middleware.StatusWebSocketAuth(), api.HandleStatusWebSocket(true))
		v1.GET("/system/node/status_ws", middleware.StatusWebSocketAuth(), api.HandleStatusWebSocket(false))

		// 网页交互式终端 WebSocket 通道 (terminal.html)
		v1.GET("/system/node/terminal_ws/:sessionId", middleware.WebSocketAuth(service.TerminalWebSocketProtocol), api.HandleNodeTerminalWS)
		v1.POST("/system/node/terminal", middleware.AuthRequired(), api.AuditMiddleware(), api.HandleNodeTerminalSession)
		v1.POST("/system/node/terminal/:handle", middleware.AuthRequired(), api.AuditMiddleware(), api.HandleNodeTerminalSession)

		// 控制台节点维护接口。
		v1.PUT("/system/node/weight/:gid/:handle", middleware.AuthRequired(), api.AuditMiddleware(), api.HandleSetNodeWeight)
		v1.POST("/system/node/kick/:handle", middleware.AuthRequired(), api.AuditMiddleware(), api.HandleKickNode)
		v1.POST("/system/node/kick/offline", middleware.AuthRequired(), api.AuditMiddleware(), api.HandleKickOfflineNodes)
		v1.POST("/system/node/kick/offline/:handle", middleware.AuthRequired(), api.AuditMiddleware(), api.HandleKickOfflineNodes)
		v1.POST("/system/node/update", middleware.AuthRequired(), api.AuditMiddleware(), api.HandleUpdateNodeClient)
		v1.GET("/system/node/update/:id", middleware.AuthRequired(), api.HandleNodeUpdateStatus)

		// 节点 WebSocket 控制信道与配置接口
		v1.GET("/client/ws", func(c *gin.Context) {
			service.GlobalNodeManager.HandleWebSocketConnection(c.Writer, c.Request, c.ClientIP())
		})
		v1.GET("/client/config_v2", api.HandleClientConfigV2)

		// 用户鉴权路由
		userAuthed := v1.Group("/user")
		userAuthed.Use(middleware.AuthRequired())
		{
			userAuthed.GET("/info", api.HandleGetUserInfo)
			userAuthed.POST("/change_username", middleware.NewAuthRateLimit(8, 15).BySource, api.HandleChangeUsername)
			userAuthed.POST("/reset_password", api.HandleResetPassword)
			userAuthed.GET("/statistic", api.HandleUserStatistic)
			userAuthed.GET("/kv/:key", api.HandleUserKV)
			userAuthed.POST("/2fa/setup", api.HandleTOTPSetup)
			userAuthed.POST("/2fa/enable", api.HandleTOTPEnable)
			userAuthed.POST("/2fa/disable", api.HandleTOTPDisable)

			// 转发规则
			userAuthed.GET("/forward", api.HandleGetForwardRules)
			userAuthed.PUT("/forward", api.HandleCreateForwardRule)
			userAuthed.POST("/forward", api.HandleCreateForwardRule)
			userAuthed.POST("/forward/:id", api.HandleUpdateForwardRule)
			userAuthed.DELETE("/forward", api.HandleDeleteForwardRule)
			userAuthed.DELETE("/forward/:id", api.HandleDeleteForwardRule)
			userAuthed.POST("/forward/batch_create", api.HandleBatchCreateForwardRules)
			userAuthed.POST("/forward/batch_change", api.HandleBatchChangeForwardRules)
			userAuthed.POST("/forward/reset_traffic", api.HandleForwardResetTraffic)
			userAuthed.POST("/forward/search_rules", api.HandleSearchForwardRules)
			userAuthed.POST("/forward/batch_update", api.HandleBatchUpdateForwardRules)
			userAuthed.GET("/forward/:id/diagnose", api.HandleForwardDiagnose)
			userAuthed.POST("/forward/:id/diagnose", api.HandleForwardDiagnose)
			userAuthed.GET("/forward/folder", api.HandleForwardFolderList)
			userAuthed.PUT("/forward/folder", api.HandleForwardFolderSave)
			userAuthed.DELETE("/forward/folder", api.HandleForwardFolderDelete)
			userAuthed.POST("/forward/folder/bind", api.HandleForwardFolderBind)

		}

		// 面板操作接口由登录会话统一鉴权。
		panelAuthed := v1.Group("/panel")
		panelAuthed.Use(middleware.AuthRequired(), api.AuditMiddleware())
		{
			panelAuthed.GET("/audit_logs", api.HandleAuditLogs)
			panelAuthed.GET("/backup/list", api.HandlePanelBackupList)
			panelAuthed.POST("/backup/now", api.HandlePanelBackupNow)
			panelAuthed.POST("/backup/export", api.HandlePanelBackupExport)
			panelAuthed.POST("/backup/restore", api.HandlePanelBackupRestore)

			panelAuthed.GET("/devicegroup", api.HandleDeviceGroupList)
			panelAuthed.GET("/devicegroup/:id/rule_status", api.HandleNodeRuleStatus)
			panelAuthed.PUT("/devicegroup", api.HandleDeviceGroupCreate)
			panelAuthed.POST("/devicegroup/:id", api.HandleDeviceGroupUpdate)
			panelAuthed.DELETE("/devicegroup", api.HandleDeviceGroupDelete)
			panelAuthed.POST("/devicegroup/:id/reset_token", api.HandleDeviceGroupResetToken)
			panelAuthed.POST("/devicegroup/reset_traffic", api.HandleDeviceGroupResetTraffic)
			panelAuthed.POST("/devicegroup/reorder", api.HandlePanelReorder("devicegroup"))

			panelAuthed.GET("/devicegroup/folder", api.HandleDeviceGroupFolderList)
			panelAuthed.PUT("/devicegroup/folder", api.HandleDeviceGroupFolderSave)
			panelAuthed.DELETE("/devicegroup/folder", api.HandleDeviceGroupFolderDelete)
			panelAuthed.POST("/devicegroup/folder/bind", api.HandleDeviceGroupFolderBind)
		}
	}

	// 挂载静态前端资源 (public 目录)
	htmlPath := cfg.HTMLPath
	if _, err := os.Stat(htmlPath); err == nil {
		r.Static("/assets", filepath.Join(htmlPath, "assets"))
		r.Static("/download", filepath.Join(htmlPath, "download"))
		r.StaticFile("/terminal.html", filepath.Join(htmlPath, "terminal.html"))
		r.StaticFile("/favicon.ico", filepath.Join(htmlPath, "favicon.ico"))

		consolePath := filepath.Join(htmlPath, "console")
		r.GET("/console", func(c *gin.Context) {
			c.Redirect(http.StatusPermanentRedirect, "/console/")
		})
		r.StaticFile("/console/", filepath.Join(consolePath, "index.html"))
		r.Static("/console/assets", filepath.Join(consolePath, "assets"))

		docsPath := filepath.Join(htmlPath, "docs")
		if _, err := os.Stat(docsPath); err == nil {
			r.GET("/docs", func(c *gin.Context) {
				c.Redirect(http.StatusPermanentRedirect, "/docs/")
			})
			r.Static("/docs", docsPath)
		}

		// 默认入口与 SPA 回退
		r.NoRoute(func(c *gin.Context) {
			switch c.Request.URL.Path {
			case "/metrics", "/tz.html", "/tz2.html":
				c.Status(http.StatusNotFound)
				return
			}
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "API route not found"})
				return
			}
			if strings.HasPrefix(c.Request.URL.Path, "/console/") || strings.HasPrefix(c.Request.URL.Path, "/docs/") {
				c.Status(http.StatusNotFound)
				return
			}
			c.File(filepath.Join(htmlPath, "index.html"))
		})
	}

	return r
}
