package model

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/gorm"
	"happyrelay/pkg/protocol"
)

func planAdmissionDB(t *testing.T) *gorm.DB {
	t.Helper()
	previous := DB
	db, err := InitDB(filepath.Join(t.TempDir(), "admission.db"), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { DB = previous; p, _ := db.DB(); _ = p.Close() })
	if err := db.AutoMigrate(&User{}, &DeviceGroup{AccessMode: "shared"}, &ForwardRule{}); err != nil {
		t.Fatal(err)
	}
	if err := InstallPlanAdmission(db); err != nil {
		t.Fatal(err)
	}
	for _, row := range []any{&User{ID: 1, Username: "admission"}, &DeviceGroup{ID: 10, Type: "in", AccessMode: "shared"}, &DeviceGroup{ID: 20, Type: "out", AccessMode: "shared"}, &DeviceGroup{ID: 30, Type: "out", AccessMode: "shared"}, &ForwardRule{ID: 1, UID: 1, DeviceGroupIn: 10, DeviceGroupOut: 20, ListenPort: 19181, Paused: true, Config: `{"dest":["127.0.0.1:53"]}`}} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestPlanAdmissionSaveAndBulkRollback(t *testing.T) {
	db := planAdmissionDB(t)
	var before ForwardRule
	if err := db.First(&before, 1).Error; err != nil {
		t.Fatal(err)
	}
	for _, changes := range []map[string]interface{}{
		{"config": strings.Repeat("x", protocol.MaxConfigBytes+1)},
		{"name": strings.Repeat("超", protocol.MaxConfigNameBytes)},
		{"config": (&ForwardRuleConfig{Targets: make([]string, protocol.MaxRuleTargets+1)}).ToJSON()},
	} {
		// Empty targets normalize away, so use real addresses for the vector.
		if text, ok := changes["config"].(string); ok && strings.HasPrefix(text, "{\"dest\"") {
			targets := make([]string, protocol.MaxRuleTargets+1)
			for i := range targets {
				targets[i] = "127.0.0.1:53"
			}
			changes["config"] = (&ForwardRuleConfig{Targets: targets}).ToJSON()
		}
		if err := db.Model(&ForwardRule{}).Where("id = ?", 1).Updates(changes).Error; err == nil {
			t.Fatal("oversized mutation committed")
		}
	}
	changed := before
	changed.Name = "must rollback"
	changed.Config = strings.Repeat("x", protocol.MaxConfigBytes+1)
	if err := db.Save(&changed).Error; err == nil {
		t.Fatal("Save bypassed admission")
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&ForwardRule{}).Where("id = ?", 1).Update("name", "partial").Error; err != nil {
			return err
		}
		return tx.Model(&ForwardRule{}).Where("id = ?", 1).Update("config", "not-json").Error
	}); err == nil {
		t.Fatal("batch invalid mutation accepted")
	}
	var after ForwardRule
	if err := db.First(&after, 1).Error; err != nil {
		t.Fatal(err)
	}
	if after.Config != before.Config || after.Name != before.Name || !after.Paused {
		t.Fatal("rejected mutation left partial persisted fields")
	}
	if err := db.Session(&gorm.Session{SkipDefaultTransaction: true}).Model(&ForwardRule{}).Where("id = ?", 1).Update("name", "unsafe").Error; err == nil {
		t.Fatal("nontransactional configuration write admitted")
	}
}

