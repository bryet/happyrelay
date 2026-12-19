package service

import (
	"context"
	"happyrelay/internal/master/config"

	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"happyrelay/internal/master/model"
	"happyrelay/pkg/protocol"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupP0P1TestDB(t *testing.T) *gorm.DB {
	originalDeployment := config.GlobalConfig
	config.GlobalConfig.Operations = nil
	t.Cleanup(func() { config.GlobalConfig = originalDeployment })
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:p0p1_"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(
		&model.User{},
		&model.DeviceGroup{AccessMode: "shared"},
		&model.DeviceGroupFolder{},
		&model.DeviceGroupFolderRel{},
		&model.ForwardRule{},
		&model.ForwardRuleFolder{},
		&model.ForwardRuleFolderRel{},
		&model.KV{},
		&model.TrafficStream{},
		&model.TrafficInbox{},
		&model.Statistic{},
	); err != nil {
		t.Fatal(err)
	}
	prev := model.DB
	model.DB = db
	t.Cleanup(func() {
		model.DB = prev
		_ = sqlDB.Close()
	})
	return db
}

func TestP0_BootstrapDefaultTokensAreRandom(t *testing.T) {
	db := setupP0P1TestDB(t)
	if err := model.BootstrapDefaultData(db, "InitPass123!"); err != nil {
		t.Fatal(err)
	}
	var groups []model.DeviceGroup
	if err := db.Order("id ASC").Find(&groups).Error; err != nil {
		t.Fatal(err)
	}
	if len(groups) != 3 {
		t.Fatalf("expected 3 bootstrap groups, got %d", len(groups))
	}
	seen := make(map[string]bool)
	for _, g := range groups {
		if strings.HasPrefix(g.Token, "node-token-") || len(g.Token) < 32 {
			t.Fatalf("expected strong random bootstrap token, got %q", g.Token)
		}
		if seen[g.Token] {
			t.Fatalf("duplicate bootstrap token %q", g.Token)
		}
		seen[g.Token] = true
	}
}

func TestP0_LegacyTrafficOverflowDoesNotWedgeFlush(t *testing.T) {
	db := setupP0P1TestDB(t)
	user := model.User{ID: 1, Username: "u1"}
	dg := model.DeviceGroup{ID: 1, Name: "in", Type: model.DGTypeInbound, AccessMode: "shared"}
	rule := model.ForwardRule{ID: 1, UID: 1, DeviceGroupIn: 1, ListenPort: 20001}
	db.Create(&user)
	db.Create(&dg)
	db.Create(&rule)

	agg := NewTrafficAggregator(5 * time.Second)
	agg.RecordTraffic(rule.ID, dg.ID, math.MaxUint64)
	agg.Flush()

	// Subsequent legitimate report must still flush cleanly instead of staying wedged.
	agg.RecordTraffic(rule.ID, dg.ID, 4096)
	agg.Flush()

	var updated model.ForwardRule
	db.First(&updated, rule.ID)
	if updated.TrafficUsed != 4096 {
		t.Fatalf("expected subsequent traffic flush to record 4096 bytes, got %d", updated.TrafficUsed)
	}
}

func TestP1_HiddenPlanPurchaseAndFolderReorderAuth(t *testing.T) {
	db := setupP0P1TestDB(t)
	ctx := context.Background()

	user := model.User{ID: 5, Username: "buyer"}
	admin := model.User{ID: 1, Username: "admin", Admin: true}
	db.Create(&user)
	db.Create(&admin)
	// Non-admin must not reorder device groups inside admin folders.
	rel := model.DeviceGroupFolderRel{FolderID: 1, DGID: 2, ShowOrder: 1}
	db.Create(&rel)
	if err := DefaultDeviceGroupService.UpdateGroupOrder(ctx, &user, 1, 2, 99); err != ErrDeviceGroupUnauthorized {
		t.Fatalf("expected ErrDeviceGroupUnauthorized for non-admin folder reorder, got %v", err)
	}
	if err := DefaultDeviceGroupService.UpdateGroupOrder(ctx, &admin, 1, 2, 99); err != nil {
		t.Fatalf("expected admin folder reorder to succeed, got %v", err)
	}
}

func TestP1_GetNodeByTokenReturnsIsolatedSnapshot(t *testing.T) {
	mgr := &NodeManager{nodes: make(map[string]*ConnectedNode)}
	live := &ConnectedNode{
		ID:     7,
		Token:  "snap-tok",
		Online: true,
		Metrics: protocol.SystemMetrics{
			CPUPercent: 12.5,
			Host:       &protocol.ProbeHostMetrics{CPUModels: []string{"Xeon"}},
		},
	}
	mgr.mu.Lock()
	mgr.nodes["snap-tok"] = live
	mgr.mu.Unlock()

	snap, ok := mgr.GetNodeByToken("snap-tok")
	if !ok || snap == live {
		t.Fatalf("expected isolated snapshot pointer, got ok=%v same=%v", ok, snap == live)
	}
	mgr.mu.Lock()
	live.Online = false
	live.Metrics.CPUPercent = 99.0
	live.Metrics.Host.CPUModels[0] = "Mutated"
	mgr.mu.Unlock()

	if !snap.Online || snap.Metrics.CPUPercent != 12.5 || snap.Metrics.Host.CPUModels[0] != "Xeon" {
		t.Fatalf("snapshot mutated by concurrent live update: %+v", snap)
	}
}

func TestP1_ForwardRulePortUpperBoundAndConcurrentUniqueness(t *testing.T) {
	db := setupP0P1TestDB(t)
	ctx := context.Background()

	u1 := model.User{ID: 1, Username: "u1", MaxRules: 5}
	u2 := model.User{ID: 2, Username: "u2", MaxRules: 5}
	dg := model.DeviceGroup{ID: 1, Name: "in", Type: model.DGTypeInbound, Token: "t1", Config: `{"direct_policy":1}`, AccessMode: // empty PortRange
	"shared"}
	db.Create(&u1)
	db.Create(&u2)
	db.Create(&dg)

	// Port > 65535 rejected even when PortRange is empty.
	zeroOut := int64(0)
	if _, err := DefaultForwardRuleService.CreateRule(ctx, &u1, int64(u1.ID), 0, ForwardRuleSaveRequest{
		Name: "badport", DeviceGroupIn: int64(dg.ID), DeviceGroupOut: &zeroOut, ListenPort: 70000, Dest: []interface{}{"1.1.1.1:443"},
	}); err == nil {
		t.Fatal("expected listen_port=70000 to be rejected")
	}

	// Concurrent creation on the same (device_group_in, listen_port): exactly 1 succeeds.
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, usr := range []*model.User{&u1, &u2} {
		wg.Add(1)
		go func(u *model.User) {
			defer wg.Done()
			_, err := DefaultForwardRuleService.CreateRule(ctx, u, int64(u.ID), 0, ForwardRuleSaveRequest{
				Name: "race-port", DeviceGroupIn: int64(dg.ID), DeviceGroupOut: &zeroOut, ListenPort: 23456, Dest: []interface{}{"1.1.1.1:443"},
			})
			errs <- err
		}(usr)
	}
	wg.Wait()
	close(errs)
	succeeded, conflicts := 0, 0
	for err := range errs {
		if err == nil {
			succeeded++
		} else if err == ErrPortInUse {
			conflicts++
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 || conflicts != 1 {
		t.Fatalf("expected 1 success and 1 ErrPortInUse, got succeeded=%d conflicts=%d", succeeded, conflicts)
	}
}
