// Package migration contains explicit offline operations. Server startup never deletes history.
package migration

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"hyperrelay/internal/master/model"
)

const Version = "noncommercial-v1"

var Tables = []string{"orders", "plans", "redeem_codes", "affiliate_logs", "user_groups"}
var Columns = map[string][]string{
	"users":         {"balance", "aff_balance", "inviter", "invite_config", "invite_code", "plan_id", "group_id", "auto_renew", "expire", "traffic_enable", "traffic_used"},
	"device_groups": {"ratio", "enable_for_gid"},
	"forward_rules": {"billing_remainder"},
}
var ConfigurationKeys = []string{"site_info", "site_notice", "telegram-bot-config", "device-offline-notify-config", "auto_backup_config", "metrics_config"}
var RetiredKeys = []string{"invite_config", "payment_info"}

type Archive struct {
	Version string                              `json:"version"`
	Rows    map[string][]map[string]interface{} `json:"rows"`
}

func Snapshot(db *gorm.DB) (*Archive, error) {
	out := &Archive{Version: Version, Rows: map[string][]map[string]interface{}{}}
	// Includes credentials/configuration: archive is private and never printed.
	for _, table := range append(append([]string{}, Tables...), "users", "device_groups", "forward_rules", "statistics", "kvs", "user_notification_settings") {
		if !db.Migrator().HasTable(table) {
			continue
		}
		var rows []map[string]interface{}
		if err := db.Table(table).Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			for key, value := range row {
				if bytes, ok := value.([]byte); ok {
					row[key] = string(bytes)
				}
			}
		}
		out.Rows[table] = rows
	}
	return out, nil
}
func SaveArchive(db *gorm.DB, path string) error {
	var archive *Archive
	if err := db.Transaction(func(tx *gorm.DB) error { var err error; archive, err = Snapshot(tx); return err }); err != nil {
		return err
	}
	data, err := json.MarshalIndent(archive, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(data))
	if err := os.WriteFile(path+".sha256", []byte(sum+"\n"), 0600); err != nil {
		return err
	}
	manifest, _ := json.MarshalIndent(archive.Summary(sum), "", "  ")
	return os.WriteFile(path+".manifest.json", manifest, 0600)
}
func ReadArchive(path string) (*Archive, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	checksum, err := os.ReadFile(path + ".sha256")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(checksum)) != fmt.Sprintf("%x", sha256.Sum256(data)) {
		return nil, errors.New("archive checksum mismatch")
	}
	var a Archive
	if err = json.Unmarshal(data, &a); err != nil {
		return nil, err
	}
	if a.Version != Version {
		return nil, errors.New("unsupported archive")
	}
	return &a, nil
}
func integer(v interface{}) (uint64, error) { return strconv.ParseUint(fmt.Sprint(v), 10, 32) }
func text(v interface{}) string {
	if v == nil {
		return ""
	}
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return fmt.Sprint(v)
}

// Expand legacy membership before removing group_id. Any invalid reference aborts.
func ACLMapping(a *Archive) (map[uint]model.DeviceGroup, error) {
	validGroups := map[uint64]bool{}
	users := map[uint64][]uint64{}
	for _, g := range a.Rows["user_groups"] {
		id, err := integer(g["id"])
		if err != nil {
			return nil, err
		}
		validGroups[id] = true
	}
	for _, u := range a.Rows["users"] {
		uid, err := integer(u["id"])
		if err != nil {
			return nil, err
		}
		gid, err := integer(u["group_id"])
		if err != nil && u["group_id"] != nil {
			return nil, errors.New("invalid legacy user membership")
		}
		users[gid] = append(users[gid], uid)
	}
	out := map[uint]model.DeviceGroup{}
	for _, g := range a.Rows["device_groups"] {
		id, err := integer(g["id"])
		if err != nil {
			return nil, err
		}
		legacy := text(g["enable_for_gid"])
		mode := "shared"
		ids := []uint64{}
		if strings.TrimSpace(legacy) != "" {
			mode = "restricted"
			for _, raw := range strings.Split(legacy, ",") {
				gid, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 32)
				if err != nil || !validGroups[gid] {
					return nil, fmt.Errorf("device %d has invalid legacy group ACL", id)
				}
				ids = append(ids, users[gid]...)
			}
		} else if existing := text(g["access_mode"]); existing != "" {
			mode = existing
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		list := []string{}
		var last uint64
		for _, uid := range ids {
			if uid != last {
				list = append(list, strconv.FormatUint(uid, 10))
				last = uid
			}
		}
		allowed := strings.Join(list, ",")
		if legacy == "" {
			allowed = text(g["allowed_user_ids"])
		}
		if err := model.ValidateTechnicalACL(mode, allowed); err != nil {
			return nil, err
		}
		out[uint(id)] = model.DeviceGroup{ID: uint(id), AccessMode: mode, AllowedUserIDs: allowed}
	}
	return out, nil
}

