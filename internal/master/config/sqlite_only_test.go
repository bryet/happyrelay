package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigSQLiteOnly(t *testing.T) {
	previous := GlobalConfig
	t.Cleanup(func() { GlobalConfig = previous })
	for _, dsn := range []string{"sqlite3://data.db", "file:data.db?mode=rwc", ":memory:", "mysql://user:private-password@tcp(localhost:3306)/db", "postgres://localhost/db"} {
		p := filepath.Join(t.TempDir(), "config.yml")
		if err := os.WriteFile(p, []byte("database-path: \""+dsn+"\"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := LoadConfig(p)
		unsupported := strings.HasPrefix(dsn, "mysql:") || strings.HasPrefix(dsn, "postgres:")
		if unsupported && (err == nil || strings.Contains(err.Error(), "private-password")) {
			t.Fatal("unsupported database configuration was accepted or exposed credentials")
		}
		if !unsupported && err != nil {
			t.Fatal(err)
		}
	}
}
