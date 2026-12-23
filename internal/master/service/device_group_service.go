package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/model"
)

var (
	ErrDeviceGroupNotFound     = errors.New("节点不存在")
	ErrDeviceGroupUnauthorized = errors.New("无权操作该设备组")
	ErrDeviceGroupNameEmpty    = errors.New("设备组名称不能为空")
)

// DeviceGroupServerItem 节点在线遥测项
type DeviceGroupServerItem struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Handle  string `json:"handle"`
	Online  bool   `json:"online"`
	IP      string `json:"ip"`
	Version string `json:"version"`
}

// DeviceGroupItem 设备组出参实体
type DeviceGroupItem struct {
	model.DeviceGroup
	Type            string                  `json:"type"`
	Servers         []DeviceGroupServerItem `json:"servers"`
	DisplayNum      int                     `json:"display_num"`
	DisplayProtocol string                  `json:"display_protocol,omitempty"`
	AllowTargets    string                  `json:"allow_targets,omitempty"`
}

// DeviceGroupListOption 设备组列表查询规约
type DeviceGroupListOption struct {
	CurrentUser *model.User
	FolderIDStr string
}

// DeviceGroupSaveRequest 设备组创建强类型请求体 (Station 5, Station 15)
type DeviceGroupSaveRequest struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	ConnectHost string      `json:"connect_host"`
	PortRange   string      `json:"port_range"`
	AllowedOut  string      `json:"allowed_out"`
	AllowedIn   string      `json:"allowed_in"`
	Note        string      `json:"note"`
	DownSec     *int        `json:"down_sec"`
	HideStatus  *int        `json:"hide_status"`
	ShowOrder   *int        `json:"show_order"`
	Token       string      `json:"token"`
	Config      interface{} `json:"config"`
	FolderID    uint        `json:"folder_id"`
}

// ToModel 将请求体转换为数据库实体
func (r *DeviceGroupSaveRequest) ToModel() model.DeviceGroup {
	var group model.DeviceGroup
	group.Name = strings.TrimSpace(r.Name)
	group.Type = r.Type
	group.ConnectHost = r.ConnectHost
	group.PortRange = r.PortRange
	group.AllowedOut = r.AllowedOut
	group.AllowedIn = r.AllowedIn
	group.Note = r.Note
	if r.DownSec != nil {
		group.DownSec = *r.DownSec
	} else {
		group.DownSec = 30
	}
	if r.HideStatus != nil {
		group.HideStatus = *r.HideStatus
	}
	if r.ShowOrder != nil {
		group.ShowOrder = *r.ShowOrder
	}
	group.Token = r.Token
	if r.Config != nil {
		switch c := r.Config.(type) {
		case string:
			group.Config = c
		default:
			if b, err := json.Marshal(c); err == nil {
				group.Config = string(b)
			}
		}
	}
	return group
}

// DeviceGroupUpdateRequest 设备组更新强类型请求体 (Station 5, Station 15)
type DeviceGroupUpdateRequest struct {
	Name        *string     `json:"name"`
	Type        *string     `json:"type"`
	ConnectHost *string     `json:"connect_host"`
	PortRange   *string     `json:"port_range"`
	AllowedOut  *string     `json:"allowed_out"`
	AllowedIn   *string     `json:"allowed_in"`
	Note        *string     `json:"note"`
	DownSec     *int        `json:"down_sec"`
	HideStatus  *int        `json:"hide_status"`
	ShowOrder   *int        `json:"show_order"`
	Config      interface{} `json:"config"`
}

// ToUpdatesMap 将更新请求体转换为字段字典
func (r *DeviceGroupUpdateRequest) ToUpdatesMap() map[string]interface{} {
	updates := make(map[string]interface{})
	if r.Name != nil {
		updates["name"] = strings.TrimSpace(*r.Name)
	}
	if r.Type != nil {
		updates["type"] = *r.Type
	}
	if r.ConnectHost != nil {
		updates["connect_host"] = *r.ConnectHost
	}
	if r.PortRange != nil {
		updates["port_range"] = *r.PortRange
	}
	if r.AllowedOut != nil {
		updates["allowed_out"] = *r.AllowedOut
	}
	if r.AllowedIn != nil {
		updates["allowed_in"] = *r.AllowedIn
	}
	if r.Note != nil {
		updates["note"] = *r.Note
	}
	if r.DownSec != nil {
		updates["down_sec"] = *r.DownSec
	}
	if r.HideStatus != nil {
		updates["hide_status"] = *r.HideStatus
	}
	if r.ShowOrder != nil {
		updates["show_order"] = *r.ShowOrder
	}
	if r.Config != nil {
		updates["config"] = r.Config
	}
	return updates
}

