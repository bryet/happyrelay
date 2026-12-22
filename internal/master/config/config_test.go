package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigRejectsRemovedOperationsKeys(t *testing.T) {
	for _, key := range []string{"telegram-bot-config", "metrics_config"} {
		t.Run(key, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yml")
			data := []byte("operations:\n  " + key + ": {}\n")
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}

			_, err := LoadConfig(path)
			if err == nil || !strings.Contains(err.Error(), "unsupported operations key") {
				t.Fatalf("LoadConfig() error = %v, want unsupported operations key", err)
			}
		})
	}
}
