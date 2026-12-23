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

// BootstrapDefaultData 初始化数据库默认数据和初始面板账号。
func BootstrapDefaultData(db *gorm.DB, panelPassFlag string) error {
	panelName := os.Getenv("PANEL_USER")
	if panelName == "" {
		panelName = "panel"
	}
	if err := bootstrapPanelAccount(db, panelName, panelPassFlag, os.Getenv("PANEL_PASS")); err != nil {
		return err
	}
	var panelAccount User
	if err := db.Where("username = ?", panelName).First(&panelAccount).Error; err != nil {
		return err
	}

	// 确保默认设备组与节点存在
	var dgCount int64
	db.Model(&DeviceGroup{}).Count(&dgCount)
	if dgCount == 0 {
		db.Create(&DeviceGroup{
			ID:          1,
			Name:        "主控入口节点",
			UID:         int64(panelAccount.ID),
			ConnectHost: "127.0.0.1",
			Type:        "in",
			Token:       randomBootstrapToken(),
			PortRange:   "10000-65535",
		})
		db.Create(&DeviceGroup{
			ID:          2,
			Name:        "专线出口节点",
			UID:         int64(panelAccount.ID),
			ConnectHost: "127.0.0.1",
			Type:        "out",
			Token:       randomBootstrapToken(),
			PortRange:   "10000-65535",
		})
	}

	return nil
}

func bootstrapPanelAccount(db *gorm.DB, username, resetPassword, initialPassword string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var accountCount int64
		if err := tx.Model(&User{}).Count(&accountCount).Error; err != nil {
			return err
		}
		if accountCount > 1 {
			return errors.New("happyrelay supports exactly one panel account")
		}

		var account User
		err := tx.Where("username = ?", username).First(&account).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if errors.Is(err, gorm.ErrRecordNotFound) && accountCount == 1 {
			return errors.New("the existing panel account does not match PANEL_USER")
		}
		if err == nil {
			if account.Banned {
				return errors.New("configured panel account is inactive")
			}
			if resetPassword == "" {
				logrus.Infof("面板账号: %s (如需重设密码可加参数: -panel-pass <新密码>)", username)
				return nil
			}
			hashed, err := hashPassword(resetPassword)
			if err != nil {
				return err
			}
			if err := tx.Model(&account).Update("password", hashed).Error; err != nil {
				return err
			}
			logrus.Infof("面板账号 [%s] 密码已重置", username)
			return nil
		}
		if resetPassword != "" {
			initialPassword = resetPassword
		}
		if initialPassword == "" {
			return errors.New("set PANEL_PASS or -panel-pass to create the initial panel account")
		}
		hashed, err := hashPassword(initialPassword)
		if err != nil {
			return err
		}
		account = User{
			Username: username,
			Password: hashed,
		}
		if err := tx.Create(&account).Error; err != nil {
			return err
		}
		logrus.Infof("面板账号 [%s] 已创建", username)
		return nil
	})
}