// ClientDebugConfigDTO 节点/设备组调试配置出参实体 (Station 15)
type ClientDebugConfigDTO struct {
	DeviceGroup    model.DeviceGroup      `json:"device_group"`
	ParsedConfig   map[string]interface{} `json:"parsed_config"`
	Rules          []model.ForwardRule    `json:"rules"`
	RulesCount     int                    `json:"rules_count"`
	IsOnline       bool                   `json:"is_online"`
	OnlineCount    int                    `json:"online_count"`
	ConnectedNode  *ConnectedNode         `json:"connected_node"`
	ConnectedNodes []*ConnectedNode       `json:"connected_nodes,omitempty"`
}

// DeviceGroupService 设备组与网络节点领域服务接口 (Station 5, Station 15)
type DeviceGroupService interface {
	ListDeviceGroups(ctx context.Context, opt DeviceGroupListOption) ([]DeviceGroupItem, error)
	CreateDeviceGroup(ctx context.Context, currentUser *model.User, group *model.DeviceGroup, folderID uint) (*model.DeviceGroup, error)
	UpdateDeviceGroup(ctx context.Context, currentUser *model.User, id int, req DeviceGroupUpdateRequest) (*model.DeviceGroup, error)
	DeleteDeviceGroups(ctx context.Context, currentUser *model.User, ids []uint) error
	ResetToken(ctx context.Context, currentUser *model.User, id int) (string, error)
	ResetTraffic(ctx context.Context, currentUser *model.User, ids []uint) error
	ListGroupFolders(ctx context.Context) ([]DeviceGroupFolderItem, int64, error)
	SaveGroupFolder(ctx context.Context, id uint, name string) error
	DeleteGroupFolders(ctx context.Context, ids []uint) error
	BindGroupsToFolder(ctx context.Context, folderID uint, itemIDs []uint) error
	GetClientDebugConfig(ctx context.Context, token string) (*ClientDebugConfigDTO, error)
	UpdateGroupOrder(ctx context.Context, user *model.User, folderID int, id uint, order int) error
}

type deviceGroupService struct{}

var DefaultDeviceGroupService DeviceGroupService = &deviceGroupService{}

// CreateDeviceGroup 创建入口或出口节点
func (s *deviceGroupService) CreateDeviceGroup(ctx context.Context, currentUser *model.User, group *model.DeviceGroup, folderID uint) (*model.DeviceGroup, error) {
	if currentUser == nil || currentUser.Banned {
		return nil, ErrDeviceGroupUnauthorized
	}
	group.Name = strings.TrimSpace(group.Name)
	if group.Name == "" {
		return nil, ErrDeviceGroupNameEmpty
	}
	if group.Type != "" && group.NormalizedType() == "" {
		return nil, errors.New("节点类型仅支持隧道入口和隧道出口")
	}

	if group.Type == "" {
		group.Type = model.DGTypeInbound
	}
	if group.UID != 0 && group.UID != int64(currentUser.ID) {
		return nil, ErrDeviceGroupUnauthorized
	}
	if group.UID == 0 {
		group.UID = int64(currentUser.ID)
	}
	if err := group.ValidateConfiguration(); err != nil {
		return nil, err
	}
	if err := ValidatePortRange(group.PortRange); err != nil {
		return nil, err
	}
	group.Type = group.NormalizedType()

	if group.Token == "" {
		group.Token = middleware.GenerateToken()
	}
	if group.Config == "" {
		group.Config = "{}"
	}
	if err := model.CreateDeviceGroupWithPlan(model.DB.WithContext(ctx), group); err != nil {
		return nil, fmt.Errorf("创建失败: %w", err)
	}

	if folderID > 0 {
		model.DB.WithContext(ctx).Create(&model.DeviceGroupFolderRel{
			FolderID: folderID,
			DGID:     group.ID,
		})
	}

	GlobalNodeManager.ScheduleAllRulePlans()
	return group, nil
}

