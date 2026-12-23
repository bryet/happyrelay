package service

import (
	"context"
	"errors"
	"testing"

	"happyrelay/internal/master/model"

	"gorm.io/gorm"
)

func TestCredentialChangeRollsBackIfSessionRevocationFails(t *testing.T) {
	openSingleAccountServiceDB(t)
	db := model.DB
	user := model.User{Username: "panel", Password: "original-hash"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	token, err := createUserSession(db, &user)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TRIGGER fail_delete BEFORE DELETE ON user_sessions BEGIN SELECT RAISE(ABORT, 'test failure'); END").Error; err != nil {
		t.Fatal(err)
	}
	if err := updateCredentials(context.Background(), &user, "password", "new-hash"); !errors.Is(err, ErrAuthUnavailable) {
		t.Fatalf("expected session revocation failure, got %v", err)
	}
	var current model.User
	if err := db.First(&current, user.ID).Error; err != nil || current.Password != user.Password {
		t.Fatalf("credential change was not rolled back, err = %v", err)
	}
	if err := db.Where("token = ?", token).Take(&model.UserSession{}).Error; err != nil {
		t.Fatalf("lost existing session after failed change: %v", err)
	}
}

func TestPendingLoginCannotCreateSessionAfterCredentialChange(t *testing.T) {
	openSingleAccountServiceDB(t)
	user := model.User{Username: "panel", Password: "original-hash"}
	if err := model.DB.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	// 登录请求已读取账号并验证密码，但尚未写入会话。
	for _, column := range []string{"username", "password"} {
		if err := updateCredentials(context.Background(), &user, column, "updated"); err != nil {
			t.Fatal(err)
		}
		if token, err := createUserSession(model.DB, &user); token != "" || !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("pending login should fail after changing %s, err = %v", column, err)
		}
		if err := model.DB.First(&user, user.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
}