// Apply migrates ACL/configuration only. Caller must stop writers and review the exported configuration.
func Apply(db *gorm.DB, a *Archive, configPath string) error {
	mapping, err := ACLMapping(a)
	if err != nil {
		return err
	}
	// Verify identity and legacy ACL still match the private archive.
	current, err := Snapshot(db)
	if err != nil {
		return err
	}
	for _, table := range []string{"users", "device_groups"} {
		old := map[string]map[string]interface{}{}
		for _, r := range a.Rows[table] {
			old[text(r["id"])] = r
		}
		if len(current.Rows[table]) != len(old) {
			return errors.New("identity inventory changed since archive")
		}
		for _, r := range current.Rows[table] {
			prev, ok := old[text(r["id"])]
			if !ok {
				return errors.New("identity changed")
			}
			for _, key := range []string{"group_id", "enable_for_gid"} {
				if text(prev[key]) != text(r[key]) {
					return errors.New("legacy ACL changed since archive")
				}
			}
		}
	}
	operations := map[string]interface{}{}
	for _, r := range a.Rows["kvs"] {
		key := text(r["key"])
		for _, allowed := range ConfigurationKeys {
			if key != allowed {
				continue
			}
			value := text(r["value"])
			if key == "site_notice" {
				operations[key] = value
				continue
			}
			var v map[string]interface{}
			if err := json.Unmarshal([]byte(value), &v); err != nil {
				return fmt.Errorf("invalid deployment configuration %s", key)
			}
			if key == "site_info" {
				delete(v, "register_policy")
				delete(v, "allow_looking_glass")
			}
			operations[key] = v
		}
	}
	data, err := json.MarshalIndent(map[string]interface{}{"operations": operations}, "", "  ")
	if err != nil {
		return err
	}
	// JSON is valid YAML. A private separate file avoids overwriting production config.yml.
	if existing, err := os.ReadFile(configPath); err == nil {
		if string(existing) != string(data) {
			return errors.New("configuration export already exists with different contents")
		}
	} else if !os.IsNotExist(err) {
		return err
	} else {
		f, err := os.OpenFile(configPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		if err == nil {
			err = f.Sync()
		}
		f.Close()
		if err != nil {
			return err
		}
	}
	if err := db.AutoMigrate(&model.DeviceGroup{}); err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for id, g := range mapping {
			if err := tx.Table("device_groups").Where("id = ?", id).Updates(map[string]interface{}{"access_mode": g.AccessMode, "allowed_user_ids": g.AllowedUserIDs}).Error; err != nil {
				return err
			}
		}
		if err := markArchivedRawGaps(tx, a); err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "key"}}, DoUpdates: clause.AssignmentColumns([]string{"value"})}).Create(&model.KV{Key: Version, Value: "applied"}).Error
	})
}

