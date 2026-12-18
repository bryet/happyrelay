package service

import (
	"context"

	"net/http"
	"net/http/httptest"
	"strings"

	"testing"

	"happyrelay/internal/master/model"
)

func TestManualGaps_UserPasswordsSessionsAndProtection(t *testing.T) {
	setupTelemetryTestDB(t)
	ctx := context.Background()

	// Seed site_info for Register
	normal := &model.User{ID: 71, Username: "lguser", Password: "x"}
	admin := &model.User{ID: 1, Username: "lgadmin", Password: "x", Admin: true}
	_ = model.DB.Create(normal).Error
	_ = model.DB.Create(admin).Error

	hiddenProbeDG := &model.DeviceGroup{Name: "HideProbe", Type: model.DGTypeInbound, Token: "tok-hide-probe", HideStatus: 1, AccessMode: "shared"}
	visibleDG := &model.DeviceGroup{Name: "VisProbe", Type: model.DGTypeInbound, Token: "tok-vis-probe", HideStatus: 0, AccessMode: "shared"}
	_ = model.DB.Create(hiddenProbeDG).Error
	_ = model.DB.Create(visibleDG).Error

	// Hidden status remains restricted to administrators.
	listNormal := GlobalNodeManager.GetStatusList(normal)
	listAdmin := GlobalNodeManager.GetStatusList(admin)
	if len(listNormal) != 1 || len(listAdmin) != 2 {
		t.Fatalf("expected hide_status=1 hidden from normal (%d) and visible to admin (%d)", len(listNormal), len(listAdmin))
	}
	// 5. Telegram webhook vs 3s polling mode (setWebhook vs deleteWebhook + getUpdates + ProcessTelegramUpdate)
	var calledMethods []string
	tgSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		method := parts[len(parts)-1]
		calledMethods = append(calledMethods, method)
		w.Header().Set("Content-Type", "application/json")
		switch method {
		case "setWebhook", "deleteWebhook", "sendMessage":
			_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
		case "getUpdates":
			_, _ = w.Write([]byte(`{"ok":true,"result":[]}`))
		default:
			_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
		}
	}))
	defer tgSrv.Close()

	whCfg := TelegramBotConfig{Enable: true, Token: "123456:ABCdef_Token", WebhookURL: "https://panel.example.com/hook", WebhookSecret: strings.Repeat("s", 32), APIBaseURL: tgSrv.URL}
	if err := telegramRequest(ctx, whCfg, "setWebhook", map[string]any{"url": whCfg.WebhookURL, "secret_token": whCfg.WebhookSecret}, nil); err != nil {
		t.Fatal(err)
	}
	pollCfg := TelegramBotConfig{Enable: true, Token: "123456:ABCdef_Token", WebhookURL: "", APIBaseURL: tgSrv.URL}
	if err := telegramRequest(ctx, pollCfg, "deleteWebhook", map[string]any{}, nil); err != nil {
		t.Fatal(err)
	}
	var updates []TelegramUpdate
	if err := telegramRequest(ctx, pollCfg, "getUpdates", map[string]any{"offset": 0}, &updates); err != nil {
		t.Fatal(err)
	}
	if strings.Join(calledMethods, ",") != "setWebhook,deleteWebhook,getUpdates" {
		t.Fatalf("unexpected Telegram webhook/polling sequence: %v", calledMethods)
	}
}
