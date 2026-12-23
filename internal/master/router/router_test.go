package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"happyrelay/internal/master/config"
)

func TestRemovedMetricsEndpointDoesNotFallBackToSPA(t *testing.T) {
	publicDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(publicDir, "index.html"), []byte("console"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := SetupRouter(&config.Config{HTMLPath: publicDir})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /metrics status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestRemovedStandaloneProbePagesDoNotFallBackToSPA(t *testing.T) {
	publicDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(publicDir, "index.html"), []byte("console"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/tz.html", "/tz2.html"} {
		t.Run(path, func(t *testing.T) {
			r := SetupRouter(&config.Config{HTMLPath: publicDir})
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, path, nil)
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("GET %s status = %d, want %d", path, rec.Code, http.StatusNotFound)
			}
		})
	}
}

func TestRegistrationAndCaptchaEndpointsAreRemoved(t *testing.T) {
	r := SetupRouter(&config.Config{})
	for _, endpoint := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/auth/register"},
		{http.MethodGet, "/api/v1/auth/captcha/get"},
		{http.MethodPost, "/api/v1/auth/captcha/get"},
		{http.MethodPost, "/api/v1/auth/captcha/check"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(endpoint.method, endpoint.path, nil)
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s status = %d, want %d", endpoint.method, endpoint.path, rec.Code, http.StatusNotFound)
		}
	}
}

func TestPanelRoutesHaveNoAdminOrDeviceGroupCompatibilityAliases(t *testing.T) {
	r := SetupRouter(&config.Config{})
	for _, endpoint := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/admin/devicegroup"},
		{http.MethodGet, "/api/v1/user/devicegroup"},
		{http.MethodGet, "/api/v1/client/config"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(endpoint.method, endpoint.path, nil)
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s status = %d, want %d", endpoint.method, endpoint.path, rec.Code, http.StatusNotFound)
		}
	}

	for _, endpoint := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/panel/devicegroup"},
		{http.MethodGet, "/api/v1/panel/audit_logs"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(endpoint.method, endpoint.path, nil)
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("%s %s status = %d, want unauthenticated API envelope %d", endpoint.method, endpoint.path, rec.Code, http.StatusOK)
		}
	}
}