// Cleanup is explicit and resumable. MySQL DDL commits individually; archive/full DB backup is required.
func Cleanup(db *gorm.DB, a *Archive) error {
	var marker model.KV
	if err := db.Where("`key` = ?", Version).Take(&marker).Error; err != nil {
		return errors.New("ACL/configuration migration required")
	}
	for _, table := range Tables {
		if db.Migrator().HasTable(table) {
			if archived, ok := a.Rows[table]; !ok {
				return fmt.Errorf("table %s not archived", table)
			} else {
				var current []map[string]interface{}
				if err := db.Table(table).Find(&current).Error; err != nil {
					return err
				}
				if !sameArchiveRows(archived, current) {
					return fmt.Errorf("table %s changed after archive", table)
				}
			}
			if err := db.Migrator().DropTable(table); err != nil {
				return err
			}
		}
	}
	for table, cols := range Columns {
		for _, col := range cols {
			if db.Migrator().HasColumn(table, col) {
				if err := db.Exec(fmt.Sprintf("ALTER TABLE `%s` DROP COLUMN `%s`", table, col)).Error; err != nil {
					return err
				}
			}
		}
	}
	keys := append(append([]string{}, ConfigurationKeys...), RetiredKeys...)
	if err := db.Where("`key` IN ?", keys).Delete(&model.KV{}).Error; err != nil {
		return err
	}
	// Preserve historical dates where raw traffic cannot be reconstructed.
	var legacy []model.Statistic
	if err := db.Where("type = ?", "user_traffic").Find(&legacy).Error; err != nil {
		return err
	}
	for _, row := range legacy {
		var count int64
		if err := db.Model(&model.Statistic{}).Where("type = ? AND `key` = ? AND time = ?", "user_raw_traffic", row.Key, row.Time).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.Statistic{Type: "user_raw_unavailable", Key: row.Key, Time: row.Time, Number: 1}).Error; err != nil {
				return err
			}
		}
	}
	if err := db.Where("type = ?", "user_traffic").Delete(&model.Statistic{}).Error; err != nil {
		return err
	}
	if db.Migrator().HasTable("user_notification_settings") {
		if err := db.Where("msg_type NOT IN ?", []string{"updown", "device_offline"}).Delete(&model.UserNotificationSetting{}).Error; err != nil {
			return err
		}
	}
	return Verify(db)
}
func Verify(db *gorm.DB) error {
	for _, table := range Tables {
		if db.Migrator().HasTable(table) {
			return fmt.Errorf("legacy table remains: %s", table)
		}
	}
	for table, cols := range Columns {
		for _, col := range cols {
			if db.Migrator().HasColumn(table, col) {
				return fmt.Errorf("legacy column remains: %s.%s", table, col)
			}
		}
	}
	var groups []model.DeviceGroup
	if err := db.Find(&groups).Error; err != nil {
		return err
	}
	for _, g := range groups {
		if err := model.ValidateTechnicalACL(g.AccessMode, g.AllowedUserIDs); err != nil {
			return err
		}
	}
	return nil
}

// Summary contains counts and exact historical sums; credentials remain in the private archive only.
func (a *Archive) Summary(checksum string) map[string]interface{} {
	counts := map[string]int{}
	totals := map[string]string{}
	invalid := map[string]int{}
	for table, rows := range a.Rows {
		counts[table] = len(rows)
		keys := []string{}
		switch table {
		case "orders":
			keys = []string{"amount"}
		case "users":
			keys = []string{"balance", "aff_balance"}
		case "redeem_codes":
			keys = []string{"count"}
		}
		for _, key := range keys {
			sum := new(big.Rat)
			for _, row := range rows {
				value := text(row[key])
				if value == "" {
					continue
				}
				n, ok := new(big.Rat).SetString(value)
				if !ok {
					invalid[table+"."+key]++
					continue
				}
				sum.Add(sum, n)
			}
			totals[table+"."+key] = sum.RatString()
		}
	}
	return map[string]interface{}{"version": a.Version, "sha256": checksum, "row_counts": counts, "exact_totals": totals, "invalid_values": invalid}
}

func sameArchiveRows(first, second []map[string]interface{}) bool {
	canonical := func(rows []map[string]interface{}) []string {
		out := []string{}
		for _, row := range rows {
			for key, value := range row {
				if bytes, ok := value.([]byte); ok {
					row[key] = string(bytes)
				}
			}
			data, _ := json.Marshal(row)
			out = append(out, string(data))
		}
		sort.Strings(out)
		return out
	}
	a, b := canonical(first), canonical(second)
	return strings.Join(a, "\n") == strings.Join(b, "\n")
}

// Record the cutover boundary before new batches can produce partial daily counters.
func markArchivedRawGaps(tx *gorm.DB, a *Archive) error {
	raw := map[string]bool{}
	for _, row := range a.Rows["statistics"] {
		if text(row["type"]) == "user_raw_traffic" {
			raw[text(row["key"])+":"+text(row["time"])] = true
		}
	}
	for _, row := range a.Rows["statistics"] {
		if text(row["type"]) != "user_traffic" || raw[text(row["key"])+":"+text(row["time"])] {
			continue
		}
		day, err := strconv.ParseInt(text(row["time"]), 10, 64)
		if err != nil {
			return errors.New("invalid historical statistic time")
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.Statistic{Type: "user_raw_unavailable", Key: text(row["key"]), Time: day, Number: 1}).Error; err != nil {
			return err
		}
	}
	return nil
}
