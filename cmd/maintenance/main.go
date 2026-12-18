// maintenance is an offline local tool. Stop Master and back up the database before mutations.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"gorm.io/gorm"
	"os"
	"strings"

	"happyrelay/internal/master/middleware"
	"happyrelay/internal/master/migration"
	"happyrelay/internal/master/model"
)

func main() {
	command := flag.String("command", "check", "check, dry-run, archive, apply, verify, cleanup, accounts, account")
	dsn := flag.String("database", "", "database DSN (required)")
	archive := flag.String("archive", "", "private archive filename")
	configuration := flag.String("export-config", "", "private deployment configuration export filename")
	cleanupApproved := flag.Bool("approve-cleanup", false, "operator approval of irreversible cleanup after backup/financial reconciliation")
	username := flag.String("username", "", "local account name")
	uid := flag.Uint("uid", 0, "existing account UID")
	banned := flag.String("banned", "", "true or false")
	admin := flag.String("admin", "", "true or false")
	maxRules := flag.Int64("max-rules", -1, "direct technical rule limit")
	speed := flag.Int64("speed-limit", -1, "direct bytes/second limit")
	ipLimit := flag.Int64("ip-limit", -1, "direct IP limit")
	connLimit := flag.Int64("connection-limit", -1, "direct connection limit")
	flag.Parse()
	if *dsn == "" {
		fail(fmt.Errorf("-database is required"))
	}
	if !strings.HasPrefix(*dsn, "mysql://") {
		file := strings.TrimPrefix(strings.TrimPrefix(*dsn, "sqlite3://"), "sqlite://")
		if file != ":memory:" && !strings.HasPrefix(file, "file:") {
			if _, err := os.Stat(file); err != nil {
				fail(fmt.Errorf("maintenance requires an existing database: %w", err))
			}
		}
	}
	db, err := model.InitDB(*dsn, false)
	if err != nil {
		fail(err)
	}
	switch *command {
	case "check", "dry-run":
		a, err := migration.Snapshot(db)
		if err != nil {
			fail(err)
		}
		mapping, err := migration.ACLMapping(a)
		if err != nil {
			fail(err)
		}
		counts := map[string]int{}
		for table, rows := range a.Rows {
			counts[table] = len(rows)
		}
		data, _ := json.Marshal(map[string]interface{}{"version": migration.Version, "counts": counts, "summary": a.Summary(""), "device_acls": len(mapping), "writes": false})
		fmt.Println(string(data))
		return
	case "archive":
		if *archive == "" {
			fail(fmt.Errorf("-archive is required"))
		}
		err = migration.SaveArchive(db, *archive)
	case "apply", "cleanup":
		var a *migration.Archive
		a, err = migration.ReadArchive(*archive)
		if err != nil {
			fail(err)
		}
		if *command == "apply" {
			if *configuration == "" {
				fail(fmt.Errorf("-export-config is required"))
			}
			err = migration.Apply(db, a, *configuration)
		} else {
			if !*cleanupApproved {
				fail(fmt.Errorf("cleanup requires separate operator approval and -approve-cleanup"))
			}
			err = migration.Cleanup(db, a)
		}
	case "verify":
		err = migration.Verify(db)
	case "accounts":
		var users []struct {
			ID       uint
			Username string
			Admin    bool
			Banned   bool
		}
		err = db.Model(&model.User{}).Select("id,username,admin,banned").Order("id ASC").Find(&users).Error
		if err == nil {
			data, _ := json.Marshal(users)
			fmt.Println(string(data))
		}
	case "account":
		changes := map[string]interface{}{}
		if password := os.Getenv("MAINTENANCE_PASSWORD"); password != "" {
			hash, e := middleware.HashPassword(password)
			if e != nil {
				fail(e)
			}
			changes["password"] = hash
		}
		for key, val := range map[string]string{"banned": *banned, "admin": *admin} {
			if val != "" {
				if val != "true" && val != "false" {
					fail(fmt.Errorf("%s must be true or false", key))
				}
				changes[key] = val == "true"
			}
		}
		for key, val := range map[string]int64{"max_rules": *maxRules, "speed_limit": *speed, "ip_limit": *ipLimit, "connection_limit": *connLimit} {
			if val >= 0 {
				changes[key] = val
			}
		}
		if *uid == 0 && (*username == "" || changes["password"] == nil) {
			fail(fmt.Errorf("new account requires -username and MAINTENANCE_PASSWORD"))
		}
		var resultUID uint
		err = db.Transaction(func(tx *gorm.DB) error {
			var user model.User
			if *uid == 0 {
				user = model.User{Username: *username, Password: changes["password"].(string)}
				if err := tx.Create(&user).Error; err != nil {
					return err
				}
			} else {
				if err := tx.First(&user, *uid).Error; err != nil {
					return err
				}
				if *username != "" {
					changes["username"] = *username
				}
			}
			if err := tx.Model(&user).Updates(changes).Error; err != nil {
				return err
			}
			if changes["password"] != nil || *banned == "true" || *admin != "" {
				if err := tx.Where("uid = ?", user.ID).Delete(&model.UserSession{}).Error; err != nil {
					return err
				}
			}
			resultUID = user.ID
			return nil
		})
		if err == nil {
			fmt.Printf("UID %d\n", resultUID)
		}
	default:
		fail(fmt.Errorf("unknown command"))
	}
	if err != nil {
		fail(err)
	}
	fmt.Println("completed")
}
func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