func TestPlanAdmissionPausedRowsAndUserCountAreAtomic(t *testing.T) {
	db := planAdmissionDB(t)
	if err := db.Exec(`WITH RECURSIVE n(x) AS (SELECT 2 UNION ALL SELECT x+1 FROM n WHERE x<?) INSERT INTO forward_rules(id,paused) SELECT x,1 FROM n`, MaxPlanRules).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&ForwardRule{Paused: true}).Error; !errors.Is(err, ErrPlanConfigurationLimit) {
		t.Fatal("paused rule cap bypassed", err)
	}
	var count int64
	db.Model(&ForwardRule{}).Count(&count)
	if count != MaxPlanRules {
		t.Fatal("over-count rule persisted")
	}
	if err := db.Exec(`WITH RECURSIVE n(x) AS (SELECT 2 UNION ALL SELECT x+1 FROM n WHERE x<?) INSERT INTO users(id) SELECT x FROM n`, MaxPlanUsers).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&User{Username: "over"}).Error; !errors.Is(err, ErrPlanConfigurationLimit) {
		t.Fatal("user count cap bypassed", err)
	}
	db.Model(&User{}).Count(&count)
	if count != MaxPlanUsers {
		t.Fatal("over-count user persisted")
	}
}

func TestPlanAdmissionBillingDoesNotScanConfiguration(t *testing.T) {
	db := planAdmissionDB(t)
	if err := db.Exec(`ALTER TABLE device_groups RENAME TO unavailable_groups`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&ForwardRule{}).Where("id = ?", 1).Updates(map[string]interface{}{"traffic_used": gorm.Expr("traffic_used + ?", 17)}).Error; err != nil {
		t.Fatal("billing acquired configuration dependency", err)
	}
	if err := db.Model(&ForwardRule{}).Where("id = ?", 1).Update("name", "must fail").Error; err == nil {
		t.Fatal("unreadable configuration committed")
	}
	if err := db.Exec(`ALTER TABLE unavailable_groups RENAME TO device_groups`).Error; err != nil {
		t.Fatal(err)
	}
	var rule ForwardRule
	db.First(&rule, 1)
	if rule.TrafficUsed != 17 || rule.Name != "" {
		t.Fatal("accounting or rollback changed")
	}
}

func TestPlanAdmissionGeneratedExpansionBeforeResume(t *testing.T) {
	db := planAdmissionDB(t)
	targets := make([]string, protocol.MaxRuleTargets)
	for i := range targets {
		targets[i] = strings.Repeat("a", 100) + ":53"
	}
	config := (&ForwardRuleConfig{Targets: targets}).ToJSON()
	admitted := 0
	for i := 0; i < 512; i++ {
		err := db.Create(&ForwardRule{UID: 1, Paused: true, DeviceGroupIn: 10, DeviceGroupOut: 20, ListenPort: 20000 + i, Config: config}).Error
		if err != nil {
			if !errors.Is(err, ErrPlanConfigurationLimit) {
				t.Fatal(err)
			}
			break
		}
		admitted++
	}
	if admitted == 0 || admitted >= 512 {
		t.Fatal("wire/target expansion was not bounded before resuming paused rows")
	}
	var count int64
	db.Model(&ForwardRule{}).Count(&count)
	if count != int64(admitted+1) {
		t.Fatal("rejected expansion left a row")
	}
}

func TestPlanAdmissionUnsupportedNodesRollback(t *testing.T) {
	db := planAdmissionDB(t)
	for _, kind := range []string{"chain", "agent", "DeviceGroupType_ChainOutbound", "DeviceGroupType_AgentOnly"} {
		group := DeviceGroup{Name: "must not persist", Type: kind, AccessMode: "shared"}
		if err := CreateDeviceGroupWithPlan(db, &group); err == nil {
			t.Fatal("unsupported type committed", kind)
		}
	}
	var group DeviceGroup
	if err := db.First(&group, 20).Error; err != nil {
		t.Fatal(err)
	}
	for _, updates := range []map[string]interface{}{{"type": "agent", "name": "partial"}, {"config": `{"chain":[]}`, "name": "partial"}} {
		if err := UpdateDeviceGroupWithPlan(db, &group, updates); err == nil {
			t.Fatal("unsupported configuration update committed")
		}
		var saved DeviceGroup
		if err := db.First(&saved, 20).Error; err != nil || saved.Type != DGTypeOutboundBySite || saved.Name != "" || saved.Config != "" {
			t.Fatal("rejected update left partial configuration", err, saved)
		}
	}
}
