package service

import (
	"context"
	"hyperrelay/internal/master/config"

	"path/filepath"

	"testing"

	"hyperrelay/internal/master/middleware"
	"hyperrelay/internal/master/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupUserTestDB(t *testing.T) *gorm.DB {
	originalDeployment := config.GlobalConfig
	config.GlobalConfig.Operations = nil
	t.Cleanup(func() { config.GlobalConfig = originalDeployment })
	dbPath := filepath.Join(t.TempDir(), "user_service_test.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}
	})
	if err := model.AutoMigrate(db); err != nil {
		t.Fatalf("failed to auto migrate: %v", err)
	}
	model.DB = db
	return db
}

func TestUserService_LoginAndLogout(t *testing.T) {
	db := setupUserTestDB(t)
	ctx := context.Background()
	svc := DefaultUserService

	hashed, _ := middleware.HashPassword("secret123")
	user := &model.User{
		Username: "alice",
		Password: hashed,
		Banned:   false,
	}
	db.Create(user)

	// 1. 正常登录
	loggedUser, token, err := svc.Login(ctx, "alice", "secret123")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if loggedUser.ID != user.ID || token == "" {
		t.Fatalf("invalid login result: user=%+v, token=%s", loggedUser, token)
	}

	// 2. 错误密码
	if _, _, err := svc.Login(ctx, "alice", "wrongpwd"); err != ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// 3. 封禁用户
	db.Model(user).Update("banned", true)
	if _, _, err := svc.Login(ctx, "alice", "secret123"); err != ErrUserBanned {
		t.Fatalf("expected ErrUserBanned, got %v", err)
	}

	// 4. 登出
	if err := svc.Logout(ctx, token); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	var sessionCount int64
	db.Model(&model.UserSession{}).Where("token = ?", token).Count(&sessionCount)
	if sessionCount != 0 {
		t.Fatalf("expected session deleted after logout")
	}
}

func TestUserService_GetUserInfo(t *testing.T) {
	db := setupUserTestDB(t)
	ctx := context.Background()
	svc := DefaultUserService

	user := &model.User{
		Username: "carol",
	}
	db.Create(user)

	// 规则数统计
	db.Create(&model.ForwardRule{UID: int64(user.ID), Name: "r1", ListenPort: 10001})
	db.Create(&model.ForwardRule{UID: int64(user.ID), Name: "r2", ListenPort: 10002})

	info, err := svc.GetUserInfo(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetUserInfo failed: %v", err)
	}
	if info.UsedRules != 2 {
		t.Fatalf("expected 2 used rules, got %d", info.UsedRules)
	}
}

func TestUserService_PasswordManagement(t *testing.T) {
	db := setupUserTestDB(t)
	ctx := context.Background()
	svc := DefaultUserService

	hashed, _ := middleware.HashPassword("oldpass123")
	user := &model.User{Username: "dave", Password: hashed}
	db.Create(user)

	admin := &model.User{Username: "admin_master", Admin: true}
	db.Create(admin)

	// 创建两个会话
	db.Create(&model.UserSession{UID: int64(user.ID), Token: "token_current"})
	db.Create(&model.UserSession{UID: int64(user.ID), Token: "token_other"})

	// 1. 用户自行改密: 原密码错误
	if _, err := svc.ChangePassword(ctx, user.ID, "wrong_old", "newpass123", "token_current"); err != ErrOldPasswordIncorrect {
		t.Fatalf("expected ErrOldPasswordIncorrect, got %v", err)
	}

	// 2. 用户自行改密成功: 其他会话被踢出，当前会话保留
	newPwd, err := svc.ChangePassword(ctx, user.ID, "oldpass123", "newpass123", "token_current")
	if err != nil || newPwd != "newpass123" {
		t.Fatalf("ChangePassword failed: %v, pwd=%s", err, newPwd)
	}
	var otherCount, currentCount int64
	db.Model(&model.UserSession{}).Where("token = ?", "token_other").Count(&otherCount)
	db.Model(&model.UserSession{}).Where("token = ?", "token_current").Count(&currentCount)
	if otherCount != 0 || currentCount != 1 {
		t.Fatalf("expected other sessions invalidated, other=%d, current=%d", otherCount, currentCount)
	}

}
