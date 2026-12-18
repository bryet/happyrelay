package api

import (
	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/model"
	"happyrelay/internal/master/service"

	"github.com/gin-gonic/gin"
)

func HandleStatusWebSocket(pull bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet(middleware.ContextUserKey).(*model.User)
		session := c.MustGet(middleware.ContextSessionKey).(model.UserSession)
		c.Header("Cache-Control", "no-store")
		service.GlobalNodeManager.HandleStatusWebSocket(c.Writer, c.Request, user.ID, session, pull)
	}
}
