package model

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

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

// NormalizePanelUsername 与登录表单一致，去掉两端空白并限制 UTF-8 字节数。
func NormalizePanelUsername(name string) (string, error) {
	name = strings.TrimFunc(name, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
	if name == "" || len(name) > 255 || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", errors.New("用户名不能为空、包含控制字符或超过 255 字节")
	}
	return name, nil
}

// BootstrapDefaultData 仅在首次创建面板账号时创建默认节点，保留空备份的状态。
func BootstrapDefaultData(db *gorm.DB, resetPassword string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var accounts []User
		if err := tx.Limit(2).Find(&accounts).Error; err != nil {
			return err
		}
		if len(accounts) > 1 {
			return errors.New("happyrelay supports exactly one panel account")
		}
		if len(accounts) == 1 {
			// 个人资料中修改的用户名优先，安装时的环境变量只用于创建账号。
			account := accounts[0]
			if account.Banned {
				return errors.New("configured panel account is inactive")
			}
			if resetPassword == "" {
				logrus.Infof("面板账号: %s (如需重设密码可加参数: -panel-pass <新密码>)", account.Username)
				return nil
			}
			hashed, err := hashPassword(resetPassword)
			if err != nil {
				return err
			}
			if err := tx.Model(&account).Update("password", hashed).Error; err != nil {
				return err
			}
			if err := tx.Where("uid = ?", account.ID).Delete(&UserSession{}).Error; err != nil {
				return err
			}
			logrus.Infof("面板账号 [%s] 密码已重置，所有面板会话已注销", account.Username)
			return nil
		}

		name := os.Getenv("PANEL_USER")
		if name == "" {
			name = "admin"
		}
		username, err := NormalizePanelUsername(name)
		if err != nil {
			return err
		}
		initialPassword := os.Getenv("PANEL_PASS")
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
		account := User{
			Username: username,
			Password: hashed,
		}
		if err := tx.Create(&account).Error; err != nil {
			return err
		}
		groups := []DeviceGroup{
			{Name: "主控入口节点", Type: DGTypeInbound},
			{Name: "专线出口节点", Type: DGTypeOutboundBySite},
		}
		for i := range groups {
			groups[i].UID = int64(account.ID)
			groups[i].ConnectHost = "127.0.0.1"
			groups[i].Token = randomBootstrapToken()
			groups[i].PortRange = "10000-65535"
		}
		if err := tx.Create(&groups).Error; err != nil {
			return err
		}
		logrus.Infof("面板账号 [%s] 已创建", username)
		return nil
	})
}
