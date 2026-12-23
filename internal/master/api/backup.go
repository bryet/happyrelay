package api

import (
	"happyrelay/internal/master/service"

	"github.com/gin-gonic/gin"
)

// HandlePanelBackupList 查看自动备份配置与已有备份列表。
func HandlePanelBackupList(c *gin.Context) {
	Success(c, service.ListDatabaseBackups(c.Request.Context()))
}

// HandlePanelBackupNow 立即触发一次 SQLite 一致性热备。
func HandlePanelBackupNow(c *gin.Context) {
	fi, err := service.RunDatabaseBackup(c.Request.Context(), "manual")
	if err != nil {
		Fail(c, err.Error())
		return
	}
	SuccessMsg(c, "数据库热备完成", fi)
}
