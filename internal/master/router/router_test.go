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
