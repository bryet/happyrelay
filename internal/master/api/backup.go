package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"happyrelay/internal/master/middleware"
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

// HandlePanelBackupExport 直接下载原始 JSON，避免浏览器重编码大整数流量统计。
func HandlePanelBackupExport(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	user, ok := RequireUser(c)
	if !ok {
		return
	}
	backup, err := service.ExportPanelBackup(c.Request.Context(), user.ID)
	if err != nil {
		FailStatus(c, http.StatusConflict, -1, err.Error())
		return
	}
	data, err := json.Marshal(backup)
	if err != nil {
		FailStatus(c, http.StatusInternalServerError, -1, "生成备份文件失败")
		return
	}
	if len(data) > middleware.MaxPanelBackupBytes {
		FailStatus(c, http.StatusRequestEntityTooLarge, -1, "备份文件超过 64 MiB，请使用 SQLite 热备份")
		return
	}
	filename := "happyrelay-backup-" + backup.CreatedAt.Format("20060102-150405") + ".json"
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, "application/json; charset=utf-8", data)
}

func HandlePanelBackupRestore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	user, ok := RequireUser(c)
	if !ok {
		return
	}
	if c.ContentType() != "application/json" {
		FailStatus(c, http.StatusUnsupportedMediaType, -1, "请选择 JSON 备份文件")
		return
	}
	if c.Request.ContentLength > middleware.MaxPanelBackupBytes {
		FailStatus(c, http.StatusRequestEntityTooLarge, -1, "备份文件不能超过 64 MiB")
		return
	}
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	var backup service.PanelBackup
	err := dec.Decode(&backup)
	if err == nil {
		if _, err = dec.Token(); err == nil {
			err = errors.New("extra JSON value")
		} else if errors.Is(err, io.EOF) {
			err = nil
		}
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			FailStatus(c, http.StatusRequestEntityTooLarge, -1, "备份文件不能超过 64 MiB")
		} else {
			FailStatus(c, http.StatusBadRequest, -1, "备份文件格式无效或内容不完整")
		}
		return
	}
	if err := service.RestorePanelBackup(c.Request.Context(), user.ID, &backup); err != nil {
		FailStatus(c, http.StatusUnprocessableEntity, -1, err.Error())
		return
	}
	SuccessMsg(c, "备份已恢复", gin.H{"nodes": len(backup.Groups), "rules": len(backup.Rules)})
}
