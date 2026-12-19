package model

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInitDBSQLiteFileURIAndPool(t *testing.T) {
	previous := DB
	t.Cleanup(func() { DB = previous })
	file := filepath.Join(t.TempDir(), "only-sqlite.db")
	db, err := InitDB("file:"+file+"?mode=rwc", false)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	if db.Dialector.Name() != "sqlite" || pool.Stats().MaxOpenConnections != 1 {
		t.Fatal("database driver or single-writer pool changed")
	}
	path, ok := db.Statement.Settings.Load("happyrelay:database-file")
	if !ok || path != file {
		t.Fatal("SQLite URI backing file was not recorded", path)
	}
}

func TestInitDBRejectsOtherSchemesWithoutChangingDB(t *testing.T) {
	previous := DB
	for _, dsn := range []string{"mysql://user:private-password@tcp(localhost:3306)/db", "postgres://localhost/db", "mariadb://localhost/db"} {
		if db, err := InitDB(dsn, false); err == nil || db != nil || strings.Contains(err.Error(), "private-password") {
			t.Fatal("unsupported connection was accepted or exposed credentials")
		}
		if DB != previous {
			t.Fatal("rejected connection changed the active database")
		}
	}
}
