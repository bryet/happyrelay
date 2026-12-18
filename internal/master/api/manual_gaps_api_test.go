package api

import (
	"bytes"
	"context"
	"encoding/json"
	"hyperrelay/internal/master/config"

	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hyperrelay/internal/master/model"
	"hyperrelay/internal/master/service"
	"hyperrelay/pkg/cache"

	"github.com/gin-gonic/gin"
	"github.com/wenlng/go-captcha/captcha"
)

func setupManualGapsAPIDB(t *testing.T) *model.User {
	originalDeployment := config.GlobalConfig
	config.GlobalConfig.Operations = nil
	t.Cleanup(func() { config.GlobalConfig = originalDeployment })
	t.Helper()
	gin.SetMode(gin.TestMode)
	prevDB := model.DB
	prevCache := cache.GlobalCache
	db, err := model.InitDB(filepath.Join(t.TempDir(), "api_gaps.db"), false)
	if err != nil {
		t.Fatal(err)
	}
	mem := cache.NewCache(cache.Config{})
	cache.SetGlobalCacheForTest(mem)
	service.DefaultConfigService.InvalidateCache()

	t.Cleanup(func() {
		service.DefaultConfigService.InvalidateCache()
		model.DB = prevDB
		cache.SetGlobalCacheForTest(prevCache)
		pool, _ := db.DB()
		_ = pool.Close()
	})
	if err := model.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	model.DB = db
	admin := &model.User{ID: 1, Username: "apiadmin", Password: "x", Admin: true}
	if err := db.Create(admin).Error; err != nil {
		t.Fatal(err)
	}
	return admin
}

func TestManualGapsAPI_TelegramWebhookHandlerAndDerivedSecret(t *testing.T) {
	setupManualGapsAPIDB(t)
	ctx := context.Background()

	// Empty webhook_secret auto-derives a valid secret from token
	if err := setDeploymentConfig(ctx, "telegram-bot-config", []byte(`{"enable":true,"token":"123456:AutoSecretToken"}`)); err != nil {
		t.Fatal(err)
	}
	secret, err := service.DefaultNotifyService.GetTelegramWebhookSecret(ctx)
	if err != nil || len(secret) < 32 {
		t.Fatalf("expected auto-derived >=32 char webhook secret, got len=%d err=%v", len(secret), err)
	}

	u := &model.User{ID: 21, Username: "tgbinduser", Password: "x"}
	_ = model.DB.Create(u).Error
	bindMsg, err := service.DefaultNotifyService.RequestTelegramBind(ctx, u.ID, false)
	if err != nil || !bytes.Contains([]byte(bindMsg), []byte("/bind ")) {
		t.Fatalf("RequestTelegramBind failed: %q err=%v", bindMsg, err)
	}
	idx := bytes.Index([]byte(bindMsg), []byte("/bind "))
	cmd := bindMsg[idx:]

	r := gin.New()
	r.GET("/api/v1/guest/telegram/webhook", HandleTelegramWebhook)
	r.POST("/api/v1/guest/telegram/webhook", HandleTelegramWebhook)

	// GET health check
	wGet := httptest.NewRecorder()
	r.ServeHTTP(wGet, httptest.NewRequest(http.MethodGet, "/api/v1/guest/telegram/webhook", nil))
	if wGet.Code != http.StatusOK {
		t.Fatalf("expected 200 on webhook GET, got %d", wGet.Code)
	}

	payload, _ := json.Marshal(map[string]any{
		"update_id": 1,
		"message": map[string]any{
			"from": map[string]any{"id": 998877, "is_bot": false},
			"chat": map[string]any{"id": 998877, "type": "private"},
			"text": cmd,
		},
	})

	// Bad secret -> 403
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/guest/telegram/webhook", bytes.NewReader(payload))
	reqBad.Header.Set("X-Telegram-Bot-Api-Secret-Token", "wrong-secret")
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on wrong secret, got %d", wBad.Code)
	}

	// Valid secret -> binds telegram_id=998877
	reqOK := httptest.NewRequest(http.MethodPost, "/api/v1/guest/telegram/webhook", bytes.NewReader(payload))
	reqOK.Header.Set("X-Telegram-Bot-Api-Secret-Token", secret)
	wOK := httptest.NewRecorder()
	r.ServeHTTP(wOK, reqOK)
	if wOK.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid webhook bind, got %d %s", wOK.Code, wOK.Body.String())
	}
	var bound model.User
	_ = model.DB.First(&bound, u.ID).Error
	if bound.TelegramID != 998877 {
		t.Fatalf("expected telegram_id=998877, got %d", bound.TelegramID)
	}
}