// UpdateDeviceGroup 更新设备组配置
func (s *deviceGroupService) UpdateDeviceGroup(ctx context.Context, currentUser *model.User, id int, req DeviceGroupUpdateRequest) (*model.DeviceGroup, error) {
	var group model.DeviceGroup
	if err := model.DB.WithContext(ctx).First(&group, id).Error; err != nil {
		return nil, ErrDeviceGroupNotFound
	}
	if currentUser == nil || currentUser.Banned || group.UID != int64(currentUser.ID) {
		return nil, ErrDeviceGroupUnauthorized
	}

	updates := req.ToUpdatesMap()

	if nameVal, exists := updates["name"]; exists {
		nameStr := strings.TrimSpace(fmt.Sprintf("%v", nameVal))
		if nameStr == "" {
			return nil, ErrDeviceGroupNameEmpty
		}
		updates["name"] = nameStr
	}

	if typeVal, exists := updates["type"]; exists {
		if t, ok := typeVal.(string); ok && t != "" {
			tmp := model.DeviceGroup{Type: t}
			norm := tmp.NormalizedType()
			if norm == "" {
				return nil, errors.New("节点类型仅支持隧道入口和隧道出口")
			}
			updates["type"] = norm
		}
	}

	if prRaw, exists := updates["port_range"]; exists {
		if prStr, ok := prRaw.(string); ok {
			if err := ValidatePortRange(prStr); err != nil {
				return nil, err
			}
		}
	}

	if cfgRaw, exists := updates["config"]; exists {
		text, ok := cfgRaw.(string)
		if !ok {
			bytes, err := json.Marshal(cfgRaw)
			if err != nil {
				return nil, errors.New("配置格式无效")
			}
			text = string(bytes)
		}
		candidate := group
		candidate.Config = text
		if err := candidate.ValidateConfiguration(); err != nil {
			return nil, err
		}
		updates["config"] = text
	}
	previousToken := group.Token
	if err := model.UpdateDeviceGroupWithPlan(model.DB.WithContext(ctx), &group, updates); err != nil {
		return nil, fmt.Errorf("保存配置失败: %w", err)
	}

	if err := model.DB.WithContext(ctx).First(&group, id).Error; err != nil {
		return nil, errors.New("读取配置失败")
	}

	if group.Token != previousToken {
		_ = model.DB.WithContext(ctx).Model(&group).Update("allow_stream_replace", true).Error
		GlobalNodeManager.DisconnectDeviceGroup(group.ID)
	}
	GlobalNodeManager.ScheduleAllRulePlans()
	GlobalNodeManager.PushRulesForDeviceGroup(group.ID)
	GlobalNodeManager.ScheduleAllRulePlans()

	return &group, nil
}

// DeleteDeviceGroups 批量删除设备组
func (s *deviceGroupService) DeleteDeviceGroups(ctx context.Context, currentUser *model.User, ids []uint) error {
	if currentUser == nil || currentUser.Banned {
		return ErrDeviceGroupUnauthorized
	}
	if len(ids) == 0 {
		return nil
	}
	for _, id := range ids {
		var group model.DeviceGroup
		if err := model.DB.WithContext(ctx).First(&group, id).Error; err == nil {
			if currentUser != nil && group.UID == int64(currentUser.ID) {
				if err := model.DB.WithContext(ctx).Delete(&group).Error; err != nil {
					return err
				}
				GlobalNodeManager.DisconnectDeviceGroup(group.ID)
				GlobalNodeManager.ScheduleAllRulePlans()
				model.DB.WithContext(ctx).Where("dg_id = ?", id).Delete(&model.DeviceGroupFolderRel{})
				model.DB.WithContext(ctx).Where("device_group_id = ?", id).Delete(&model.TrafficStream{})
			}
		}
	}
	return nil
}

