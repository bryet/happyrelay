package model

import (
	"fmt"
	"os"
	"path/filepath"

	"happyrelay/pkg/storage"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB initializes the SQLite connection and serializes this process's writes.
func InitDB(dsn string, debug bool) (*gorm.DB, error) {
	name, err := storage.SQLiteDSN(dsn)
	if err != nil {
		return nil, err
	}

	cfg := &gorm.Config{
		Logger: databaseLogger(debug, os.Stdout),
	}

	db, err := gorm.Open(sqlite.Open(name), cfg)
	if err != nil {
		return nil, fmt.Errorf("connect db failed: %w", err)
	}
	// SQLite has a single writer; queue this process's transactions before locks.
	pool, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("configure sqlite pool: %w", err)
	}
	pool.SetMaxOpenConns(1)
	pool.SetMaxIdleConns(1)

	if file, backed := storage.SQLiteFilePath(name); backed {
		if abs, e := filepath.Abs(file); e == nil {
			db.Statement.Settings.Store("happyrelay:database-file", abs)
		}
	}
	DB = db
	return db, nil
}

// AutoMigrate 执行所有表结构的自动建表与升级
func AutoMigrate(db *gorm.DB) error {
	if db.Migrator().HasColumn("device_groups", "enable_for_gid") || db.Migrator().HasColumn("users", "group_id") || db.Migrator().HasTable("orders") || db.Migrator().HasTable("plans") || db.Migrator().HasTable("user_groups") {
		var marker KV
		if db.Where("`key` = ?", "noncommercial-v1").Take(&marker).Error != nil {
			return fmt.Errorf("legacy database requires offline maintenance archive/apply before startup")
		}
	}
	for _, m := range AllModels() {
		if err := db.AutoMigrate(m); err != nil {
			return err
		}
	}
	return InstallPlanAdmission(db)
}
