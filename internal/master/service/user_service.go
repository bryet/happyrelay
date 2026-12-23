package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/model"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound          = errors.New("用户不存在")
	ErrAuthUnavailable       = errors.New("认证服务暂不可用，请稍后重试")
	ErrMultiplePanelAccounts = errors.New("主控只允许一个面板账号")
	ErrInvalidCredentials    = errors.New("用户不存在或密码错误")
	ErrUserBanned            = errors.New("账号已被封禁")
	ErrOldPasswordIncorrect  = errors.New("原密码不正确")
	ErrLimitsOutOfRange      = errors.New("限制必须为非负数字且不得超出支持范围")
	ErrUnauthorized          = errors.New("无权操作")
)

// UserService 用户领域服务接口 (Station 1, Station 2, Station 10, Station 17)
type UserService interface {
	Login(context.Context, string, string) (*model.User, string, error)
	LoginWithTOTP(context.Context, string, string, string) (*model.User, string, error)
	Logout(context.Context, string) error
	GetUserInfo(context.Context, uint) (*model.User, error)
	ChangeUsername(context.Context, *model.User, string, string) (string, error)
	ChangePassword(context.Context, *model.User, string, string) (string, error)
	GetUserStatistic(context.Context, uint) (map[string]interface{}, error)
}

type userService struct{}

var DefaultUserService UserService = &userService{}

// Login 登录业务（无 2FA 参数的兼容入口）
func (s *userService) Login(ctx context.Context, username, password string) (*model.User, string, error) {
	return s.LoginWithTOTP(ctx, username, password, "")
}

// LoginWithTOTP 登录业务（支持两步验证 TOTP 与备用恢复码）
func (s *userService) LoginWithTOTP(ctx context.Context, username, password, totpCode string) (*model.User, string, error) {
	var accountCount int64
	if err := model.DB.WithContext(ctx).Model(&model.User{}).Count(&accountCount).Error; err != nil {
		return nil, "", ErrAuthUnavailable
	}
	if accountCount != 1 {
		return nil, "", ErrMultiplePanelAccounts
	}
	var user model.User
	err := model.DB.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		middleware.PadPasswordCheck(password)
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", ErrAuthUnavailable
	}
	if !middleware.VerifyPassword(password, user.Password) {
		return nil, "", ErrInvalidCredentials
	}
	if user.Banned {
		return nil, "", ErrUserBanned
	}
	if user.TOTPEnabled {
		if strings.TrimSpace(totpCode) == "" {
			return nil, "", ErrTOTPRequired
		}
		if !VerifyUserTOTPOrRecovery(model.DB.WithContext(ctx), &user, totpCode) {
			return nil, "", ErrInvalidTOTP
		}
	}

	token, err := createUserSession(model.DB.WithContext(ctx), &user)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", ErrAuthUnavailable
	}
	return &user, token, nil
}

func matchingAccount(db *gorm.DB, user *model.User) *gorm.DB {
	return db.Model(&model.User{}).
		Where("id = ? AND username = ? AND password = ? AND banned = ?", user.ID, user.Username, user.Password, false)
}

func createUserSession(db *gorm.DB, user *model.User) (string, error) {
	token := middleware.GenerateToken()
	err := db.Transaction(func(tx *gorm.DB) error {
		// 避免并发登录在账号变更并清除会话后，仍用旧凭据创建会话。
		if err := matchingAccount(tx, user).Select("id").Take(&model.User{}).Error; err != nil {
			return err
		}
		return tx.Create(&model.UserSession{
			UID: int64(user.ID), Token: token, TokenExpire: time.Now().Add(12 * time.Hour).Unix(),
		}).Error
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// Logout 登出
func (s *userService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return model.DB.WithContext(ctx).Where("token = ?", token).Delete(&model.UserSession{}).Error
}

// GetUserInfo 获取用户信息
func (s *userService) GetUserInfo(ctx context.Context, uid uint) (*model.User, error) {
	var user model.User
	if err := model.DB.WithContext(ctx).First(&user, uid).Error; err != nil {
		return nil, ErrUserNotFound
	}

	var usedRules int64
	model.DB.WithContext(ctx).Model(&model.ForwardRule{}).Where("uid = ?", user.ID).Count(&usedRules)
	user.UsedRules = usedRules

	return &user, nil
}

// 账号变更与注销全部会话必须一起成功或回滚。
func updateCredentials(ctx context.Context, user *model.User, column, value string) error {
	err := model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := matchingAccount(tx, user).Update(column, value)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		return tx.Where("uid = ?", user.ID).Delete(&model.UserSession{}).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("账号信息已变化，请刷新后重试")
	}
	if err != nil {
		return ErrAuthUnavailable
	}
	return nil
}

// ChangeUsername 修改当前账号的用户名并注销所有会话。
func (s *userService) ChangeUsername(ctx context.Context, user *model.User, newUsername, currentPassword string) (string, error) {
	if user == nil || user.ID == 0 || user.Banned {
		return "", ErrUnauthorized
	}
	name, err := model.NormalizePanelUsername(newUsername)
	if err != nil {
		return "", err
	}
	if name == user.Username {
		return "", errors.New("新用户名与当前用户名相同")
	}
	if !middleware.VerifyPassword(currentPassword, user.Password) {
		return "", ErrOldPasswordIncorrect
	}
	if err := updateCredentials(ctx, user, "username", name); err != nil {
		return "", err
	}
	return name, nil
}

// ChangePassword 修改当前账号的密码并注销所有会话。
func (s *userService) ChangePassword(ctx context.Context, user *model.User, oldPassword, newPassword string) (string, error) {
	if user == nil || user.ID == 0 || user.Banned {
		return "", ErrUnauthorized
	}

	if !middleware.VerifyPassword(oldPassword, user.Password) {
		return "", ErrOldPasswordIncorrect
	}

	if newPassword == "" {
		newPassword = middleware.GenerateToken()[:12]
	}

	hashed, err := middleware.HashPassword(newPassword)
	if err != nil {
		return "", errors.New("加密失败")
	}

	if err := updateCredentials(ctx, user, "password", hashed); err != nil {
		return "", err
	}

	return newPassword, nil
}

func (s *userService) GetUserStatistic(ctx context.Context, uid uint) (map[string]interface{}, error) {
	var user model.User
	var ruleStats struct {
		Total     int64
		RuleCount int64
	}
	today := trafficDay(time.Now())
	yesterday := today.AddDate(0, 0, -1)
	var rows []model.Statistic
	err := model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&user, uid).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserNotFound
			}
			return err
		}
		if err := tx.Model(&model.ForwardRule{}).Where("uid = ?", uid).
			Select("COALESCE(SUM(traffic_used), 0) AS total, COUNT(*) AS rule_count").Scan(&ruleStats).Error; err != nil {
			return err
		}
		return tx.Where("type = ? AND `key` = ? AND time IN ?", userRawTrafficStatistic,
			strconv.FormatUint(uint64(uid), 10), []int64{today.Unix(), yesterday.Unix()}).Find(&rows).Error
	})
	if err != nil {
		return nil, err
	}

	daily := make(map[int64]int64, len(rows))
	for _, row := range rows {
		daily[row.Time] = row.Number
	}
	return map[string]interface{}{
		"traffic_today":     daily[today.Unix()],
		"forwarded_bytes":   ruleStats.Total,
		"traffic_yesterday": daily[yesterday.Unix()],
		"traffic_in":        nil,
		"traffic_out":       nil,
		"rule_count":        ruleStats.RuleCount,
		"max_rules":         user.MaxRules,
	}, nil
}
