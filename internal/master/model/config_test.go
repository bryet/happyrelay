package model

import (
	"testing"
)

func TestParseForwardRuleConfig_Flat(t *testing.T) {
	raw := `{"target_host":"1.2.3.4","target_port":8080,"protocol":"tcp","dest_policy":"round","dest":["1.2.3.4:8080","1.2.3.5:8080"]}`
	cfg := ParseForwardRuleConfig(raw)

	if cfg.TargetHost != "1.2.3.4" || cfg.TargetPort != 8080 {
		t.Fatalf("unexpected host/port: %s:%d", cfg.TargetHost, cfg.TargetPort)
	}
	if cfg.DestPolicy != "round" {
		t.Fatalf("unexpected dest_policy: %s", cfg.DestPolicy)
	}
	if len(cfg.Targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(cfg.Targets))
	}
}

func TestParseForwardRuleConfig_NestedLegacy(t *testing.T) {
	// 模拟老旧系统或前端反复序列化造成的多层嵌套
	raw := `{"name":"test","config":"{\"config\":{\"dest\":[\"192.168.0.107:8081\"],\"protocol\":\"all\",\"speed_limit\":50000000}}"}`
	cfg := ParseForwardRuleConfig(raw)

	if len(cfg.Targets) != 1 || cfg.Targets[0] != "192.168.0.107:8081" {
		t.Fatalf("unexpected targets: %+v", cfg.Targets)
	}
	if cfg.TargetHost != "192.168.0.107" || cfg.TargetPort != 8081 {
		t.Fatalf("unexpected extracted host/port: %s:%d", cfg.TargetHost, cfg.TargetPort)
	}
	if cfg.Protocol != "all" {
		t.Fatalf("unexpected protocol: %s", cfg.Protocol)
	}
	if cfg.SpeedLimit != 50000000 {
		t.Fatalf("unexpected speed_limit: %d", cfg.SpeedLimit)
	}
}

func TestForwardRuleConfig_MergeWithMap(t *testing.T) {
	cfg := ParseForwardRuleConfig(`{"dest":["10.0.0.1:80"]}`)
	req := map[string]interface{}{
		"dest_policy": "least_load",
		"speed_limit": float64(100000000),
		"dest":        []interface{}{"10.0.0.2:8080"},
	}
	cfg.MergeWithMap(req)

	if cfg.DestPolicy != "least_load" {
		t.Fatalf("unexpected dest_policy: %s", cfg.DestPolicy)
	}
	if cfg.SpeedLimit != 100000000 {
		t.Fatalf("unexpected speed_limit: %d", cfg.SpeedLimit)
	}
	if len(cfg.Targets) != 1 || cfg.Targets[0] != "10.0.0.2:8080" {
		t.Fatalf("unexpected targets: %+v", cfg.Targets)
	}
	if cfg.TargetHost != "10.0.0.2" || cfg.TargetPort != 8080 {
		t.Fatalf("unexpected host/port: %s:%d", cfg.TargetHost, cfg.TargetPort)
	}
}

func TestNestedLimitClearPreservesUnmentionedRouting(t *testing.T) {
	for _, nested := range []interface{}{
		`{"speed_limit":0,"ip_limit":0,"connection_limit":0}`,
		map[string]interface{}{"speed_limit": float64(0), "ip_limit": float64(0), "connection_limit": float64(0)},
	} {
		cfg := ParseForwardRuleConfig(`{"dest":["127.0.0.1:1234"],"protocol":"all","dest_policy":"round","speed_limit":12500,"ip_limit":1,"connection_limit":2}`)
		cfg.MergeWithMap(map[string]interface{}{"config": nested})
		if cfg.SpeedLimit != 0 || cfg.IPLimit != 0 || cfg.ConnectionLimit != 0 {
			t.Fatal("explicit zero did not clear limits")
		}
		if cfg.Protocol != "all" || cfg.DestPolicy != "round" || cfg.Targets[0] != "127.0.0.1:1234" {
			t.Fatal("limits-only update changed routing")
		}
		decoded := ParseForwardRuleConfig(cfg.ToJSON())
		if decoded.SpeedLimit != 0 || decoded.Protocol != "all" {
			t.Fatal("cleared policy did not survive serialization")
		}
	}
}

func TestDeviceGroup_TypeHelpersAndConfig(t *testing.T) {
	dgIn := &DeviceGroup{Type: "in", AccessMode: "shared"}
	if !dgIn.IsInbound() || dgIn.FullType() != DGTypeFullInbound {
		t.Fatalf("expected inbound dg, got %s", dgIn.FullType())
	}

	dgUser := &DeviceGroup{Type: "DeviceGroupType_OutboundByUser", AccessMode: "shared"}
	if !dgUser.IsSingleTunnel() || dgUser.NormalizedType() != DGTypeOutboundByUser {
		t.Fatalf("expected single tunnel dg")
	}

	dgOut := &DeviceGroup{Type: DGTypeFullOutboundBySite, Config: `{"protocol":"quic"}`, AccessMode: "shared"}
	if !dgOut.IsOutbound() || dgOut.GetParsedConfig().Protocol != "quic" {
		t.Fatal("tunnel egress configuration was not preserved")
	}
}

func TestDeviceGroupRejectsUnsupportedTypesAndConfiguration(t *testing.T) {
	for _, kind := range []string{"chain", "agent", "DeviceGroupType_ChainOutbound", "DeviceGroupType_AgentOnly", "unknown"} {
		group := DeviceGroup{Type: kind, UID: 1}
		if group.ValidateConfiguration() == nil || group.IsInbound() || group.IsOutbound() || group.FullType() != "" {
			t.Fatalf("unsupported type accepted: %s", kind)
		}
	}
	for _, kind := range []string{DGTypeInbound, DGTypeOutboundBySite, DGTypeOutboundByUser, DGTypeFullInbound, DGTypeFullOutboundBySite, DGTypeFullOutboundByUser} {
		group := DeviceGroup{Type: kind, Config: `{"protocol":"tls_simple"}`}
		if err := group.ValidateConfiguration(); err != nil {
			t.Fatal(kind, err)
		}
		group.Config = `{"chain":[]}`
		if group.ValidateConfiguration() == nil {
			t.Fatal("retired configuration accepted")
		}
	}
}
