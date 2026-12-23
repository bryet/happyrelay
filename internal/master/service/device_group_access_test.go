package service

import (
	"context"
	"testing"

	"happyrelay/internal/master/model"
)

func openSingleAccountServiceDB(t *testing.T) {
	t.Helper()
	previousDB := model.DB
	db, err := model.InitDB(":memory:", false)
	if err != nil {
		t.Fatalf("initialize in-memory database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database connection: %v", err)
	}
	t.Cleanup(func() {
		model.DB = previousDB
		_ = sqlDB.Close()
	})
	if err := model.AutoMigrate(db); err != nil {
		t.Fatalf("create single-account schema: %v", err)
	}
}

func TestSinglePanelAccountCanManageNodes(t *testing.T) {
	openSingleAccountServiceDB(t)
	account := model.User{Username: "panel"}
	if err := model.DB.Create(&account).Error; err != nil {
		t.Fatal(err)
	}

	service := &deviceGroupService{}
	group := model.DeviceGroup{Name: "ingress", Type: model.DGTypeInbound, PortRange: "10000-11000"}
	created, err := service.CreateDeviceGroup(context.Background(), &account, &group, 0)
	if err != nil {
		t.Fatalf("create node: %v", err)
	}
	if created.UID != int64(account.ID) {
		t.Fatalf("created node UID = %d, want current account UID %d", created.UID, account.ID)
	}

	name := "updated ingress"
	if _, err := service.UpdateDeviceGroup(context.Background(), &account, int(created.ID), DeviceGroupUpdateRequest{Name: &name}); err != nil {
		t.Fatalf("update node: %v", err)
	}
	if _, err := service.ResetToken(context.Background(), &account, int(created.ID)); err != nil {
		t.Fatalf("reset node token: %v", err)
	}
	if err := service.ResetTraffic(context.Background(), &account, []uint{created.ID}); err != nil {
		t.Fatalf("reset node traffic: %v", err)
	}
	if err := service.DeleteDeviceGroups(context.Background(), &account, []uint{created.ID}); err != nil {
		t.Fatalf("delete node: %v", err)
	}
	var stored model.DeviceGroup
	if err := model.DB.First(&stored, created.ID).Error; err == nil {
		t.Fatal("deleted node remains in the database")
	}
}

func TestNodeVisibilityUsesPanelAvailabilitySetting(t *testing.T) {
	account := &model.User{ID: 1}
	visible := model.DeviceGroup{Name: "visible"}
	hidden := model.DeviceGroup{Name: "hidden", HideStatus: 2}
	if !canViewDevice(account, visible) {
		t.Fatal("normal node is hidden from the panel account")
	}
	if canViewDevice(account, hidden) {
		t.Fatal("node configured as hidden remains visible")
	}
}

func TestSinglePanelAccountCanOrganizeItsNodes(t *testing.T) {
	openSingleAccountServiceDB(t)
	group := model.DeviceGroup{Name: "ingress", Type: model.DGTypeInbound}
	if err := model.DB.Create(&group).Error; err != nil {
		t.Fatal(err)
	}

	folders := &deviceGroupFolderService{}
	if err := folders.SaveGroupFolder(context.Background(), 0, "main"); err != nil {
		t.Fatalf("create folder: %v", err)
	}
	var folder model.DeviceGroupFolder
	if err := model.DB.First(&folder).Error; err != nil {
		t.Fatal(err)
	}
	if err := folders.BindGroupsToFolder(context.Background(), folder.ID, []uint{group.ID}); err != nil {
		t.Fatalf("bind node to folder: %v", err)
	}
	items, unclassified, err := folders.ListGroupFolders(context.Background())
	if err != nil || len(items) != 1 || items[0].ItemCount != 1 || unclassified != 0 {
		t.Fatalf("folder list = %#v, unclassified %d, err %v", items, unclassified, err)
	}
	if err := folders.DeleteGroupFolders(context.Background(), []uint{folder.ID}); err != nil {
		t.Fatalf("delete folder: %v", err)
	}
	items, unclassified, err = folders.ListGroupFolders(context.Background())
	if err != nil || len(items) != 0 || unclassified != 1 {
		t.Fatalf("folder list after deletion = %#v, unclassified %d, err %v", items, unclassified, err)
	}
}

func TestLoginRejectsDatabaseWithMoreThanOnePanelAccount(t *testing.T) {
	openSingleAccountServiceDB(t)
	accounts := []model.User{
		{Username: "first", Password: "not-used"},
		{Username: "second", Password: "not-used"},
	}
	if err := model.DB.Create(&accounts).Error; err != nil {
		t.Fatal(err)
	}
	if _, _, err := DefaultUserService.Login(context.Background(), "first", "anything"); err != ErrMultiplePanelAccounts {
		t.Fatalf("login error = %v, want single-account enforcement error", err)
	}
}
