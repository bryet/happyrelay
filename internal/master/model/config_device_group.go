package model

import (
	"encoding/json"
	"errors"
	"strings"
)

// 设备组类型常量定义
const (
	DGTypeInbound        = "in"
	DGTypeOutboundBySite = "out"
	DGTypeOutboundByUser = "tunnel"

	DGTypeFullInbound        = "DeviceGroupType_Inbound"
	DGTypeFullOutboundBySite = "DeviceGroupType_OutboundBySite"
	DGTypeFullOutboundByUser = "DeviceGroupType_OutboundByUser"
)

// DeviceGroupConfig 设备组标准化扩展配置
type DeviceGroupConfig struct {
	UDPSmartBind    bool     `json:"udp_smart_bind,omitempty"`
	Protocol        string   `json:"protocol,omitempty"`        // 隧道传输协议: "quic", "smux", "tls_simple"
	DirectPolicy    int      `json:"direct_policy"`             // 0: 禁止直转(必选出口), 1: 允许直转, 2: 强制直转(禁止出口)
	DirectPolicySet bool     `json:"-"`                         // 区分显式禁止直出和没有该配置的历史设备
	OutboundType    string   `json:"outbound_type,omitempty"`   // "direct", "socks5", "shadowsocks", "trojan", "http"
	OutboundConfig  string   `json:"outbound_config,omitempty"` // 出站代理链接 URL
	ServerIPs       []string `json:"server_ips,omitempty"`      // 节点额外分配 IP 列表
	Features        []string `json:"features,omitempty"`        // 节点特性列表
}

// FullType 获取设备组完整枚举类型字符串 (如 DeviceGroupType_Inbound)
func (dg *DeviceGroup) FullType() string {
	if dg == nil {
		return DGTypeFullInbound
	}
	switch dg.Type {
	case "in", "inbound", "inbound_by_site", DGTypeFullInbound:
		return DGTypeFullInbound
	case "out", "outbound", "outbound_by_site", DGTypeFullOutboundBySite:
		return DGTypeFullOutboundBySite
	case "tunnel", "user", "outbound_by_user", DGTypeFullOutboundByUser:
		return DGTypeFullOutboundByUser
	case "":
		if dg.UID > 0 {
			return DGTypeFullOutboundByUser
		}
		return DGTypeFullInbound
	default:
		return ""
	}
}

// NormalizedType 获取节点标准类型字符串 ("in", "out", "tunnel")，不支持的类型返回空字符串。
func (dg *DeviceGroup) NormalizedType() string {
	if dg == nil {
		return DGTypeInbound
	}
	switch dg.Type {
	case "in", "inbound", "inbound_by_site", DGTypeFullInbound:
		return DGTypeInbound
	case "out", "outbound", "outbound_by_site", DGTypeFullOutboundBySite:
		return DGTypeOutboundBySite
	case "tunnel", "user", "outbound_by_user", DGTypeFullOutboundByUser:
		return DGTypeOutboundByUser
	case "":
		if dg.UID > 0 {
			return DGTypeOutboundByUser
		}
		return DGTypeInbound
	default:
		return ""
	}
}

// IsInbound 判断是否为入口节点
func (dg *DeviceGroup) IsInbound() bool {
	return dg != nil && dg.NormalizedType() == DGTypeInbound
}

// IsOutbound 判断是否为隧道出口或单端隧道节点
func (dg *DeviceGroup) IsOutbound() bool {
	if dg == nil {
		return false
	}
	t := dg.NormalizedType()
	return t == DGTypeOutboundBySite || t == DGTypeOutboundByUser
}

// IsSingleTunnel 判断是否为用户单端隧道出口
func (dg *DeviceGroup) IsSingleTunnel() bool {
	return dg != nil && dg.NormalizedType() == DGTypeOutboundByUser
}

// ValidateConfiguration rejects unsupported node types and retired configuration fields.
func (dg *DeviceGroup) ValidateConfiguration() error {
	if dg == nil || dg.NormalizedType() == "" {
		return errors.New("节点类型仅支持隧道入口、隧道出口和单端隧道")
	}
	if strings.TrimSpace(dg.Config) == "" {
		return nil
	}
	var config map[string]json.RawMessage
	if json.Unmarshal([]byte(dg.Config), &config) != nil || config == nil {
		return errors.New("配置必须是 JSON 对象")
	}
	if _, exists := config["chain"]; exists {
		return errors.New("不支持的节点配置字段: chain")
	}
	return nil
}

// GetParsedConfig 解析当前设备组的 Config 字段并返回标准化配置
func (dg *DeviceGroup) GetParsedConfig() *DeviceGroupConfig {
	if dg == nil {
		return &DeviceGroupConfig{}
	}
	cfg := ParseDeviceGroupConfig(dg.Config)
	if cfg.Protocol == "" {
		if dg.IsSingleTunnel() || dg.NormalizedType() == DGTypeOutboundBySite {
			cfg.Protocol = "tls_simple"
		}
	}
	return cfg
}

// ParseDeviceGroupConfig 从原始 JSON 字符串中解析出标准 DeviceGroupConfig
func ParseDeviceGroupConfig(raw string) *DeviceGroupConfig {
	cfg := &DeviceGroupConfig{}
	if strings.TrimSpace(raw) == "" {
		return cfg
	}

	var m map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return cfg
	}

	if p, ok := m["protocol"].(string); ok && p != "" {
		cfg.Protocol = p
	}
	if dp, ok := m["direct_policy"].(float64); ok {
		cfg.DirectPolicy = int(dp)
		cfg.DirectPolicySet = true
	}
	cfg.UDPSmartBind, _ = m["udp_smart_bind"].(bool)
	if ot, ok := m["outbound_type"].(string); ok && ot != "" {
		cfg.OutboundType = ot
	}
	if oc, ok := m["outbound_config"].(string); ok && oc != "" {
		cfg.OutboundConfig = oc
	}

	// 解析 server_ips
	if sIPs, ok := m["server_ips"].([]interface{}); ok {
		for _, ip := range sIPs {
			if s, ok := ip.(string); ok && s != "" {
				cfg.ServerIPs = append(cfg.ServerIPs, s)
			}
		}
	}

	// 解析 features
	if feats, ok := m["features"].([]interface{}); ok {
		for _, f := range feats {
			if s, ok := f.(string); ok && s != "" {
				cfg.Features = append(cfg.Features, s)
			}
		}
	}

	return cfg
}

// ToJSON 将 DeviceGroupConfig 序列化为标准 JSON 字符串
func (c *DeviceGroupConfig) ToJSON() string {
	b, err := json.Marshal(c)
	if err != nil {
		return "{}"
	}
	return string(b)
}