func TestManualGapsAPI_PaymentValidationRetired410AndCaptcha15px(t *testing.T) {
	setupManualGapsAPIDB(t)

	r := gin.New()
	r.POST("/retired", func(c *gin.Context) { c.AbortWithStatusJSON(410, gin.H{"code": 410}) })
	r.POST("/captcha/check", HandleCheckCaptcha)

	w410 := httptest.NewRecorder()
	r.ServeHTTP(w410, httptest.NewRequest(http.MethodPost, "/retired", nil))
	if w410.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone, got %d", w410.Code)
	}

	// 2. Captcha padding=15 boundary: newDx=100, newWidth=20+2*15=50 -> x<=150 passes, x=151 fails
	fixture := map[int]captcha.CharDot{
		0: {Index: 0, Dx: 100, Dy: 100, Width: 20, Height: 20},
	}
	if err := cache.GlobalCache.Set(context.Background(), "captcha:edge-fail", fixture, time.Minute); err != nil {
		t.Fatal(err)
	}
	failBody, _ := json.Marshal(map[string]string{"key": "edge-fail", "dots": "151,110"})
	reqFail := httptest.NewRequest(http.MethodPost, "/captcha/check", bytes.NewReader(failBody))
	reqFail.Header.Set("Content-Type", "application/json")
	wFail := httptest.NewRecorder()
	r.ServeHTTP(wFail, reqFail)
	var outFail map[string]any
	_ = json.Unmarshal(wFail.Body.Bytes(), &outFail)
	if outFail["code"] == float64(0) {
		t.Fatalf("expected 151 (outside padding=15 bound 150) to fail captcha check, got %v", outFail)
	}

	if err := cache.GlobalCache.Set(context.Background(), "captcha:edge-pass", fixture, time.Minute); err != nil {
		t.Fatal(err)
	}
	passBody, _ := json.Marshal(map[string]string{"key": "edge-pass", "dots": "150,110"})
	reqPass := httptest.NewRequest(http.MethodPost, "/captcha/check", bytes.NewReader(passBody))
	reqPass.Header.Set("Content-Type", "application/json")
	wPass := httptest.NewRecorder()
	r.ServeHTTP(wPass, reqPass)
	var outPass map[string]any
	_ = json.Unmarshal(wPass.Body.Bytes(), &outPass)
	if outPass["code"] != float64(0) {
		t.Fatalf("expected 14px offset (<=15px) to pass captcha check, got %v", outPass)
	}
}

func TestManualGapsAPI_TelegramBotPublicHandleRedaction(t *testing.T) {
	setupManualGapsAPIDB(t)

	if err := setDeploymentConfig(context.Background(), "telegram-bot-config", []byte(`{
		"enable": true,
		"token": "123456:SECRET_TOKEN_DO_NOT_LEAK",
		"webhook_secret": "supersecretwebhookvalue1234567890",
		"bot_username": "https://t.me/OurHyperRelayBot?start=1"
	}`)); err != nil {
		t.Fatalf("PutKV telegram-bot-config failed: %v", err)
	}
	if err := setDeploymentConfig(context.Background(), "telegram-bot-config", []byte(`{"enable":true,"bot_username":"bad user"}`)); err == nil {
		t.Fatal("expected invalid bot_username to be rejected")
	}

	r := gin.New()
	r.GET("/guest/kv/:key", HandleGuestKV)
	r.GET("/user/kv/:key", HandleUserKV)

	wGuest := httptest.NewRecorder()
	r.ServeHTTP(wGuest, httptest.NewRequest(http.MethodGet, "/guest/kv/telegram_bot", nil))
	if wGuest.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on guest /kv/telegram_bot, got %d", wGuest.Code)
	}

	wUser := httptest.NewRecorder()
	r.ServeHTTP(wUser, httptest.NewRequest(http.MethodGet, "/user/kv/telegram_bot", nil))
	if wUser.Code != http.StatusOK {
		t.Fatalf("expected 200 on user /kv/telegram_bot, got %d", wUser.Code)
	}
	body := wUser.Body.String()
	if strings.Contains(body, "SECRET_TOKEN_DO_NOT_LEAK") || strings.Contains(body, "supersecretwebhookvalue") {
		t.Fatalf("secret leaked in user /kv/telegram_bot response: %s", body)
	}
	var out struct {
		Code int    `json:"code"`
		Data string `json:"data"`
	}
	if err := json.Unmarshal(wUser.Body.Bytes(), &out); err != nil || out.Code != 0 {
		t.Fatalf("unexpected reply: %s", body)
	}
	var pub struct {
		Enable      bool   `json:"enable"`
		BotUsername string `json:"bot_username"`
	}
	if err := json.Unmarshal([]byte(out.Data), &pub); err != nil {
		t.Fatalf("invalid nested json: %q err=%v", out.Data, err)
	}
	if !pub.Enable || pub.BotUsername != "OurHyperRelayBot" {
		t.Fatalf("unexpected public bot info: %+v", pub)
	}
}
