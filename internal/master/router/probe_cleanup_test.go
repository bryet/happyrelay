package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"happyrelay/internal/master/config"
	"happyrelay/internal/master/model"
)

func TestProbeCleanupPreservesUndeployedDefaults(t *testing.T) {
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
	t.Setenv("PANEL_USER", "panel")
	if err := model.BootstrapDefaultData(db, "local-test-password"); err != nil {
		t.Fatal(err)
	}
	var before, after []model.DeviceGroup
	if err := db.Order("id").Find(&before).Error; err != nil || len(before) != 2 {
		t.Fatalf("default nodes = %d, err = %v", len(before), err)
	}
	session := model.UserSession{UID: before[0].UID, Token: "test-session", TokenExpire: time.Now().Add(time.Hour).Unix()}
	if err := db.Create(&session).Error; err != nil {
		t.Fatal(err)
	}
	r := SetupRouter(&config.Config{})
	for _, tc := range []struct {
		path  string
		login bool
		code  int
	}{
		{"/kick/offline", false, 401},
		{"/kick/offline/node-1-test", false, 401},
		{"/kick/offline", true, 0},
		{"/kick/offline/node-1-test", true, 0},
		{"/kick/offline/invalid", true, 409},
		{"/kick/node-1-test", true, 409},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/system/node"+tc.path, nil)
		if tc.login {
			req.Header.Set("Token", session.Token)
		}
		r.ServeHTTP(rec, req)
		var reply struct {
			Code int
			Data struct{ Count *int }
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil || reply.Code != tc.code {
			t.Fatalf("%s, login=%v: %s", tc.path, tc.login, rec.Body.String())
		}
		if tc.code == 0 && (reply.Data.Count == nil || *reply.Data.Count != 0) {
			t.Fatalf("%s: expected zero removed, got %s", tc.path, rec.Body.String())
		}
	}
	if err := db.Order("id").Find(&after).Error; err != nil || len(after) != len(before) {
		t.Fatalf("remaining nodes = %d, err = %v", len(after), err)
	}
	for i, node := range after {
		if node.ID != before[i].ID || node.Token != before[i].Token || node.HideStatus != 0 {
			t.Fatalf("cleanup changed default node %d", i)
		}
	}
}
