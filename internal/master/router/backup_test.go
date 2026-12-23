package router

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"happyrelay/internal/master/config"
	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/model"
	"happyrelay/internal/master/service"
	"happyrelay/pkg/protocol"
)

func TestPanelBackupRoundTrip(t *testing.T) {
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
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(model.AutoMigrate(db))
	t.Setenv("PANEL_USER", "test-owner")
	must(model.BootstrapDefaultData(db, "test-pass"))
	var account model.User
	must(db.First(&account).Error)
	session := model.UserSession{UID: int64(account.ID), Token: "test-session", TokenExpire: time.Now().Add(time.Hour).Unix()}
	must(db.Create(&session).Error)
	r := SetupRouter(&config.Config{})
	call := func(endpoint string, data []byte, token string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/panel/backup/"+endpoint, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s: HTTP %d instead of %d, %.170s", endpoint, rec.Code, status, rec.Body.String())
		}
		return rec
	}
	for _, path := range []string{"export", "restore"} {
		rec := call(path, nil, "", http.StatusOK)
		if !strings.Contains(rec.Body.String(), `"code":401`) || rec.Header().Get("Content-Disposition") != "" {
			t.Fatalf("missing login check on %s", path)
		}
	}
	oversized := httptest.NewRequest(http.MethodPost, "/api/v1/panel/backup/restore", nil)
	oversized.ContentLength = middleware.MaxPanelBackupBytes + 1
	oversized.Header.Set("Authorization", "Bearer "+session.Token)
	oversized.Header.Set("Content-Type", "application/json")
	rejected := httptest.NewRecorder()
	r.ServeHTTP(rejected, oversized)
	if rejected.Code != http.StatusRequestEntityTooLarge {
		t.Fatal("oversized backup was not rejected before parsing")
	}
	export := func() ([]byte, service.PanelBackup) {
		t.Helper()
		rec := call("export", nil, session.Token, 200)
		if rec.Header().Get("Cache-Control") != "no-store" || !regexp.MustCompile(`^attachment; filename=happyrelay-backup-[0-9]{8}-[0-9]{6}[.]json$`).MatchString(rec.Header().Get("Content-Disposition")) {
			t.Fatal("missing download headers")
		}
		for _, secret := range []string{session.Token, account.Password, account.Username, "audit-secret"} {
			if strings.Contains(rec.Body.String(), secret) {
				t.Fatal("included private panel data")
			}
		}
		var backup service.PanelBackup
		must(json.Unmarshal(rec.Body.Bytes(), &backup))
		if backup.Format != "happyrelay" || backup.Version != 1 || backup.CreatedAt.IsZero() {
			t.Fatal("missing backup metadata")
		}
		return rec.Body.Bytes(), backup
	}
	empty, initial := export()
	if len(initial.Groups) != 2 || len(initial.Rules) != 0 {
		t.Fatal("unexpected initial backup")
	}
	const large int64 = 9007199254740993
	must(db.Model(&model.DeviceGroup{}).Where("id = ?", 1).Updates(map[string]any{"down_sec": 0, "traffic_used": large}).Error)
	rule := model.ForwardRule{ID: 23, UID: session.UID, Name: "sample-rule", Paused: true, ListenPort: 12221, DeviceGroupIn: 1, DeviceGroupOut: 2, Config: `{"dest":["example.org:443"],"protocol":"tcp"}`, TrafficUsed: large}
	streamID := strings.Repeat("a", 32)
	for _, row := range []any{
		&rule,
		&model.ForwardRuleFolder{ID: 5, Name: "my-rules", UID: session.UID},
		&model.ForwardRuleFolderRel{RuleID: 23, FolderID: 5},
		&model.DeviceGroupFolder{ID: 4, Name: "my-nodes"},
		&model.DeviceGroupFolderRel{DGID: 1, FolderID: 4, ShowOrder: 3},
		&model.Statistic{Type: "user_raw_traffic", Key: "1", Time: 1717286400, Number: large},
		&model.KV{Key: "traffic-owner-v1", Value: strings.Repeat("b", 32)},
		&model.TrafficStream{DeviceGroupID: 1, Stream: streamID, Through: 123},
		&model.AuditLog{Detail: "audit-secret"},
	} {
		must(db.Create(row).Error)
	}
	data, before := export()
	if len(before.Streams) != 1 || before.Streams[0].Through != 123 || len(before.Rules) != 1 || len(before.GroupLinks) != 1 || len(before.RuleLinks) != 1 || before.Statistics[0].Number != large {
		t.Fatal("lost data during export")
	}
	// A normal JSON restore can exceed the per-message control limit.
	padded := append(bytes.Repeat([]byte(" "), protocol.MaxControlBytes+1), data...)
	must(db.Model(&model.DeviceGroup{}).Where("id = ?", 1).Update("token", "different").Error)
	must(db.Model(&model.User{}).Where("id = ?", session.UID).Update("username", "new-name").Error)
	must(db.Create(&model.DeviceGroup{ID: 7, UID: session.UID, Token: "extra-token", Type: "in", Name: "later"}).Error)
	must(db.Model(&model.TrafficStream{}).Where("stream = ?", streamID).Update("through", 222).Error)
	must(db.Model(&rule).Update("name", "later-rule").Error)
	_, changed := export()
	// Validate before replacement and roll back errors after earlier tables have been replaced.
	call("restore", []byte("{}"), session.Token, 422)
	call("restore", bytes.Replace(data, []byte(`"version":1`), []byte(`"version":1,"unknown":true`), 1), session.Token, 400)
	call("restore", append(bytes.Clone(data), []byte("{}")...), session.Token, 400)
	call("restore", bytes.Replace(data, []byte(`"version":1`), []byte(`"version":99`), 1), session.Token, 422)
	call("restore", bytes.Replace(data, []byte(`"device_group_out":2`), []byte(`"device_group_out":27`), 1), session.Token, 422)
	call("restore", bytes.Replace(data, []byte(`"folder_id":5`), []byte(`"folder_id":99`), 1), session.Token, 422)
	must(db.Exec("CREATE TRIGGER block_stats BEFORE INSERT ON statistics BEGIN SELECT RAISE(ABORT, 'test failure'); END").Error)
	call("restore", data, session.Token, 422)
	must(db.Exec("DROP TRIGGER block_stats").Error)
	_, afterFailure := export()
	afterFailure.CreatedAt = changed.CreatedAt
	if !reflect.DeepEqual(afterFailure, changed) {
		t.Fatal("failed import changed panel data")
	}
	call("restore", padded, session.Token, 200)
	_, after := export()
	after.CreatedAt = before.CreatedAt
	before.Streams[0].Through = 222
	if !reflect.DeepEqual(after, before) {
		t.Fatal("restored data does not match original snapshot")
	}
	var current model.User
	must(db.First(&current).Error)
	if current.Username != "new-name" || current.Password != account.Password {
		t.Fatal("restore changed credentials")
	}
	var logs []model.AuditLog
	must(db.Find(&logs).Error)
	var restored, retained bool
	for _, row := range logs {
		if row.Action == "POST /panel/backup/restore" {
			restored = true
			if row.Detail != "" {
				t.Fatal("backup content in audit log")
			}
		}
		if row.Detail == "audit-secret" {
			retained = true
		}
	}
	if !restored || !retained {
		t.Fatal("missing audit records")
	}
	call("restore", empty, session.Token, 200)
	_, cleared := export()
	if len(cleared.Rules) != 0 || len(cleared.RuleLinks) != 0 || len(cleared.GroupFolders) != 0 || len(cleared.Statistics) != 0 {
		t.Fatal("empty lists did not replace existing records")
	}
}
