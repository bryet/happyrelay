package service

import (
	"context"
	"reflect"
	"testing"
	"time"

	"happyrelay/internal/master/model"
	"happyrelay/pkg/tunnel"
)

func TestForwardRuleNATPortSaveAndValidation(t *testing.T) {
	previous := model.DB
	db := setupForwardRuleTestDB(t)
	t.Cleanup(func() { model.DB = previous })
	user := &model.User{Username: "ports-user", Admin: true}
	entry := &model.DeviceGroup{Name: "entry", Type: "in", AccessMode: "shared", PortRange: "20000-20010"}
	exit := &model.DeviceGroup{Name: "exit", Type: "out", AccessMode: "shared"}
	for _, row := range []interface{}{user, entry, exit} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	exitID := int64(exit.ID)
	rule, err := DefaultForwardRuleService.CreateRule(context.Background(), user, int64(user.ID), 0, ForwardRuleSaveRequest{
		Name: "NAT", DeviceGroupIn: int64(entry.ID), DeviceGroupOut: &exitID, Dest: []interface{}{"localhost:8080"},
		Config: map[string]interface{}{"tunnel_public_port": float64(40000)},
	})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := DefaultForwardRuleService.UpdateRule(context.Background(), user, int(rule.ID), ForwardRuleSaveRequest{
		Config: map[string]interface{}{"tunnel_public_port": float64(41000)},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := updated.GetParsedConfig()
	if cfg.TunnelPublicPort != 41000 || cfg.Targets[0] != "localhost:8080" || updated.ListenPort != rule.ListenPort {
		t.Fatal("saved tunnel ports or unrelated rule fields are incorrect")
	}
	for _, value := range []interface{}{float64(-1), float64(65536), float64(1.5), "30000"} {
		if err := ValidateForwardInput(map[string]interface{}{"config": map[string]interface{}{"tunnel_public_port": value}}, 0); err == nil {
			t.Fatalf("invalid NAT mapping accepted: %v", value)
		}
	}
}

func TestNATMappingChangesIngressOnly(t *testing.T) {
	now := time.Now()
	rules := []model.ForwardRule{
		{ID: 1, UID: 1, ListenPort: 20000, DeviceGroupIn: 10, DeviceGroupOut: 20, Config: `{"dest":["localhost:8080"],"tunnel_public_port":40000}`},
		{ID: 2, UID: 1, ListenPort: 20001, DeviceGroupIn: 10, DeviceGroupOut: 20, Config: `{"dest":["localhost:8081"]}`},
	}
	groups := []model.DeviceGroup{
		{ID: 10, Type: "in", Token: "in", AccessMode: "shared", PortRange: "20000-20010"},
		{ID: 20, Type: "out", Token: "out", AccessMode: "shared", ConnectHost: "203.0.113.20:28888"},
	}
	input := indexPlanSnapshot(rules, groups, []model.User{{ID: 1, Admin: true}})
	nodes := map[string]routeNode{
		"in":  {Online: true, LastSeen: now, BootID: "in-boot", SecurityVersion: 1, TunnelPublicKey: tunnel.NewIdentity().PublicKey()},
		"out": {Online: true, LastSeen: now, BootID: "out-boot", TunnelPort: 28888, SecurityVersion: 1, TunnelPublicKey: tunnel.NewIdentity().PublicKey()},
	}
	ingress, err := compileRulePlan(input, 10, nodes, now.Add(-time.Minute), now)
	if err != nil || len(ingress.rules) != 2 {
		t.Fatalf("ingress compile failed: %v", err)
	}
	for i, want := range []string{"203.0.113.20:40000", "203.0.113.20:28888"} {
		item := ingress.rules[i]
		if item.TunnelAddr != want || len(item.TunnelBackends) != 1 || item.TunnelBackends[0].Addr != want || item.RouteError != "" {
			t.Fatalf("incorrect public NAT endpoint: %+v", item)
		}
	}
	egress, err := compileRulePlan(input, 20, nodes, now.Add(-time.Minute), now)
	if err != nil || len(egress.tunnel.Grants) != 2 {
		t.Fatalf("egress grants mismatch: %+v: %v", egress, err)
	}
	previous := egress.tunnel
	rules[0].Config = `{"dest":["localhost:8080"],"tunnel_public_port":41000}`
	input = indexPlanSnapshot(rules, groups, []model.User{{ID: 1, Admin: true}})
	egress, err = compileRulePlan(input, 20, nodes, now.Add(-time.Minute), now)
	if err != nil || !reflect.DeepEqual(previous, egress.tunnel) || nodes["out"].TunnelPort != 28888 {
		t.Fatal("changing the public mapping changed the egress plan or listener")
	}
	rules[0].Config = `{"dest":["localhost:8080"],"tunnel_public_port":0}`
	input = indexPlanSnapshot(rules, groups, []model.User{{ID: 1, Admin: true}})
	ingress, err = compileRulePlan(input, 10, nodes, now.Add(-time.Minute), now)
	if err != nil || ingress.rules[0].TunnelAddr != "203.0.113.20:28888" {
		t.Fatal("clearing NAT mapping did not restore the original tunnel endpoint")
	}
	groups[1].ConnectHost = "203.0.113.20:45678"
	input = indexPlanSnapshot(rules, groups, []model.User{{ID: 1, Admin: true}})
	ingress, err = compileRulePlan(input, 10, nodes, now.Add(-time.Minute), now)
	if err != nil || ingress.rules[0].TunnelAddr != "203.0.113.20:45678" {
		t.Fatal("an empty NAT override replaced the existing configured connection port")
	}
}