// ResetToken 重置设备组接入 Token
func (s *deviceGroupService) ResetToken(ctx context.Context, currentUser *model.User, id int) (string, error) {
	var group model.DeviceGroup
	if err := model.DB.WithContext(ctx).First(&group, id).Error; err != nil {
		return "", ErrDeviceGroupNotFound
	}
	if currentUser == nil || currentUser.Banned || group.UID != int64(currentUser.ID) {
		return "", ErrDeviceGroupUnauthorized
	}
	newToken := middleware.GenerateToken()
	if err := model.DB.WithContext(ctx).Model(&group).Updates(map[string]interface{}{
		"token":                newToken,
		"allow_stream_replace": true,
	}).Error; err != nil {
		return "", errors.New("重置失败")
	}
	GlobalNodeManager.DisconnectDeviceGroup(group.ID)
	GlobalNodeManager.ScheduleAllRulePlans()
	return newToken, nil
}

// ResetTraffic 清空设备组累计流量
func (s *deviceGroupService) ResetTraffic(ctx context.Context, currentUser *model.User, ids []uint) error {
	if currentUser == nil || currentUser.Banned {
		return ErrDeviceGroupUnauthorized
	}
	if len(ids) == 0 {
		return errors.New("请选择要清空流量的设备组")
	}
	query := model.DB.WithContext(ctx).Model(&model.DeviceGroup{}).Where("id IN ?", ids)
	query = query.Where("uid = ?", currentUser.ID)
	return query.Update("traffic_used", 0).Error
}

// ListDeviceGroups 查询设备组列表
func (s *deviceGroupService) ListDeviceGroups(ctx context.Context, opt DeviceGroupListOption) ([]DeviceGroupItem, error) {
	var groups []model.DeviceGroup
	folderIDStr := opt.FolderIDStr
	if folderIDStr == "unbound" || folderIDStr == "0" {
		if err := model.DB.WithContext(ctx).Where("id NOT IN (SELECT dg_id FROM device_group_folder_rels)").Order("show_order ASC, id ASC").Find(&groups).Error; err != nil {
			return nil, err
		}
	} else if fID, err := strconv.Atoi(folderIDStr); err == nil && fID > 0 {
		if err := model.DB.WithContext(ctx).Table("device_groups").
			Joins("JOIN device_group_folder_rels ON device_group_folder_rels.dg_id = device_groups.id").
			Where("device_group_folder_rels.folder_id = ?", fID).
			Order("device_group_folder_rels.show_order ASC, device_groups.show_order ASC, device_groups.id ASC").
			Find(&groups).Error; err != nil {
			return nil, err
		}
	} else {
		if err := model.DB.WithContext(ctx).Order("show_order ASC, id ASC").Find(&groups).Error; err != nil {
			return nil, err
		}
	}

	viewer := opt.CurrentUser
	allowTargetsByGroup := computeDeviceGroupAllowTargets(ctx, groups)

	res := make([]DeviceGroupItem, 0, len(groups))
	for _, g := range groups {
		if viewer == nil || viewer.Banned {
			continue
		}
		if g.Config == "" {
			g.Config = "{}"
		}

		groupType := g.FullType()
		displayProto := g.GetParsedConfig().Protocol
		g.DisplayProtocol = displayProto

		servers := make([]DeviceGroupServerItem, 0)
		allNodes := GlobalNodeManager.GetNodesByToken(g.Token)
		multi := len(allNodes) > 1
		for _, node := range allNodes {
			if !node.Online {
				continue
			}
			label := g.Name
			if multi && node.Hostname != "" {
				label = fmt.Sprintf("%s (%s)", g.Name, node.Hostname)
			}
			servers = append(servers, DeviceGroupServerItem{
				ID:      node.ID,
				Name:    label,
				Handle:  node.Handle(),
				Online:  true,
				IP:      node.RemoteIP,
				Version: node.Version,
			})
		}

		allowTargets := ""
		if allowTargetsByGroup != nil {
			allowTargets = allowTargetsByGroup[g.ID]
		}

		res = append(res, DeviceGroupItem{
			DeviceGroup:     g,
			Type:            groupType,
			Servers:         servers,
			DisplayNum:      len(servers),
			DisplayProtocol: displayProto,
			AllowTargets:    allowTargets,
		})
	}

	return res, nil
}

