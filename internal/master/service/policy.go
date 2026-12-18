package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"happyrelay/internal/master/model"

	"gorm.io/gorm"
)

// CheckUserGroupPermission 校验用户组是否有权限使用指定设备组
func CheckUserGroupPermission(user *model.User, dgID int64, nodeType string) error {
	if dgID <= 0 {
		return nil
	}
	if user == nil {
		return errors.New("missing identity")
	}
	var dg model.DeviceGroup
	if err := model.DB.First(&dg, dgID).Error; err != nil {
		return err
	}
	return checkDeviceGroupPermission(user, dg, nodeType)
}
func checkDeviceGroupPermission(user *model.User, group model.DeviceGroup, position string) error {
	if user == nil || user.Banned {
		return errors.New("missing or banned identity")
	}
	if user.Admin {
		return nil
	}
	if group.HideStatus == 2 {
		return errors.New("device is hidden")
	}
	if group.AccessMode == "shared" {
		return nil
	}
	if group.AccessMode != "restricted" {
		return errors.New("invalid device ACL")
	}
	allowed := false
	for _, raw := range strings.Split(group.AllowedUserIDs, ",") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
		if err != nil || id == 0 {
			return errors.New("invalid device ACL")
		}
		if id == uint64(user.ID) {
			allowed = true
		}
	}
	if allowed {
		return nil
	}
	return fmt.Errorf("UID %d 无权使用%s节点 [%s]", user.ID, position, group.Name)
}

func loadForwardDeviceGroup(db *gorm.DB, user *model.User, owner, id int64, position string) (model.DeviceGroup, error) {
	var group model.DeviceGroup
	if err := db.First(&group, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return group, fmt.Errorf("%s设备组不存在", position)
		}
		return group, err
	}
	return group, checkForwardDeviceAccess(user, owner, group, position)
}

func checkForwardDeviceAccess(user *model.User, owner int64, group model.DeviceGroup, position string) error {
	if user != nil && !user.Admin && group.IsSingleTunnel() && group.UID != owner {
		return fmt.Errorf("无权使用其他用户的单端%s节点", position)
	}
	return checkDeviceGroupPermission(user, group, position)
}

func validateForwardDeviceGroups(db *gorm.DB, user *model.User, owner, inID, outID int64) error {
	if inID <= 0 {
		return errors.New("请先选择入口设备组")
	}
	in, err := loadForwardDeviceGroup(db, user, owner, inID, "入口")
	if err != nil {
		return err
	}
	var out model.DeviceGroup
	if outID > 0 {
		out, err = loadForwardDeviceGroup(db, user, owner, outID, "出口")
		if err != nil {
			return err
		}
	}
	return checkDeviceGroupPolicy(in, out, inID, outID, false)
}

// ValidateDeviceGroupPolicy 验证入口与出口节点策略，包括：节点类型、直接转发策略(direct_policy)、限制出口(allowed_out)、限制入口(allowed_in)
func ValidateDeviceGroupPolicy(user *model.User, dgInID, dgOutID int64) error {
	var inDG, outDG model.DeviceGroup
	if dgInID > 0 {
		_ = model.DB.First(&inDG, dgInID).Error
	}
	if dgOutID > 0 {
		_ = model.DB.First(&outDG, dgOutID).Error
	}
	return checkDeviceGroupPolicy(inDG, outDG, dgInID, dgOutID, false)
}

func checkDeviceGroupPolicy(inDG, outDG model.DeviceGroup, dgInID, dgOutID int64, existingRule bool) error {
	if dgInID <= 0 || inDG.ID == 0 {
		return errors.New("请先选择隧道入口")
	}
	if dgOutID > 0 && outDG.ID == 0 {
		return errors.New("隧道出口不存在")
	}
	if inDG.ID != 0 {
		if !inDG.IsInbound() {
			return fmt.Errorf("节点 [%s] 不是隧道入口", inDG.Name)
		}
		config := inDG.GetParsedConfig()
		if config.DirectPolicy == 0 && dgOutID <= 0 && (!existingRule || config.DirectPolicySet) {
			return fmt.Errorf("入口节点 [%s] 禁止直接转发，必须选择出口节点", inDG.Name)
		}
		if config.DirectPolicy == 2 && dgOutID > 0 {
			return fmt.Errorf("入口节点 [%s] 已配置为强制直接转发，无需且不能指定出口节点", inDG.Name)
		}
	}
	if outDG.ID != 0 && !outDG.IsOutbound() {
		return fmt.Errorf("节点 [%s] 不是隧道出口或单端隧道", outDG.Name)
	}

	// 限制出口 (allowed_out)
	if inDG.ID > 0 && inDG.AllowedOut != "" && dgOutID > 0 {
		allowedOutStr := inDG.AllowedOut
		if strings.Contains(allowedOutStr, "禁止单端") && outDG.IsSingleTunnel() {
			return fmt.Errorf("入口节点 [%s] 已配置禁止连接单端出口节点", inDG.Name)
		}
		allowedList := strings.Split(allowedOutStr, ",")
		isAllowed := false
		hasNumericConstraints := false
		for _, item := range allowedList {
			item = strings.TrimSpace(item)
			if idVal, err := strconv.ParseInt(item, 10, 64); err == nil {
				hasNumericConstraints = true
				if idVal == dgOutID {
					isAllowed = true
					break
				}
			}
		}
		if hasNumericConstraints && !isAllowed {
			return fmt.Errorf("入口节点 [%s] 限制仅允许连接出口节点 [%s]，当前选择 [%s] 不在允许列表中", inDG.Name, inDG.AllowedOut, outDG.Name)
		}
	}

	// 限制入口 (allowed_in)
	if outDG.ID > 0 && outDG.AllowedIn != "" && dgInID > 0 {
		allowedInStr := outDG.AllowedIn
		allowedList := strings.Split(allowedInStr, ",")
		isAllowed := false
		hasNumericConstraints := false
		for _, item := range allowedList {
			item = strings.TrimSpace(item)
			if idVal, err := strconv.ParseInt(item, 10, 64); err == nil {
				hasNumericConstraints = true
				if idVal == dgInID {
					isAllowed = true
					break
				}
			}
		}
		if hasNumericConstraints && !isAllowed {
			return fmt.Errorf("出口节点 [%s] 限制仅允许入口节点 [%s] 使用，当前入口 [%s] 无权使用该出口", outDG.Name, outDG.AllowedIn, inDG.Name)
		}
	}

	return nil
}
