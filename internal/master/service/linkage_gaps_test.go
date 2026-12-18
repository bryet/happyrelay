package service

import (
	"context"
	"testing"
	"time"

	"hyperrelay/internal/master/model"
	"hyperrelay/pkg/tunnel"
)

func TestLinkage_BatchCreateExceedsMaxRules(t *testing.T) {
	db := setupP0P1TestDB(t)
	ctx := context.Background()

	user := model.User{ID: 101, Username: "batch-limit-u", MaxRules: 2}
	db.Create(&user)
	dgIn := model.DeviceGroup{ID: 10, Name: "in", Type: model.DGTypeInbound, Token: "tok-in-10", PortRange: "20000-20050", Config: `{"direct_policy":1}`, AccessMode: "shared"}
	db.Create(&dgIn)

	// Create 1 existing rule (1/2)
	_, err := DefaultForwardRuleService.CreateRule(ctx, &user, int64(user.ID), 0, ForwardRuleSaveRequest{
		Name:          "r1",
		DeviceGroupIn: int64(dgIn.ID),
		ListenPort:    20001,
		Config:        `{"dest":["1.1.1.1:80"],"protocol":"tcp"}`,
	})
	if err != nil {
		t.Fatalf("first rule failed: %v", err)
	}

	// BatchCreate 2 more rules when at 1/2 -> creates 1 and rejects 1, never exceeding max_rules(2)!
	created, rejected, err := DefaultForwardRuleService.BatchCreateRules(ctx, &user, int64(user.ID), 0, BatchCreateRequest{
		DeviceGroupIn: int64(dgIn.ID),
		Content:       "r2,1.1.1.1:81\nr3,1.1.1.1:82",
	})
	if err != nil {
		t.Fatalf("unexpected error during partial quota batch create: %v", err)
	}
	if created != 1 || rejected != 1 {
		t.Fatalf("expected created=1 rejected=1 at max_rules=2 boundary, got created=%d rejected=%d", created, rejected)
	}

	var count int64
	db.Model(&model.ForwardRule{}).Where("uid = ?", user.ID).Count(&count)
	if count != 2 {
		t.Fatalf("expected strictly 2 rules at max_rules=2, got %d", count)
	}

	// BatchCreate again when already at 2/2 -> rejected upfront with quota error!
	created2, _, err := DefaultForwardRuleService.BatchCreateRules(ctx, &user, int64(user.ID), 0, BatchCreateRequest{
		DeviceGroupIn: int64(dgIn.ID),
		Content:       "r4,1.1.1.1:83",
	})
	if err == nil || created2 != 0 {
		t.Fatalf("expected full-quota BatchCreateRules to fail upfront, got created=%d err=%v", created2, err)
	}
}

func TestLinkage_IdentityAndBanRevokeIngressAndEgressGrant(t *testing.T) {
	now := time.Unix(1750000000, 0)
	inPub := tunnel.NewIdentity().PublicKey()
	outPub := tunnel.NewIdentity().PublicKey()
	nodes := map[string]routeNode{
		"in":  {Online: true, LastSeen: now, SecurityVersion: 1, TunnelPublicKey: inPub},
		"out": {Online: true, LastSeen: now, SecurityVersion: 1, TunnelPublicKey: outPub, BootID: "out-1"},
	}
	groups := []model.DeviceGroup{model.DeviceGroup{ID: 10, Type: model.DGTypeInbound, Token: "in", AccessMode: "shared"}, model.DeviceGroup{ID: 20, Type: model.DGTypeOutboundBySite, Token: "out", ConnectHost: "198.51.100.20:28888", AccessMode: "shared"}}
	rules := []model.ForwardRule{
		{ID: 1, UID: 1, DeviceGroupIn: 10, DeviceGroupOut: 20, ListenPort: 25001, Config: `{"targets":["1.1.1.1:443"]}`},
	}

	// 1. Healthy user (non-expired, quota remaining) -> active ingress & authorized egress grant.
	healthyUser := []model.User{model.User{ID: 1}}
	inHealthy := indexPlanSnapshot(rules, groups, healthyUser)
	p, err := compileRulePlan(inHealthy, 10, nodes, now, now)
	if err != nil || len(p.rules) != 1 || p.rules[0].Paused {
		t.Fatalf("expected healthy rule active, err=%v rules=%+v", err, p.rules)
	}
	if grants := compileTunnelPolicy(inHealthy, inHealthy.groups[20], nodes, now, now).Grants; len(grants) != 1 {
		t.Fatalf("expected 1 egress grant for healthy user, got %d", len(grants))
	}

	// 3. Banned user (even with plenty of quota & expiry) -> ingress paused AND egress grant revoked!
	bannedUser := []model.User{model.User{ID: 1, Banned: true}}
	inBan := indexPlanSnapshot(rules, groups, bannedUser)
	pBan, err := compileRulePlan(inBan, 10, nodes, now, now)
	if err != nil || len(pBan.rules) != 1 || !pBan.rules[0].Paused {
		t.Fatalf("expected banned user rule paused, err=%v rules=%+v", err, pBan.rules)
	}
	if grants := compileTunnelPolicy(inBan, inBan.groups[20], nodes, now, now).Grants; len(grants) != 0 {
		t.Fatalf("expected 0 egress grants for banned user, got %d", len(grants))
	}
}

func TestLinkage_ConnectHostUpdateRecompilesTunnelAddr(t *testing.T) {
	now := time.Unix(1750000000, 0)
	inPub := tunnel.NewIdentity().PublicKey()
	outPub := tunnel.NewIdentity().PublicKey()
	nodes := map[string]routeNode{
		"in":  {Online: true, LastSeen: now, SecurityVersion: 1, TunnelPublicKey: inPub},
		"out": {Online: true, LastSeen: now, SecurityVersion: 1, TunnelPublicKey: outPub, BootID: "out-1"},
	}
	rules := []model.ForwardRule{
		{ID: 1, UID: 1, DeviceGroupIn: 10, DeviceGroupOut: 20, ListenPort: 25001, Config: `{"targets":["1.1.1.1:443"]}`},
	}
	users := []model.User{model.User{ID: 1}}

	gBefore := []model.DeviceGroup{model.DeviceGroup{ID: 10, Type: model.DGTypeInbound, Token: "in", AccessMode: "shared"}, model.DeviceGroup{ID: 20, Type: model.DGTypeOutboundBySite, Token: "out", ConnectHost: "198.51.100.20:28888", AccessMode: "shared"}}
	p1, err := compileRulePlan(indexPlanSnapshot(rules, gBefore, users), 10, nodes, now, now)
	if err != nil || p1.rules[0].TunnelAddr != "198.51.100.20:28888" {
		t.Fatalf("unexpected initial TunnelAddr: %+v err=%v", p1.rules, err)
	}

	gAfter := []model.DeviceGroup{model.DeviceGroup{ID: 10, Type: model.DGTypeInbound, Token: "in", AccessMode: "shared"}, model.DeviceGroup{ID: 20, Type: model.DGTypeOutboundBySite, Token: "out", ConnectHost: "203.0.113.99:29999", AccessMode: "shared"}}
	p2, err := compileRulePlan(indexPlanSnapshot(rules, gAfter, users), 10, nodes, now, now)
	if err != nil || p2.rules[0].TunnelAddr != "203.0.113.99:29999" {
		t.Fatalf("expected TunnelAddr to update on connect_host change, got: %+v err=%v", p2.rules, err)
	}
}
