package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"hyperrelay/internal/master/middleware"
	"hyperrelay/internal/master/model"
	"hyperrelay/pkg/cache"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound         = errors.New("用户不存在")
	ErrAuthUnavailable      = errors.New("认证服务暂不可用，请稍后重试")
	ErrInvalidCredentials   = errors.New("用户不存在或密码错误")
	ErrUserBanned           = errors.New("账号已被封禁")
	ErrTargetUserNotFound   = errors.New("目标用户不存在")
	ErrRegistrationDisabled = errors.New("系统已关闭注册")
	ErrCaptchaRequired      = errors.New("请先完成人机验证")
	ErrCaptchaInvalid       = errors.New("验证码无效或已失效，请重新验证")
	ErrUsernameTaken        = errors.New("用户名已存在")
	ErrPasswordHashFailed   = errors.New("密码处理失败")
	ErrOldPasswordIncorrect = errors.New("原密码不正确")
	ErrLimitsOutOfRange     = errors.New("限制必须为非负数字且不得超出支持范围")
	ErrUnauthorized         = errors.New("无权操作")
)

type RegisterRequest struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	CaptchaKey string `json:"captcha_key"`
}

// UserService 用户领域服务接口 (Station 1, Station 2, Station 10, Station 17)
type UserService interface {
	Login(context.Context, string, string) (*model.User, string, error)
	LoginWithTOTP(context.Context, string, string, string) (*model.User, string, error)
	Register(context.Context, *RegisterRequest) (*model.User, string, error)
	Logout(context.Context, string) error
	GetUserInfo(context.Context, uint) (*model.User, error)
	ChangePassword(context.Context, uint, string, string, string) (string, error)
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
	if err != nil {
		return nil, "", ErrAuthUnavailable
	}
	return &user, token, nil
}

func createUserSession(db *gorm.DB, user *model.User) (string, error) {
	token := middleware.GenerateToken()
	lifetime := 7 * 24 * time.Hour
	if user.Admin {
		lifetime = 12 * time.Hour
	}
	err := db.Create(&model.UserSession{
		UID: int64(user.ID), Token: token, TokenExpire: time.Now().Add(lifetime).Unix(),
	}).Error
	return token, err
}

// Register 用户注册
func (s *userService) Register(ctx context.Context, req *RegisterRequest) (*model.User, string, error) {
	policy, err := DefaultConfigService.GetSiteInfo(ctx)
	if err != nil {
		return nil, "", ErrAuthUnavailable
	}
	if !policy.AllowRegister {
		return nil, "", ErrRegistrationDisabled
	}
	var count int64
	if err := model.DB.WithContext(ctx).Model(&model.User{}).Where("username = ?", req.Username).Count(&count).Error; err != nil {
		return nil, "", ErrAuthUnavailable
	}
	if count > 0 {
		return nil, "", ErrUsernameTaken
	}

	if policy.RegisterCaptchaPolicy == 1 {
		if req.CaptchaKey == "" {
			return nil, "", ErrCaptchaRequired
		}
		if cache.GlobalCache == nil {
			return nil, "", ErrAuthUnavailable
		}
		verified, err := cache.GlobalCache.Take(ctx, "captcha_verified:"+req.CaptchaKey)
		if err != nil && !errors.Is(err, cache.ErrNil) {
			return nil, "", ErrAuthUnavailable
		}
		if verified != "1" {
			return nil, "", ErrCaptchaInvalid
		}
	}

	hashedPassword, err := middleware.HashPassword(req.Password)
	if err != nil {
		return nil, "", ErrPasswordHashFailed
	}

	newUser := model.User{
		Username: req.Username,
		Password: hashedPassword,
		Admin:    false,
	}
	var token string
	err = model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&newUser).Error; err != nil {
			return err
		}
		var err error
		token, err = createUserSession(tx, &newUser)
		return err
	})
	if err != nil {
		var exists int64
		if lookupErr := model.DB.WithContext(ctx).Model(&model.User{}).Where("username = ?", req.Username).Count(&exists).Error; lookupErr == nil && exists > 0 {
			return nil, "", ErrUsernameTaken
		}
		return nil, "", ErrAuthUnavailable
	}

	return &newUser, token, nil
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

// ChangePassword 普通用户修改密码
func (s *userService) ChangePassword(ctx context.Context, uid uint, oldPassword, newPassword, currentToken string) (string, error) {
	var user model.User
	if err := model.DB.WithContext(ctx).First(&user, uid).Error; err != nil {
		return "", ErrUserNotFound
	}

	if !middleware.VerifyPassword(oldPassword, user.Password) {
		return "", ErrOldPasswordIncorrect
	}

	generated := newPassword == ""
	if generated {
		newPassword = middleware.GenerateToken()[:12]
	}

	hashed, err := middleware.HashPassword(newPassword)
	if err != nil {
		return "", errors.New("加密失败")
	}

	err = model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updated := tx.Model(&model.User{}).Where("id = ? AND password = ?", user.ID, user.Password).Update("password", hashed)
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		return tx.Where("uid = ? AND token != ?", user.ID, currentToken).Delete(&model.UserSession{}).Error
	})
	if err != nil {
		return "", errors.New("密码修改未完成，请刷新后重试")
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
		return tx.Where("`key` = ? AND type IN ? AND time IN ?", strconv.FormatUint(uint64(uid), 10),
			[]string{userRawTrafficStatistic, "user_raw_unavailable", "user_traffic"}, []int64{today.Unix(), yesterday.Unix()}).Find(&rows).Error
	})
	if err != nil {
		return nil, err
	}

	raw := make(map[int64]int64)
	billed := make(map[int64]bool)
	unavailable := make(map[int64]bool)
	for _, row := range rows {
		if row.Type == userRawTrafficStatistic {
			raw[row.Time] = int64(row.Number)
		} else if row.Type == "user_raw_unavailable" {
			unavailable[row.Time] = true
		} else {
			billed[row.Time] = true
		}
	}
	daily := func(day time.Time) interface{} {
		unix := day.Unix()
		if unavailable[unix] {
			return nil
		}
		if n, ok := raw[unix]; ok {
			return n
		}
		if billed[unix] {
			return nil // 历史计费记录无法还原原始字节
		}
		return int64(0)
	}
	return map[string]interface{}{
		"traffic_today":     daily(today),
		"forwarded_bytes":   ruleStats.Total,
		"traffic_yesterday": daily(yesterday),
		"traffic_in":        nil,
		"traffic_out":       nil,
		"rule_count":        ruleStats.RuleCount,
		"max_rules":         user.MaxRules,
	}, nil
}
