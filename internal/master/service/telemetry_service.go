package service

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"happyrelay/internal/master/config"
	"happyrelay/internal/master/model"
	"happyrelay/pkg/cache"
)

var BuildVersion = "dev"

// ResolveNodeToken 将对外暴露的 handle (如 "node-1") 解析为节点接入 Token
func ResolveNodeToken(handle string) string {
	token, err := DefaultTelemetryService.ResolveNodeToken(context.Background(), handle)
	if err != nil {
		return handle
	}
	return token
}

// TelemetryService 系统遥测与网络拨测领域服务接口 (Station 18)
type TelemetryService interface {
	GetSystemInfo(ctx context.Context) map[string]interface{}
	GetQueueInfo(ctx context.Context) (map[string]interface{}, error)
	GetNodeRuleStatus(ctx context.Context, owner uint, groupID uint) (*RuleSyncStatus, error)
	SetNodeWeight(ctx context.Context, owner uint, handle string, weight int) error
	KickNode(ctx context.Context, user *model.User, handle string) error
	ClearOfflineProbes(ctx context.Context, user *model.User, handle string) (int, error)
	ResolveNodeToken(ctx context.Context, handle string) (string, error)
}

type telemetryService struct{}

var DefaultTelemetryService TelemetryService = &telemetryService{}

// parseNodeHandle 解析 "node-<gid>" 或 "node-<gid>-<instanceID>" 格式
func parseNodeHandle(handle string) (uint, string, bool) {
	if !strings.HasPrefix(handle, "node-") {
		return 0, "", false
	}
	rest := strings.TrimPrefix(handle, "node-")
	if rest == "" {
		return 0, "", false
	}
	idPart := rest
	instID := ""
	if idx := strings.IndexByte(rest, '-'); idx > 0 {
		idPart = rest[:idx]
		instID = rest[idx+1:]
		if instID == "" {
			return 0, "", false
		}
	}
	id, err := strconv.ParseUint(idPart, 10, 32)
	if err != nil {
		return 0, "", false
	}
	return uint(id), instID, true
}

func (s *telemetryService) GetSystemInfo(ctx context.Context) map[string]interface{} {
	return map[string]interface{}{
		"version":          "20261022-open",
		"release_version":  BuildVersion,
		"name":             "happyrelay",
		"auth_required":    true,
		"enable_functions": []string{"forward", "tunnel", "probe", "quic", "terminal", "redis"},
	}
}

// GetQueueInfo 分布式队列深度
func (s *telemetryService) GetQueueInfo(ctx context.Context) (map[string]interface{}, error) {
	if config.GlobalConfig.DisableQueue || cache.GlobalCache == nil {
		return map[string]interface{}{
			"disabled": true,
		}, nil
	}

	trafficLen, _ := cache.GlobalCache.LLen(ctx, "queue:traffic")
	forwardLen, _ := cache.GlobalCache.LLen(ctx, "queue:forward_status")

	return map[string]interface{}{
		"traffic":        trafficLen,
		"forward_status": forwardLen,
		"disabled":       false,
	}, nil
}

// GetNodeRuleStatus 获取节点转发规则同步与健康遥测状态
func (s *telemetryService) GetNodeRuleStatus(ctx context.Context, owner uint, groupID uint) (*RuleSyncStatus, error) {
	var group model.DeviceGroup
	if err := model.DB.WithContext(ctx).First(&group, groupID).Error; err != nil {
		return nil, errors.New("节点不存在")
	}
	if owner == 0 || group.UID != int64(owner) {
		return nil, errors.New("无权操作该节点")
	}
	status, ok := GlobalNodeManager.GetRuleSyncStatus(groupID)
	if !ok {
		return nil, errors.New("节点未连接")
	}
	status.MasterTraffic = MasterTrafficDiagnostics()
	return &status, nil
}

func ownedNodeKey(ctx context.Context, owner uint, handle string) (string, error) {
	if owner == 0 {
		return "", errors.New("missing node owner")
	}
	key, err := DefaultTelemetryService.ResolveNodeToken(ctx, handle)
	if err != nil {
		return "", err
	}
	token, _, _ := strings.Cut(key, "#")
	var group model.DeviceGroup
	if err := model.DB.WithContext(ctx).Where("token = ?", token).First(&group).Error; err != nil {
		return "", errors.New("节点不存在")
	}
	if group.UID != int64(owner) {
		return "", errors.New("无权操作该节点")
	}
	return key, nil
}

// ResolveNodeToken 将对外暴露的 handle (如 "node-1" 或 "node-1-<instanceID>") 解析为节点接入键 (Token 或 Token#InstanceID)
func (s *telemetryService) ResolveNodeToken(ctx context.Context, handle string) (string, error) {
	if !strings.HasPrefix(handle, "node-") {
		return handle, nil
	}
	id, instID, ok := parseNodeHandle(handle)
	if !ok {
		return "", errors.New("节点不存在")
	}
	var group model.DeviceGroup
	if err := model.DB.WithContext(ctx).Select("token").First(&group, id).Error; err != nil {
		return "", errors.New("节点不存在")
	}
	if instID != "" {
		return group.Token + "#" + instID, nil
	}
	return group.Token, nil
}

// SetNodeWeight 调整节点权重
func (s *telemetryService) SetNodeWeight(ctx context.Context, owner uint, handle string, weight int) error {
	key, err := ownedNodeKey(ctx, owner, handle)
	if err != nil {
		return err
	}
	if weight < 0 {
		weight = 0
	} else if weight > 10 {
		weight = 10
	}
	GlobalNodeManager.SetNodeWeight(key, weight)
	return nil
}

// KickNode 仅断开指定实例的控制连接，保留节点配置和离线记录。
func (s *telemetryService) KickNode(ctx context.Context, user *model.User, handle string) error {
	id, _, ok := parseNodeHandle(handle)
	if !ok || id == 0 {
		return ErrProbeChanged
	}
	groups, err := loadProbeGroups(ctx, user, id)
	if err != nil {
		return err
	}
	if len(groups) != 1 || !GlobalNodeManager.disconnectProbe(groups[0], handle, readOfflineSettings(ctx)) {
		return ErrProbeChanged
	}
	return nil
}

// ClearOfflineProbes 空 handle 表示清理探针页面全部离线实例。
func (s *telemetryService) ClearOfflineProbes(ctx context.Context, user *model.User, handle string) (int, error) {
	var groupID uint
	if handle != "" {
		id, _, ok := parseNodeHandle(handle)
		if !ok || id == 0 {
			return 0, ErrProbeChanged
		}
		groupID = id
	}
	groups, err := loadProbeGroups(ctx, user, groupID)
	if err != nil {
		return 0, err
	}
	return GlobalNodeManager.clearOfflineProbes(groups, handle, readOfflineSettings(ctx)), nil
}
