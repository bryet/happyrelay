package model

import "testing"

func TestBootstrapDefaultDataCreatesPanelAccountAndTwoDeviceGroups(t *testing.T) {
	t.Setenv("PANEL_USER", "bootstrap-test-panel")
	t.Setenv("PANEL_PASS", "bootstrap-test-password")

	db, err := InitDB(":memory:", false)
	if err != nil {
		t.Fatalf("initialize in-memory database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database connection: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&User{}, &DeviceGroup{}); err != nil {
		t.Fatalf("migrate bootstrap tables: %v", err)
	}
	for _, column := range []string{"admin", "allow_device"} {
		if db.Migrator().HasColumn(&User{}, column) {
			t.Errorf("fresh users schema contains removed role column %q", column)
		}
	}
	for _, column := range []string{"access_mode", "allowed_user_ids"} {
		if db.Migrator().HasColumn(&DeviceGroup{}, column) {
			t.Errorf("single-account schema contains multi-account ACL column %q", column)
		}
	}

	if err := BootstrapDefaultData(db, ""); err != nil {
		t.Fatalf("bootstrap defaults: %v", err)
	}
	var accounts []User
	if err := db.Find(&accounts).Error; err != nil {
		t.Fatalf("load panel account: %v", err)
	}
	if len(accounts) != 1 || accounts[0].Username != "bootstrap-test-panel" {
		t.Fatalf("got panel accounts %#v, want exactly the configured panel account", accounts)
	}

	var groups []DeviceGroup
	if err := db.Order("id").Find(&groups).Error; err != nil {
		t.Fatalf("load default device groups: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("got %d default device groups, want 2", len(groups))
	}
	if groups[0].Name != "主控入口节点" || groups[0].NormalizedType() != DGTypeInbound {
		t.Errorf("unexpected first default device group: %#v", groups[0])
	}
	if groups[1].Name != "专线出口节点" || groups[1].NormalizedType() != DGTypeOutboundBySite {
		t.Errorf("unexpected second default device group: %#v", groups[1])
	}
	if groups[0].UID != int64(accounts[0].ID) || groups[1].UID != int64(accounts[0].ID) {
		t.Errorf("default device groups must belong to panel account %d, got owners %d and %d", accounts[0].ID, groups[0].UID, groups[1].UID)
	}

	t.Setenv("PANEL_USER", "second-panel-account")
	if err := BootstrapDefaultData(db, ""); err != nil {
		t.Fatalf("restart with different initial username: %v", err)
	}
	var restarted []User
	if err := db.Find(&restarted).Error; err != nil {
		t.Fatal(err)
	}
	if len(restarted) != 1 || restarted[0].ID != accounts[0].ID || restarted[0].Username != accounts[0].Username || restarted[0].Password != accounts[0].Password {
		t.Fatal("restart should preserve the existing account and credentials")
	}

	if err := db.Create(&User{Username: "second-panel-account", Password: "unused"}).Error; err != nil {
		t.Fatalf("insert an invalid extra account for startup check: %v", err)
	}
	if err := BootstrapDefaultData(db, ""); err == nil {
		t.Fatal("bootstrap accepted a database with multiple panel accounts")
	}
}
