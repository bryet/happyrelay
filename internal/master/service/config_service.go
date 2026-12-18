package service

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"os"

	"happyrelay/internal/master/config"
	"happyrelay/pkg/apppath"
)

var (
	ErrConfigEmpty    = errors.New("配置内容不能为空")
	ErrConfigJSON     = errors.New("配置必须为有效 JSON 格式")
	ErrConfigNotFound = errors.New("配置不存在")
)

// SiteInfoConfig 站点基础配置
type SiteInfoConfig struct {
	Title                     string `json:"title"`
	AllowRegister             bool   `json:"allow_register"`
	AllowSingleTunnel         bool   `json:"allow_single_tunnel"`
	RegisterCaptchaPolicy     int    `json:"register_captcha_policy"`
	DiagnoseHideIP            int    `json:"diagnose_hide_ip"`
	ThemePolicy               int    `json:"theme_policy"`
	TransparentThemeBgDesktop string `json:"transparent_theme_bg_desktop"`
	TransparentThemeBgMobile  string `json:"transparent_theme_bg_mobile"`
	UIStyle                   string `json:"ui_style,omitempty"`
}

func validateSiteInfoConfiguration(raw string) error {
	var cfg SiteInfoConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return errors.New("站点配置必须是有效的 JSON 对象")
	}
	if cfg.RegisterCaptchaPolicy < 0 || cfg.RegisterCaptchaPolicy > 1 {
		return errors.New("invalid captcha policy")
	}
	switch strings.TrimSpace(cfg.UIStyle) {
	case "", "obsidian", "infra", "emerald", "swiss":
		return nil
	default:
		return errors.New("不支持的界面风格")
	}
}

// TelegramBotConfig Telegram 机器人配置
type TelegramBotConfig struct {
	Enable        bool   `json:"enable"`
	Token         string `json:"token"`
	WebhookURL    string `json:"webhook_url"`
	WebhookSecret string `json:"webhook_secret"`
	APIBaseURL    string `json:"api_base_url"`
	BotUsername   string `json:"bot_username,omitempty"`
}

var telegramBotUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,64}$`)

// NormalizeTelegramBotUsername 标准化并校验公开展示的 Telegram Bot 用户名
func NormalizeTelegramBotUsername(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	lower := strings.ToLower(value)
	for _, prefix := range []string{"https://t.me/", "http://t.me/", "t.me/"} {
		if strings.HasPrefix(lower, prefix) {
			value = value[len(prefix):]
			break
		}
	}
	if cut := strings.IndexAny(value, "?#/"); cut >= 0 {
		value = value[:cut]
	}
	value = strings.TrimPrefix(strings.TrimSpace(value), "@")
	if value == "" {
		return "", nil
	}
	if !telegramBotUsernamePattern.MatchString(value) {
		return "", errors.New("Telegram Bot 用户名格式无效，请填写如 @OurhappyrelayBot")
	}
	return value, nil
}

// ConfigService 系统配置领域服务接口
type ConfigService interface {
	GetKV(ctx context.Context, key string) (string, error)
	PutKV(ctx context.Context, key string, rawValue []byte) error
	GetSiteInfo(ctx context.Context) (*SiteInfoConfig, error)
	GetTelegramBotConfig(ctx context.Context) (*TelegramBotConfig, error)
	InvalidateCache()
}

type configService struct{}

var DefaultConfigService ConfigService = &configService{}

// DefaultValue 获取指定 key 的系统默认兜底配置 JSON 字符串
func (s *configService) DefaultValue(key string) string {
	switch key {
	case "site_info":
		defaultInfo := map[string]interface{}{
			"title":                        "happyrelay",
			"allow_register":               false,
			"allow_single_tunnel":          true,
			"register_captcha_policy":      0,
			"diagnose_hide_ip":             0,
			"theme_policy":                 0,
			"transparent_theme_bg_desktop": "",
			"transparent_theme_bg_mobile":  "",
		}
		bytes, _ := json.Marshal(defaultInfo)
		return string(bytes)
	case "telegram-bot-config":
		defaultTg := map[string]interface{}{
			"enable":      false,
			"token":       "",
			"webhook_url": "",
		}
		bytes, _ := json.Marshal(defaultTg)
		return string(bytes)
	case "device-offline-notify-config":
		defaultOffline := map[string]interface{}{
			"default": map[string]interface{}{
				"enable_offline_node_time":           false,
				"offline_node_time":                  20,
				"enable_offline_node_retention_time": false,
				"offline_node_retention_time":        86400,
			},
			"groups": map[string]interface{}{},
		}
		bytes, _ := json.Marshal(defaultOffline)
		return string(bytes)
	case "auto_backup_config":
		defaultBackup := map[string]interface{}{
			"enable":         false,
			"interval_hours": 24,
			"keep_count":     7,
			"backup_dir":     apppath.MasterBackupDirectory(),
		}
		bytes, _ := json.Marshal(defaultBackup)
		return string(bytes)
	case "metrics_config":
		defaultMetrics := map[string]interface{}{
			"enable": false,
			"token":  "",
		}
		bytes, _ := json.Marshal(defaultMetrics)
		return string(bytes)
	}
	return ""
}

// InvalidateCache 清空配置内存缓存 (用于测试或配置重置场景)
func (s *configService) InvalidateCache() {}

// GetKV 读取 KV 字符串配置 (带读写穿透内存高速缓存，未配置时返回默认兜底值)
func (s *configService) GetKV(ctx context.Context, key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", ErrConfigNotFound
	}

	switch key {
	case "site_info", "site_notice", "telegram-bot-config", "device-offline-notify-config", "auto_backup_config", "metrics_config":
	default:
		return "", ErrConfigNotFound
	}
	if value, ok := config.GlobalConfig.Operations[key]; ok {
		if key == "site_notice" {
			if str, ok := value.(string); ok {
				return str, nil
			}
			return "", ErrConfigJSON
		}
		data, err := json.Marshal(value)
		if err != nil {
			return "", err
		}
		if key == "site_info" {
			var site SiteInfoConfig
			if err := json.Unmarshal(data, &site); err != nil {
				return "", err
			}
			data, err = json.Marshal(site)
		}
		return string(data), err
	}
	if key == "site_notice" {
		return "", nil
	}
	return s.DefaultValue(key), nil
}

// PutKV 保存 KV 配置 (支持 {"value": "..."} 结构与直接 JSON 对象传参，更新成功自动使缓存同步刷新)
func (s *configService) PutKV(ctx context.Context, key string, raw []byte) error {
	return errors.New("configuration is managed by config.yml; restart required")
}

// GetSiteInfo 获取站点配置结构体
func (s *configService) GetSiteInfo(ctx context.Context) (*SiteInfoConfig, error) {
	val, err := s.GetKV(ctx, "site_info")
	if err != nil {
		return nil, err
	}
	if err := validateSiteInfoConfiguration(val); err != nil {
		return nil, err
	}
	var cfg SiteInfoConfig
	if err := json.Unmarshal([]byte(val), &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// GetTelegramBotConfig 获取 Telegram Bot 配置结构体
func (s *configService) GetTelegramBotConfig(ctx context.Context) (*TelegramBotConfig, error) {
	val, err := s.GetKV(ctx, "telegram-bot-config")
	if err != nil {
		return nil, err
	}
	var cfg TelegramBotConfig
	if err := json.Unmarshal([]byte(val), &cfg); err != nil {
		return nil, err
	}
	if v := os.Getenv("TELEGRAM_BOT_TOKEN"); v != "" {
		cfg.Token = v
	}
	if v := os.Getenv("TELEGRAM_WEBHOOK_SECRET"); v != "" {
		cfg.WebhookSecret = v
	}
	return &cfg, nil
}
