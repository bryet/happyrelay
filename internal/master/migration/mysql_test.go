package migration

import (
	"database/sql"
	"fmt"
	mysql "github.com/go-sql-driver/mysql"
	"hyperrelay/internal/master/model"
	"os"
	"testing"
	"time"
)

// Opt-in fixture creates a new database; never uses an existing application's schema.
func TestMySQLOfflineMigrationReplayAndRecovery(t *testing.T) {
	raw := os.Getenv("NONCOMMERCIAL_MYSQL_TEST_DSN")
	if raw == "" {
		t.Skip("NONCOMMERCIAL_MYSQL_TEST_DSN is not configured")
	}
	cfg, err := mysql.ParseDSN(raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = ""
	server, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })
	name := fmt.Sprintf("hyperrelay_nc_test_%d", time.Now().UnixNano())
	if _, err = server.Exec("CREATE DATABASE `" + name + "`"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = server.Exec("DROP DATABASE `" + name + "`") })
	cfg.DBName = name
	cfg.ParseTime = true
	db, err := model.InitDB("mysql://"+cfg.FormatDSN(), false)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	t.Cleanup(func() { pool.Close() })
	exerciseOfflineMigration(t, db)
}
