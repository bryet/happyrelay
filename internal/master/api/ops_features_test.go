package api_test

import (
	"bytes"
	"context"

	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"hyperrelay/internal/master/config"
	"hyperrelay/internal/master/middleware"
	"hyperrelay/internal/master/model"
	"hyperrelay/internal/master/router"
	"hyperrelay/internal/master/service"

	"github.com/gin-gonic/gin"
)

func setupOpsFeatureTestEnv(t *testing.T) (*gin.Engine, string, string, uint, uint) {
	originalDeployment := config.GlobalConfig
	config.GlobalConfig.Operations = nil
	t.Cleanup(func() { config.GlobalConfig = originalDeployment })
	t.Helper()
	gin.SetMode(gin.TestMode)
	dbFile := filepath.Join(t.TempDir(), "ops_test.db")
	db, err := model.InitDB("sqlite3://"+dbFile, false)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := model.AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}
	service.DefaultConfigService.InvalidateCache()
	if err := model.BootstrapDefaultData(db, "AdminPass123!"); err != nil {
		t.Fatalf("BootstrapDefaultData: %v", err)
	}

	var admin model.User
	if err := db.Where("admin = ?", true).First(&admin).Error; err != nil {
		t.Fatalf("find admin: %v", err)
	}

	hash, err := middleware.HashPassword("UserPass123!")
	if err != nil {
		t.Fatalf("hash user password: %v", err)
	}
	user := model.User{
		Username: "opsuser",
		Password: hash,

		TelegramID: 778899,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	eng := router.SetupRouter(&config.Config{
		Listen:         "127.0.0.1:0",
		DatabasePath:   "sqlite3://" + dbFile,
		DisableQueue:   true,
		TrustedProxies: []string{"127.0.0.1"},
	})

	login := func(u, p string) string {
		body, _ := json.Marshal(map[string]string{"username": u, "password": p})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		eng.ServeHTTP(w, req)
		var resp struct {
			Code int    `json:"code"`
			Data string `json:"data"`
			Msg  string `json:"msg"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.Code != 0 || resp.Data == "" {
			t.Fatalf("login %s failed: status=%d body=%s", u, w.Code, w.Body.String())
		}
		return resp.Data
	}

	return eng, login(admin.Username, "AdminPass123!"), login(user.Username, "UserPass123!"), admin.ID, user.ID
}

func doJSONReq(t *testing.T, eng *gin.Engine, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	eng.ServeHTTP(w, req)
	return w
}

func TestOps_TOTP2FALoginRecoveryAndAdminReset(t *testing.T) {
	eng, _, userTok, _, _ := setupOpsFeatureTestEnv(t)

	// 1. Setup TOTP
	wSetup := doJSONReq(t, eng, http.MethodPost, "/api/v1/user/2fa/setup", userTok, nil)
	var setupResp struct {
		Code int `json:"code"`
		Data struct {
			Secret     string `json:"secret"`
			OTPAuthURI string `json:"otpauth_uri"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wSetup.Body.Bytes(), &setupResp); err != nil || setupResp.Code != 0 || setupResp.Data.Secret == "" {
		t.Fatalf("2fa setup failed: %s", wSetup.Body.String())
	}
	if !strings.HasPrefix(setupResp.Data.OTPAuthURI, "otpauth://totp/") {
		t.Fatalf("unexpected otpauth uri: %s", setupResp.Data.OTPAuthURI)
	}

	// 2. Bad code rejected on enable
	wBadEn := doJSONReq(t, eng, http.MethodPost, "/api/v1/user/2fa/enable", userTok, map[string]string{"code": "000000"})
	if strings.Contains(wBadEn.Body.String(), `"code":0`) {
		t.Fatalf("invalid TOTP code should not enable 2FA")
	}

	// 3. Valid TOTP enables 2FA and returns 8 recovery codes
	code, err := service.TOTPCode(setupResp.Data.Secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	wEn := doJSONReq(t, eng, http.MethodPost, "/api/v1/user/2fa/enable", userTok, map[string]string{"code": code})
	var enResp struct {
		Code int `json:"code"`
		Data struct {
			RecoveryCodes []string `json:"recovery_codes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(wEn.Body.Bytes(), &enResp); err != nil || enResp.Code != 0 || len(enResp.Data.RecoveryCodes) != 8 {
		t.Fatalf("2fa enable failed: %s", wEn.Body.String())
	}

	// 4. Login without TOTP -> code 4020 + totp_required=true
	wReq := doJSONReq(t, eng, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "opsuser", "password": "UserPass123!",
	})
	if !strings.Contains(wReq.Body.String(), `"code":4020`) || !strings.Contains(wReq.Body.String(), `"totp_required":true`) {
		t.Fatalf("expected totp_required challenge, got %s", wReq.Body.String())
	}

	// 5. Login with valid TOTP -> succeeds
	wLoginTOTP := doJSONReq(t, eng, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "opsuser", "password": "UserPass123!", "totp_code": code,
	})
	if !strings.Contains(wLoginTOTP.Body.String(), `"code":0`) {
		t.Fatalf("login with valid TOTP failed: %s", wLoginTOTP.Body.String())
	}

	// 6. Login with recovery code -> succeeds once, replay fails
	recCode := enResp.Data.RecoveryCodes[0]
	wRec1 := doJSONReq(t, eng, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "opsuser", "password": "UserPass123!", "totp_code": recCode,
	})
	if !strings.Contains(wRec1.Body.String(), `"code":0`) {
		t.Fatalf("login with recovery code failed: %s", wRec1.Body.String())
	}
	wRec2 := doJSONReq(t, eng, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "opsuser", "password": "UserPass123!", "totp_code": recCode,
	})
	if strings.Contains(wRec2.Body.String(), `"code":0`) {
		t.Fatalf("replayed recovery code MUST fail, got %s", wRec2.Body.String())
	}

	// 7. Admin reset 2FA -> disables 2FA and allows password-only login again
	wReset := doJSONReq(t, eng, http.MethodPost, "/api/v1/user/2fa/disable", userTok, map[string]string{"password": "UserPass123!", "code": code})
	if !strings.Contains(wReset.Body.String(), `"code":0`) {
		t.Fatalf("admin reset 2fa failed: %s", wReset.Body.String())
	}
	wPlain := doJSONReq(t, eng, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "opsuser", "password": "UserPass123!",
	})
	if !strings.Contains(wPlain.Body.String(), `"code":0`) {
		t.Fatalf("login after admin reset 2fa failed: %s", wPlain.Body.String())
	}
}

func jsonNumber(id uint) string {
	b, _ := json.Marshal(id)
	return string(b)
}

func TestOps_TelegramSelfServicePasswordReset(t *testing.T) {
	eng, _, userTok, _, _ := setupOpsFeatureTestEnv(t)

	var mu sync.Mutex
	var sentText string
	mockTG := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		if txt, ok := body["text"].(string); ok {
			sentText = txt
		}
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "result": map[string]interface{}{"message_id": 1}})
	}))
	defer mockTG.Close()

	// Enable Telegram Bot pointing to mockTG
	wCfg := configureOps(t, "telegram-bot-config", map[string]interface{}{
		"enable":       true,
		"token":        "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11",
		"api_base_url": mockTG.URL,
	})
	if !strings.Contains(wCfg.Body.String(), `"code":0`) {
		t.Fatalf("configure telegram bot failed: %s", wCfg.Body.String())
	}

	// Request password reset code
	wReq := doJSONReq(t, eng, http.MethodPost, "/api/v1/auth/password/reset-request", "", map[string]string{"username": "opsuser"})
	if !strings.Contains(wReq.Body.String(), `"code":0`) {
		t.Fatalf("reset-request failed: %s", wReq.Body.String())
	}

	mu.Lock()
	txt := sentText
	mu.Unlock()
	m := regexp.MustCompile(`\b(\d{6})\b`).FindStringSubmatch(txt)
	if len(m) != 2 {
		t.Fatalf("expected 6-digit code in TG message, got %q", txt)
	}
	code := m[1]

	// Confirm reset with new password
	wConf := doJSONReq(t, eng, http.MethodPost, "/api/v1/auth/password/reset-confirm", "", map[string]string{
		"username":     "opsuser",
		"code":         code,
		"new_password": "NewStrongPass456!",
	})
	if !strings.Contains(wConf.Body.String(), `"code":0`) {
		t.Fatalf("reset-confirm failed: %s", wConf.Body.String())
	}

	// Old session token MUST be revoked (code 401 + logout:true)
	wOldSess := doJSONReq(t, eng, http.MethodGet, "/api/v1/user/info", userTok, nil)
	if !strings.Contains(wOldSess.Body.String(), `"code":401`) || !strings.Contains(wOldSess.Body.String(), `"logout":true`) {
		t.Fatalf("old session token should be revoked after reset, got %d %s", wOldSess.Code, wOldSess.Body.String())
	}

	// New password MUST log in cleanly
	wNewLogin := doJSONReq(t, eng, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "opsuser", "password": "NewStrongPass456!",
	})
	if !strings.Contains(wNewLogin.Body.String(), `"code":0`) {
		t.Fatalf("login with new password failed: %s", wNewLogin.Body.String())
	}
}

func TestOps_AdminAuditLogAndRedaction(t *testing.T) {
	eng, adminTok, _, _, _ := setupOpsFeatureTestEnv(t)
	w := doJSONReq(t, eng, http.MethodPut, "/api/v1/admin/devicegroup", adminTok, map[string]interface{}{"name": "audit-check-node", "type": "in", "access_mode": "shared", "token": "SUPER-SECRET-NODE-TOKEN-999"})
	if !strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatal(w.Body.String())
	}
	logs := doJSONReq(t, eng, http.MethodGet, "/api/v1/admin/audit_logs", adminTok, nil).Body.String()
	if !strings.Contains(logs, "audit-check-node") || strings.Contains(logs, "SUPER-SECRET-NODE-TOKEN-999") || !strings.Contains(logs, "[REDACTED]") {
		t.Fatal(logs)
	}
}

func TestOps_AutoBackupRotationAndPrometheusMetrics(t *testing.T) {
	eng, adminTok, _, _, _ := setupOpsFeatureTestEnv(t)

	// 1. Metrics disabled by default -> 404
	wDis := doJSONReq(t, eng, http.MethodGet, "/metrics", "", nil)
	if wDis.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when metrics disabled, got %d", wDis.Code)
	}

	// 2. Enable metrics with secret token -> 401 without token, 200 with Bearer or ?token=
	const tok = "prom-scrape-secret-token-2026"
	_ = configureOps(t, "metrics_config", map[string]interface{}{
		"enable": true, "token": tok,
	})
	if wUnauth := doJSONReq(t, eng, http.MethodGet, "/metrics", "", nil); wUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", wUnauth.Code)
	}
	if wBad := doJSONReq(t, eng, http.MethodGet, "/metrics?token=wrong", "", nil); wBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with wrong token, got %d", wBad.Code)
	}
	wBearer := doJSONReq(t, eng, http.MethodGet, "/metrics", tok, nil)
	if wBearer.Code != http.StatusOK || !strings.Contains(wBearer.Body.String(), "hyperrelay_users_total 2") ||
		!strings.Contains(wBearer.Body.String(), "hyperrelay_build_info{") {
		t.Fatalf("unexpected metrics response: %d %s", wBearer.Code, wBearer.Body.String())
	}
	wQuery := doJSONReq(t, eng, http.MethodGet, "/metrics?token="+tok, "", nil)
	if wQuery.Code != http.StatusOK || !strings.Contains(wQuery.Body.String(), "hyperrelay_nodes_online ") {
		t.Fatalf("unexpected query-token metrics response: %d %s", wQuery.Code, wQuery.Body.String())
	}

	// 3. Configure Auto-Backup keep_count=2 and verify VACUUM INTO + rotation + API endpoints
	backupDir := filepath.Join(t.TempDir(), "bk")
	_ = configureOps(t, "auto_backup_config", map[string]interface{}{
		"enable":         true,
		"interval_hours": 1,
		"keep_count":     2,
		"backup_dir":     backupDir,
	})

	// Seed 2 older auto backup files + run 2 new ones -> only 2 auto files should survive
	_ = os.MkdirAll(backupDir, 0o700)
	for i, name := range []string{"hyperrelay-auto-20260101-010101.db", "hyperrelay-auto-20260102-010101.db"} {
		p := filepath.Join(backupDir, name)
		_ = os.WriteFile(p, []byte("old"), 0o600)
		ts := time.Now().Add(-time.Duration(48-i*10) * time.Hour)
		_ = os.Chtimes(p, ts, ts)
	}
	if _, err := service.RunDatabaseBackup(context.Background(), "auto"); err != nil {
		t.Fatalf("RunDatabaseBackup(auto) failed: %v", err)
	}
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		t.Fatal(err)
	}
	autoCount := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "hyperrelay-auto-") {
			autoCount++
		}
	}
	if autoCount != 2 {
		t.Fatalf("expected rotation to keep exactly 2 auto backups, got %d", autoCount)
	}

	// Trigger manual backup via API + list backups
	wNow := doJSONReq(t, eng, http.MethodPost, "/api/v1/admin/backup/now", adminTok, nil)
	if !strings.Contains(wNow.Body.String(), `"code":0`) || !strings.Contains(wNow.Body.String(), "hyperrelay-manual-") {
		t.Fatalf("manual backup API failed: %s", wNow.Body.String())
	}
	wList := doJSONReq(t, eng, http.MethodGet, "/api/v1/admin/backup/list", adminTok, nil)
	if !strings.Contains(wList.Body.String(), "hyperrelay-manual-") {
		t.Fatalf("backup list missing manual backup: %s", wList.Body.String())
	}
}

func configureOps(t *testing.T, key string, value interface{}) *httptest.ResponseRecorder {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var valueObj interface{}
	if err = json.Unmarshal(data, &valueObj); err != nil {
		t.Fatal(err)
	}
	if config.GlobalConfig.Operations == nil {
		config.GlobalConfig.Operations = map[string]interface{}{}
	}
	config.GlobalConfig.Operations[key] = valueObj
	w := httptest.NewRecorder()
	w.Write([]byte(`{"code":0}`))
	return w
}
