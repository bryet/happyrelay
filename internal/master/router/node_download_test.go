package router

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"happyrelay/internal/master/config"
	"happyrelay/pkg/protocol"
)

func TestMasterServesNodeDistributionDirectory(t *testing.T) {
	root := t.TempDir()
	download := filepath.Join(root, "download")
	if err := os.MkdirAll(download, 0755); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		protocol.NodeReleaseName("amd64"): []byte("\x7fELF\x00amd64-node"),
		protocol.NodeReleaseName("arm64"): []byte("\x7fELF\x00arm64-node"),
		"node_linux_amd64.sig":            []byte("amd64-signature"),
		"node_linux_arm64.sig":            []byte("arm64-signature"),
		"release-signing.pub":             []byte("public-key"),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(download, name), content, 0644); err != nil {
			t.Fatal(err)
		}
	}
	engine := SetupRouter(&config.Config{HTMLPath: root})
	for name, expected := range files {
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/download/"+name, nil))
		if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), expected) {
			t.Fatalf("master download %s returned status %d or different bytes", name, response.Code)
		}
	}
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/download/node_linux_missing", nil))
	if response.Code != http.StatusNotFound {
		t.Fatal("missing Node binary must not return a successful console page")
	}
}
