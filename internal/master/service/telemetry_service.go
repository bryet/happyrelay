package service

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"hyperrelay/internal/master/config"
	"hyperrelay/internal/master/model"
	"hyperrelay/pkg/cache"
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
	GetNodeRuleStatus(ctx context.Context, groupID uint) (*RuleSyncStatus, error)
	SetNodeWeight(ctx context.Context, handle string, weight int) error
	KickNode(ctx context.Context, handle string) error
	KickOfflineNodes(ctx context.Context) error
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
	allowRegister := false
	if siteInfo, err := DefaultConfigService.GetSiteInfo(ctx); err == nil {
		allowRegister = siteInfo.AllowRegister
	}

	return map[string]interface{}{
		"version":          "20261022-open",
		"release_version":  BuildVersion,
		"name":             "HyperRelay",
		"auth_required":    true,
		"allow_register":   allowRegister,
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
func (s *telemetryService) GetNodeRuleStatus(ctx context.Context, groupID uint) (*RuleSyncStatus, error) {
	status, ok := GlobalNodeManager.GetRuleSyncStatus(groupID)
	if !ok {
		return nil, errors.New("节点未连接")
	}
	status.MasterTraffic = MasterTrafficDiagnostics()
	return &status, nil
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
func (s *telemetryService) SetNodeWeight(ctx context.Context, handle string, weight int) error {
	key, err := s.ResolveNodeToken(ctx, handle)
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

// KickNode 断开/清理指定节点
func (s *telemetryService) KickNode(ctx context.Context, rawHandle string) error {
	key, err := s.ResolveNodeToken(ctx, rawHandle)
	if err != nil {
		return err
	}
	kicked := GlobalNodeManager.KickNode(key)

	// 若设备组已无在线节点，或前端发起了删除离线机器操作，在数据库层面将其从探针隐藏或清理
	if id, instID, ok := parseNodeHandle(rawHandle); ok {
		var group model.DeviceGroup
		if model.DB.WithContext(ctx).First(&group, id).Error == nil {
			// 多节点场景下仅踢掉其中某台在线实例时，若组内仍有其他在线实例则不隐藏设备组
			if instID != "" && kicked && GlobalNodeManager.IsNodeOnline(group.Token) {
				return nil
			}
			if !kicked || !GlobalNodeManager.IsNodeOnline(group.Token) {
				var ruleCount int64
				model.DB.WithContext(ctx).Model(&model.ForwardRule{}).
					Where("device_group_in = ? OR device_group_out = ?", group.ID, group.ID).
					Count(&ruleCount)
				if ruleCount == 0 && (group.Type == "single" || group.UID > 0) {
					model.DB.WithContext(ctx).Delete(&group)
				} else {
					model.DB.WithContext(ctx).Model(&group).Update("hide_status", 1)
				}
			}
		}
	}
	return nil
}

// KickOfflineNodes 批量清理所有离线节点
func (s *telemetryService) KickOfflineNodes(ctx context.Context) error {
	GlobalNodeManager.KickOfflineNodes()

	// 遍历所有未隐藏的设备组，若离线且无规则引用，从探针隐藏或清理
	var dgs []model.DeviceGroup
	if model.DB.WithContext(ctx).Where("hide_status = 0").Find(&dgs).Error == nil {
		for _, dg := range dgs {
			if !GlobalNodeManager.IsNodeOnline(dg.Token) {
				var ruleCount int64
				model.DB.WithContext(ctx).Model(&model.ForwardRule{}).
					Where("device_group_in = ? OR device_group_out = ?", dg.ID, dg.ID).
					Count(&ruleCount)
				if ruleCount == 0 && (dg.Type == "single" || dg.UID > 0) {
					model.DB.WithContext(ctx).Delete(&dg)
				} else {
					model.DB.WithContext(ctx).Model(&dg).Update("hide_status", 1)
				}
			}
		}
	}
	return nil
}
