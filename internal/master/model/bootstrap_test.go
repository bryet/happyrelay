package model

import "testing"

func TestBootstrapDefaultDataCreatesOnlyTwoSharedDeviceGroups(t *testing.T) {
	t.Setenv("ADMIN", "bootstrap-test-admin")
	t.Setenv("ADMIN_PASS", "bootstrap-test-password")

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

	if err := BootstrapDefaultData(db, ""); err != nil {
		t.Fatalf("bootstrap defaults: %v", err)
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
}
