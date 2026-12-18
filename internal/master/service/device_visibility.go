package service

import (
	"happyrelay/internal/master/model"
)

func canViewDevice(user *model.User, group model.DeviceGroup) bool {
	if user == nil {
		return false
	}
	if user.Admin {
		return true
	}
	if group.HideStatus == 2 || (group.IsSingleTunnel() && group.UID != int64(user.ID)) {
		return false
	}
	return checkDeviceGroupPermission(user, group, "探针") == nil
}
