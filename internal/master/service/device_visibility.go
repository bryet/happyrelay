package service

import (
	"context"
	"errors"

	"happyrelay/internal/master/model"
)

func canViewDevice(user *model.User, group model.DeviceGroup) bool {
	return user != nil && group.HideStatus == 0 && checkDeviceGroupPermission(user, group, "探针") == nil
}

// 状态查询和手动清理使用同一份可见节点配置。查询失败时禁止部分清理。
func loadProbeGroups(ctx context.Context, user *model.User, id uint) ([]model.DeviceGroup, error) {
	if user == nil || user.ID == 0 || user.Banned {
		return nil, ErrDeviceGroupUnauthorized
	}
	query := model.DB.WithContext(ctx).Select("id, name, type, token, connect_host, down_sec, hide_status, traffic_used").Where("uid = ?", user.ID)
	if id != 0 {
		query = query.Where("id = ?", id)
	}
	var groups []model.DeviceGroup
	if err := query.Find(&groups).Error; err != nil {
		return nil, errors.New("读取探针节点失败，请稍后重试")
	}
	visible := groups[:0]
	for _, group := range groups {
		if canViewDevice(user, group) {
			visible = append(visible, group)
		}
	}
	return visible, nil
}

func probeGroupsByID(groups []model.DeviceGroup) map[uint]*model.DeviceGroup {
	visible := make(map[uint]*model.DeviceGroup, len(groups))
	for i := range groups {
		visible[groups[i].ID] = &groups[i]
	}
	return visible
}
