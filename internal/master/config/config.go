package config

import (
	"fmt"
	"net/netip"
	"os"

	"happyrelay/pkg/apppath"
	"happyrelay/pkg/cache"
	"happyrelay/pkg/storage"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Operations       map[string]interface{} `yaml:"operations"`
	Diagnostics      bool                   `yaml:"diagnostics"`
	DatabasePath     string                 `yaml:"database-path"`
	Listen           string                 `yaml:"listen"`
	ListenNetwork    string                 `yaml:"listen-network"`
	DefaultRateLimit int                    `yaml:"default-rate-limit"`
	UserRateLimit    int                    `yaml:"user-rate-limit"`
	DisableGzip      bool                   `yaml:"disable-gzip"`
	DisableQueue     bool                   `yaml:"disable-queue"`
	OfflineNodeTime  int                    `yaml:"offline-node-time"`
	OfflineRetention int                    `yaml:"offline-node-retention-time"`
	HTMLPath         string                 `yaml:"html-path"`
	Debug            bool                   `yaml:"debug"`
	TLSCert          string                 `yaml:"tls-cert"`
	TLSKey           string                 `yaml:"tls-key"`
	AllowOrigins     string                 `yaml:"allow-origins"`
	TrustedProxies   []string               `yaml:"trusted-proxies"`
	Redis            cache.Config           `yaml:"redis"`
}

var GlobalConfig Config

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := Config{
		DatabasePath: "sqlite3://" + apppath.MasterDatabaseFile(),
		Listen:       "127.0.0.1:18888",
		HTMLPath:     apppath.MasterPublicDirectory(),
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if _, err := storage.SQLiteDSN(cfg.DatabasePath); err != nil {
		return nil, fmt.Errorf("database-path: %w", err)
	}
	allowed := map[string]bool{"site_info": true, "site_notice": true, "telegram-bot-config": true, "device-offline-notify-config": true, "auto_backup_config": true, "metrics_config": true}
	for key, value := range cfg.Operations {
		if !allowed[key] {
			return nil, fmt.Errorf("unsupported operations key %q", key)
		}
		if obj, ok := value.(map[string]interface{}); ok {
			for _, secret := range []string{"token", "webhook_secret"} {
				if v, ok := obj[secret].(string); ok && v != "" {
					info, err := os.Stat(path)
					if err != nil {
						return nil, err
					}
					if info.Mode().Perm()&0077 != 0 {
						return nil, fmt.Errorf("secret configuration must have permissions 0600")
					}
				}
			}
		}
	}
	for _, proxy := range cfg.TrustedProxies {
		if _, err := netip.ParseAddr(proxy); err == nil {
			continue
		}
		if prefix, err := netip.ParsePrefix(proxy); err != nil || prefix.Bits() == 0 {
			return nil, fmt.Errorf("invalid or unrestricted trusted proxy %q", proxy)
		}
	}

	GlobalConfig = cfg
	return &cfg, nil
}