// ListGroupFolders 获取设备组文件夹列表 (委托至 DeviceGroupFolderService)
func (s *deviceGroupService) ListGroupFolders(ctx context.Context) ([]DeviceGroupFolderItem, int64, error) {
	return DefaultDeviceGroupFolderService.ListGroupFolders(ctx)
}

// SaveGroupFolder 创建或更新设备组文件夹 (委托至 DeviceGroupFolderService)
func (s *deviceGroupService) SaveGroupFolder(ctx context.Context, id uint, name string) error {
	return DefaultDeviceGroupFolderService.SaveGroupFolder(ctx, id, name)
}

// DeleteGroupFolders 批量删除设备组文件夹 (委托至 DeviceGroupFolderService)
func (s *deviceGroupService) DeleteGroupFolders(ctx context.Context, ids []uint) error {
	return DefaultDeviceGroupFolderService.DeleteGroupFolders(ctx, ids)
}

// BindGroupsToFolder 绑定或解绑设备组到文件夹 (委托至 DeviceGroupFolderService)
func (s *deviceGroupService) BindGroupsToFolder(ctx context.Context, folderID uint, itemIDs []uint) error {
	return DefaultDeviceGroupFolderService.BindGroupsToFolder(ctx, folderID, itemIDs)
}

// GetClientDebugConfig 获取指定节点/设备组的实时调试配置与规则列表 (Station 15)
func (s *deviceGroupService) GetClientDebugConfig(ctx context.Context, token string) (*ClientDebugConfigDTO, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("缺少 token 参数")
	}

	var dg model.DeviceGroup
	if err := model.DB.WithContext(ctx).Where("token = ?", token).First(&dg).Error; err != nil {
		return nil, errors.New("未找到对应的设备组或 Token 无效")
	}

	var rules []model.ForwardRule
	model.DB.WithContext(ctx).Where("device_group_in = ? OR device_group_out = ?", dg.ID, dg.ID).Find(&rules)

	// The debug endpoint also serves egress nodes. Only an ingress plan needs the private key.
	for i := range rules {
		cfg := rules[i].GetParsedConfig()
		for j := range cfg.TLS {
			cfg.TLS[j].Key, cfg.TLS[j].Cert = "", ""
		}
		rules[i].Config = cfg.ToJSON()
	}

	allNodes := GlobalNodeManager.GetNodesByToken(token)
	var onlineNodes []*ConnectedNode
	for _, n := range allNodes {
		if n.Online {
			onlineNodes = append(onlineNodes, n)
		}
	}
	var primary *ConnectedNode
	if len(onlineNodes) > 0 {
		primary = onlineNodes[0]
	}
	isOnline := len(onlineNodes) > 0

	var parsedConfig map[string]interface{}
	if dg.Config != "" {
		_ = json.Unmarshal([]byte(dg.Config), &parsedConfig)
	}

	return &ClientDebugConfigDTO{
		DeviceGroup:    dg,
		ParsedConfig:   parsedConfig,
		Rules:          rules,
		RulesCount:     len(rules),
		IsOnline:       isOnline,
		OnlineCount:    len(onlineNodes),
		ConnectedNode:  primary,
		ConnectedNodes: onlineNodes,
	}, nil
}

// UpdateGroupOrder 更新设备组拖拽显示次序
func (s *deviceGroupService) UpdateGroupOrder(ctx context.Context, user *model.User, folderID int, id uint, order int) error {
	if user == nil || user.Banned {
		return ErrDeviceGroupUnauthorized
	}
	var group model.DeviceGroup
	if err := model.DB.WithContext(ctx).First(&group, id).Error; err != nil {
		return ErrDeviceGroupNotFound
	}
	if group.UID != int64(user.ID) {
		return ErrDeviceGroupUnauthorized
	}
	if folderID > 0 {
		return model.DB.WithContext(ctx).Model(&model.DeviceGroupFolderRel{}).
			Where("folder_id = ? AND dg_id = ?", folderID, id).
			Update("show_order", order).Error
	}
	db := model.DB.WithContext(ctx).Model(&model.DeviceGroup{}).Where("id = ?", id)
	db = db.Where("uid = ?", user.ID)
	return db.Update("show_order", order).Error
}
