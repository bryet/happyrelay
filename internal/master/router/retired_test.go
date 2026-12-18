package router

import (
	"hyperrelay/internal/master/config"
	"hyperrelay/internal/master/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRetiredAPIsRejectEveryCallerAndMethodWithoutWrites(t *testing.T) {
	db, err := model.InitDB(":memory:", false)
	if err != nil {
		t.Fatal(err)
	}
	if err = model.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	router := SetupRouter(&config.Config{HTMLPath: t.TempDir()})
	paths := []string{"/payment/epay/notify", "/payment/epay/return", "/payment/epusdt/notify", "/user/shop/purchase", "/user/shop/order/old/cancel", "/user/aff/deposit", "/user/renew", "/user/update_column", "/admin/shop/plan", "/admin/user/1/forward", "/admin/usergroup/reorder", "/admin/kv/site_info", "/admin/statistic", "/admin/aff/log", "/admin/forward/batch_update", "/user/devicegroup/looking_glass"}
	before, _ := db.Migrator().GetTables()
	for _, path := range paths {
		for _, token := range []string{"", "user-token", "admin-token"} {
			for _, method := range []string{"GET", "POST", "PUT", "DELETE"} {
				req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(`{"amount":100}`))
				req.Header.Set("Token", token)
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				if w.Code != http.StatusGone || strings.Contains(w.Body.String(), "success") {
					t.Fatal(path, method, w.Code, w.Body.String())
				}
			}
		}
	}
	after, _ := db.Migrator().GetTables()
	if strings.Join(before, ",") != strings.Join(after, ",") {
		t.Fatal("retired API changed schema")
	}
	var n int64
	db.Model(&model.User{}).Count(&n)
	if n != 0 {
		t.Fatal("retired API created identity")
	}
}
