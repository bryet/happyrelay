package migration

import (
	"gorm.io/gorm"
	"hyperrelay/internal/master/model"
	"path/filepath"
	"testing"
)

func TestSQLiteOfflineMigrationReplayAndRecovery(t *testing.T) {
	db, err := model.InitDB(filepath.Join(t.TempDir(), "legacy.db"), false)
	if err != nil {
		t.Fatal(err)
	}
	exerciseOfflineMigration(t, db)
}

func exerciseOfflineMigration(t *testing.T, db *gorm.DB) {
	t.Helper()
	var err error
	if err = model.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`ALTER TABLE users ADD COLUMN group_id INTEGER DEFAULT 1`,
		`ALTER TABLE users ADD COLUMN balance TEXT DEFAULT '0.00'`,
		`ALTER TABLE device_groups ADD COLUMN enable_for_gid TEXT`,
		`ALTER TABLE device_groups ADD COLUMN ratio TEXT`,
		`CREATE TABLE user_groups (id INTEGER PRIMARY KEY, name TEXT)`,
		`CREATE TABLE orders (id INTEGER PRIMARY KEY, amount TEXT)`,
		`INSERT INTO user_groups VALUES(1,'technical legacy')`,
		`INSERT INTO users(id,username,group_id,balance) VALUES(7,'owner',1,'12.34')`,
		`INSERT INTO device_groups(id,name,token,type,enable_for_gid,ratio) VALUES(10,'restricted','private-token','in','1','9.5')`,
		`INSERT INTO device_groups(id,name,token,type,enable_for_gid) VALUES(11,'shared','shared-token','in','')`,
		`INSERT INTO orders VALUES(1,'12.34')`,
		`INSERT INTO kvs(key,value) VALUES('site_info','{"allow_register":false,"title":"Migrated"}')`,
	} {
		if err = db.Exec(sql).Error; err != nil {
			t.Fatal(sql, err)
		}
	}
	if err = model.AutoMigrate(db); err == nil {
		t.Fatal("legacy database started before ACL migration")
	}
	file := filepath.Join(t.TempDir(), "history.json")
	if err = SaveArchive(db, file); err != nil {
		t.Fatal(err)
	}
	a, err := ReadArchive(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Rows["orders"]) != 1 {
		t.Fatal("financial history missing")
	}
	exported := filepath.Join(t.TempDir(), "operations.yml")
	for i := 0; i < 2; i++ {
		if err = Apply(db, a, exported); err != nil {
			t.Fatal("apply", i, err)
		}
	}
	var group model.DeviceGroup
	if err = db.First(&group, 10).Error; err != nil {
		t.Fatal(err)
	}
	if group.AccessMode != "restricted" || group.AllowedUserIDs != "7" || group.Token != "private-token" {
		t.Fatal("ACL/identity changed", group.ID, group.AccessMode, group.AllowedUserIDs)
	}
	if err = model.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	// A partial cleanup can be retried from the same archive.
	if err = db.Migrator().DropTable("orders"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err = Cleanup(db, a); err != nil {
			t.Fatal("cleanup", i, err)
		}
	}
	if err = Verify(db); err != nil {
		t.Fatal(err)
	}
	if err = model.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	var user model.User
	if err = db.First(&user, 7).Error; err != nil || user.Username != "owner" {
		t.Fatal("identity lost", err)
	}
}

func TestACLMigrationRejectsUnknownGroupAndKeepsEmptyRestricted(t *testing.T) {
	a := &Archive{Rows: map[string][]map[string]interface{}{
		"user_groups": {{"id": 1}}, "users": {}, "device_groups": {{"id": 1, "enable_for_gid": "1"}},
	}}
	mapped, err := ACLMapping(a)
	if err != nil || mapped[1].AccessMode != "restricted" || mapped[1].AllowedUserIDs != "" {
		t.Fatal(mapped, err)
	}
	a.Rows["device_groups"][0]["enable_for_gid"] = "9"
	if _, err = ACLMapping(a); err == nil {
		t.Fatal("unknown group became shared")
	}
}
