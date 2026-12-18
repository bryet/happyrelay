package service

import (
	"context"
	"encoding/json"
	"happyrelay/internal/master/config"
)

func setDeploymentConfig(ctx context.Context, key string, data []byte) error {
	if config.GlobalConfig.Operations == nil {
		config.GlobalConfig.Operations = map[string]interface{}{}
	}
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	if obj, ok := v.(map[string]interface{}); ok {
		if raw, ok := obj["value"].(string); ok {
			if key == "site_notice" {
				v = raw
			} else {
				if err := json.Unmarshal([]byte(raw), &v); err != nil {
					return err
				}
			}
		}
	}
	if key == "site_info" {
		if err := validateSiteInfoConfiguration(string(data)); err != nil {
			return err
		}
	}
	if key == "telegram-bot-config" {
		var c TelegramBotConfig
		json.Unmarshal(data, &c)
		if _, err := NormalizeTelegramBotUsername(c.BotUsername); err != nil {
			return err
		}
	}
	config.GlobalConfig.Operations[key] = v
	return nil
}
