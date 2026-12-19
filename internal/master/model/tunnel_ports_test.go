package model

import "testing"

func TestForwardRuleNATPortPersistsAndClears(t *testing.T) {
	cfg := ParseForwardRuleConfig(`{"config":{"dest":["localhost:8080"],"tunnel_public_port":40000,"speed_limit":1000}}`)
	if cfg.TunnelPublicPort != 40000 {
		t.Fatal("nested NAT mapping was lost")
	}
	cfg.MergeWithMap(map[string]interface{}{"config": map[string]interface{}{"tunnel_public_port": float64(41000)}})
	reloaded := ParseForwardRuleConfig(cfg.ToJSON())
	if reloaded.TunnelPublicPort != 41000 || reloaded.SpeedLimit != 1000 || reloaded.Targets[0] != "localhost:8080" {
		t.Fatal("editing a port replaced unrelated configuration")
	}
	reloaded.MergeWithMap(map[string]interface{}{"config": map[string]interface{}{"tunnel_public_port": float64(0)}})
	cleared := ParseForwardRuleConfig(reloaded.ToJSON())
	if cleared.TunnelPublicPort != 0 || len(cleared.Targets) != 1 {
		t.Fatal("default port reset failed")
	}
}
