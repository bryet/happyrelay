package service

import (
	"context"
	"testing"

	"happyrelay/internal/master/model"
)

func TestForwardRuleLoopbackDestinations(t *testing.T) {
	for _, target := range []string{"127.0.0.1:8080", "localhost:8080", "LOCALHOST.:8080", "[::1]:8080", "[::ffff:127.0.0.1]:8080"} {
		if err := ValidateForwardDestination(target); err != nil {
			t.Errorf("valid local target rejected: %s: %v", target, err)
		}
		if err := ValidateForwardInput(map[string]interface{}{"dest": []interface{}{target}}, 0); err != nil {
			t.Errorf("local target rejected in rule input: %s: %v", target, err)
		}
	}
	for _, target := range []string{"127.0.0.1", "localhost:0", "[::1]:65536", "0.0.0.0:8080", "169.254.169.254:80", "224.0.0.1:8080"} {
		if err := ValidateForwardDestination(target); err == nil {
			t.Errorf("invalid destination accepted: %s", target)
		}
	}
}

func TestForwardRuleCreateAndEditLoopbackTarget(t *testing.T) {
	previous := model.DB
	db := setupForwardRuleTestDB(t)
	t.Cleanup(func() { model.DB = previous })
	user := &model.User{Username: "loopback-rule-user", Admin: true}
	entry := &model.DeviceGroup{Name: "entry", Type: model.DGTypeInbound, PortRange: "20000-20010", AccessMode: "shared"}
	exit := &model.DeviceGroup{Name: "exit", Type: model.DGTypeOutboundBySite, AccessMode: "shared"}
	for _, record := range []interface{}{user, entry, exit} {
		if err := db.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	exitID := int64(exit.ID)
	rule, err := DefaultForwardRuleService.CreateRule(context.Background(), user, int64(user.ID), 0, ForwardRuleSaveRequest{
		Name: "local service", DeviceGroupIn: int64(entry.ID), DeviceGroupOut: &exitID,
		Dest: []interface{}{"localhost:8080"},
	})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := DefaultForwardRuleService.UpdateRule(context.Background(), user, int(rule.ID), ForwardRuleSaveRequest{
		Dest: []interface{}{"[::1]:8081"},
	})
	if err != nil {
		t.Fatal(err)
	}
	parsed := updated.GetParsedConfig()
	if len(parsed.Targets) != 1 || parsed.Targets[0] != "[::1]:8081" || updated.ListenPort != rule.ListenPort {
		t.Fatal("editing local destination did not preserve the ingress listener")
	}
}
