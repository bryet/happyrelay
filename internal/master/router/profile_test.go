package router

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"happyrelay/internal/master/config"
	"happyrelay/internal/master/model"
)

func TestPanelCredentialChangesRequireLogin(t *testing.T) {
	previous := model.DB
	db, err := model.InitDB(":memory:", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		model.DB = previous
		if conn, err := db.DB(); err == nil {
			_ = conn.Close()
		}
	})
	if err := model.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	const password = "local-test-password"
	t.Setenv("PANEL_USER", "")
	t.Setenv("PANEL_PASS", password)
	if err := model.BootstrapDefaultData(db, ""); err != nil {
		t.Fatal(err)
	}
	var original model.User
	if err := db.First(&original).Error; err != nil || original.Username != "admin" {
		t.Fatalf("expected the default admin username, err = %v", err)
	}
	r := SetupRouter(&config.Config{})
	call := func(path, token string, body map[string]string, code int) json.RawMessage {
		t.Helper()
		method := http.MethodPost
		if body == nil {
			method = http.MethodGet
		}
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var reply struct {
			Code int
			Data json.RawMessage
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil || rec.Code != http.StatusOK || reply.Code != code {
			t.Fatalf("%s: HTTP %d, code %d, want %d, err = %v", path, rec.Code, reply.Code, code, err)
		}
		return reply.Data
	}
	login := func(username, password string, code int) string {
		t.Helper()
		data := call("/auth/login", "", map[string]string{"username": username, "password": password}, code)
		var token string
		if code == 0 && (json.Unmarshal(data, &token) != nil || token == "") {
			t.Fatal("login did not return a session")
		}
		return token
	}
	token := login("admin", password, 0)
	other := login("admin", password, 0)
	const rename = "/user/change_username"
	call(rename, "", map[string]string{"new_username": "owner", "current_password": password}, 401)
	for _, bad := range []string{" ", "admin", "a\nb", strings.Repeat("a", 256)} {
		call(rename, token, map[string]string{"new_username": bad, "current_password": password}, -1)
	}
	call(rename, token, map[string]string{"new_username": "owner", "current_password": "wrong"}, -1)
	call(rename, token, map[string]string{"new_username": "owner"}, -1)
	var current model.User
	if err := db.First(&current).Error; err != nil || current.Username != original.Username {
		t.Fatalf("invalid request changed the account, err = %v", err)
	}
	call("/user/info", other, nil, 0)
	data := call(rename, token, map[string]string{"new_username": "  新用户  ", "current_password": password}, 0)
	var renamed struct{ Username string }
	if err := json.Unmarshal(data, &renamed); err != nil || renamed.Username != "新用户" {
		t.Fatalf("invalid rename result, err = %v", err)
	}
	call("/user/info", token, nil, 401)
	call("/user/info", other, nil, 401)
	login("admin", password, -1)
	token = login(renamed.Username, password, 0)
	// The initial environment may still be set during a restart.
	t.Setenv("PANEL_USER", "admin")
	if err := model.BootstrapDefaultData(db, ""); err != nil {
		t.Fatal(err)
	}
	var info model.User
	if err := json.Unmarshal(call("/user/info", token, nil, 0), &info); err != nil || info.ID != original.ID || info.Username != renamed.Username {
		t.Fatalf("normal restart did not retain the new session and original ID, err = %v", err)
	}

	const reset = "/user/reset_password"
	const newPassword = "chosen-test-password"
	other = login(renamed.Username, password, 0)
	call(reset, token, map[string]string{"old_password": "wrong", "new_password": newPassword}, -1)
	call("/user/info", other, nil, 0)
	if data := call(reset, token, map[string]string{"old_password": password, "new_password": newPassword}, 0); len(data) != 0 {
		t.Fatal("a manually chosen password should not be returned")
	}
	call("/user/info", token, nil, 401)
	call("/user/info", other, nil, 401)
	login(renamed.Username, password, -1)
	token = login(renamed.Username, newPassword, 0)

	var generated struct{ Password string }
	data = call(reset, token, map[string]string{"current_password": newPassword, "new_password": ""}, 0)
	if err := json.Unmarshal(data, &generated); err != nil || generated.Password == "" {
		t.Fatalf("missing generated password, err = %v", err)
	}
	call("/user/info", token, nil, 401)
	token = login(renamed.Username, generated.Password, 0)
	if err := model.BootstrapDefaultData(db, "replacement-password"); err != nil {
		t.Fatal(err)
	}
	call("/user/info", token, nil, 401)
	login(renamed.Username, "replacement-password", 0)
	var groups []model.DeviceGroup
	if err := db.Find(&groups).Error; err != nil || len(groups) != 2 || groups[0].UID != int64(original.ID) || groups[1].UID != int64(original.ID) {
		t.Fatalf("default nodes did not retain the original owner, err = %v", err)
	}
}
