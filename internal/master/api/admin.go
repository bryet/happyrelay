package api

import (
	"strconv"

	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/model"
	"happyrelay/internal/master/service"

	"github.com/gin-gonic/gin"
)

// HandlePanelReorder 更新面板资源的显示顺序。
func HandlePanelReorder(modelName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		uVal, exists := c.Get(middleware.ContextUserKey)
		var currentUser *model.User
		if exists && uVal != nil {
			currentUser = uVal.(*model.User)
		}

		var req struct {
			IDs       []uint `json:"ids"`
			ShowOrder []int  `json:"show_order"`
		}
		if err := c.ShouldBindJSON(&req); err == nil {
			for i, id := range req.IDs {
				if i < len(req.ShowOrder) {
					switch modelName {
					case "devicegroup":
						folderID, _ := strconv.Atoi(c.Query("folder_id"))
						if err := service.DefaultDeviceGroupService.UpdateGroupOrder(c.Request.Context(), currentUser, folderID, id, req.ShowOrder[i]); err != nil {
							Fail(c, err.Error())
							return
						}
					}
				}
			}
		}
		SuccessMsg(c, "排序更新成功")
	}
}
