package model

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"

	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func randomBootstrapToken() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic("failed to generate bootstrap node token: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// hashPassword 对密码进行加盐哈希
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// BootstrapDefaultData 初始化数据库默认数据 (默认管理员、默认用户组、默认设备组、默认套餐、默认站点设置)
func BootstrapDefaultData(db *gorm.DB, adminPassFlag string) error {
	adminName := os.Getenv("ADMIN")
	if adminName == "" {
		adminName = "admin"
	}
	if err := bootstrapAdmin(db, adminName, adminPassFlag, os.Getenv("ADMIN_PASS")); err != nil {
		return err
	}

	// 确保默认设备组与节点存在
	var dgCount int64
	db.Model(&DeviceGroup{}).Count(&dgCount)
	if dgCount == 0 {
		db.Create(&DeviceGroup{
			ID:          1,
			Name:        "主控入口节点",
			ConnectHost: "127.0.0.1",
			Type:        "in",
			Token:       randomBootstrapToken(),
			PortRange:   "10000-65535",
		})
		db.Create(&DeviceGroup{
			ID:          2,
			Name:        "专线出口节点",
			ConnectHost: "127.0.0.1",
			Type:        "out",
			Token:       randomBootstrapToken(),
			PortRange:   "10000-65535",
		})
		db.Create(&DeviceGroup{
			ID:          3,
			Name:        "单端出口节点",
			ConnectHost: "127.0.0.1",
			Type:        "tunnel",
			Token:       randomBootstrapToken(),
			PortRange:   "10000-65535",
		})
	}

	return nil
}

func bootstrapAdmin(db *gorm.DB, username, resetPassword, initialPassword string) error {
	var admin User
	err := db.Where("username = ?", username).First(&admin).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if err == nil {
		if !admin.Admin || admin.Banned {
			return errors.New("configured administrator is not an active administrator")
		}
		if resetPassword == "" {
			logrus.Infof("系统管理员: %s (如需重设密码可加参数: -admin-pass <新密码>)", username)
			return nil
		}
		hashed, err := hashPassword(resetPassword)
		if err != nil {
			return err
		}
		if err := db.Model(&admin).Update("password", hashed).Error; err != nil {
			return err
		}
		logrus.Infof("管理员 [%s] 密码已重置", username)
		return nil
	}
	if resetPassword != "" {
		initialPassword = resetPassword
	}
	if initialPassword == "" {
		return errors.New("set ADMIN_PASS or -admin-pass to create the initial administrator")
	}
	hashed, err := hashPassword(initialPassword)
	if err != nil {
		return err
	}
	admin = User{
		Username: username,
		Password: hashed,
		Admin:    true,
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}
	logrus.Infof("管理员 [%s] 已创建", username)
	return nil
}
