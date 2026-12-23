package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"happyrelay/pkg/protocol"
)

// Read at most limit+1 before any JSON binding or handler-side mutation. This
// also covers legacy handlers that ignore an io.ReadAll/decoder trailing error.
func ConfigBodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 备份可大于单条控制消息。先限制读取量，等会话验证通过后再解析文件。
		if c.FullPath() == "/api/v1/panel/backup/restore" {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxPanelBackupBytes)
			c.Next()
			return
		}
		if !strings.HasPrefix(c.Request.URL.Path, "/api/") || c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Body == nil {
			c.Next()
			return
		}
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, protocol.MaxControlBytes+1))
		_ = c.Request.Body.Close()
		if err != nil || len(body) > protocol.MaxControlBytes {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{"code": -1, "msg": "request exceeds configuration body limit"})
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		c.Next()
	}
}

const MaxPanelBackupBytes = 64 << 20
