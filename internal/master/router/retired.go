package router

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

// Reject retired endpoints before authentication, static fallback or business handlers.
func retiredAPIs() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := strings.TrimPrefix(c.Request.URL.Path, "/api/v1")
		retired := false
		for _, prefix := range []string{"/payment", "/user/shop", "/user/aff", "/admin/shop", "/admin/aff", "/admin/user", "/admin/usergroup", "/admin/kv"} {
			if p == prefix || strings.HasPrefix(p, prefix+"/") {
				retired = true
			}
		}
		for _, path := range []string{"/user/renew", "/user/update_column", "/user/devicegroup/looking_glass", "/admin/statistic", "/admin/forward/batch_update"} {
			if p == path {
				retired = true
			}
		}
		if p == "/admin/forward" && c.Request.Method == http.MethodDelete {
			retired = true
		}
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/") && retired {
			c.Header("Cache-Control", "no-store")
			c.AbortWithStatusJSON(http.StatusGone, gin.H{"code": 410, "msg": "此功能已停用 / This feature has been retired"})
			return
		}
		c.Next()
	}
}
