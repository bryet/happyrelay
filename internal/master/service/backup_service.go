package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"happyrelay/internal/master/model"
	"happyrelay/pkg/apppath"

	"github.com/sirupsen/logrus"
)

type AutoBackupConfig struct {
	Enable        bool   `json:"enable"`
	IntervalHours int    `json:"interval_hours"`
	KeepCount     int    `json:"keep_count"`
	BackupDir     string `json:"backup_dir"`
}

type BackupFileInfo struct {
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	ModifiedAt int64  `json:"modified_at"`
}

var (
	backupMu       sync.Mutex
	lastBackupAt   time.Time
	lastBackupFile string
	lastBackupErr  string
)

// GetAutoBackupConfig 读取自动定时备份配置
func GetAutoBackupConfig(ctx context.Context) AutoBackupConfig {
	cfg := AutoBackupConfig{
		Enable:        false,
		IntervalHours: 24,
		KeepCount:     7,
		BackupDir:     apppath.MasterBackupDirectory(),
	}
	raw, err := DefaultConfigService.GetKV(ctx, "auto_backup_config")
	if err == nil && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	if cfg.IntervalHours < 1 {
		cfg.IntervalHours = 24
	}
	if cfg.IntervalHours > 720 {
		cfg.IntervalHours = 720
	}
	if cfg.KeepCount < 1 {
		cfg.KeepCount = 7
	}
	if cfg.KeepCount > 100 {
		cfg.KeepCount = 100
	}
	return cfg
}

func resolveBackupDir(cfg AutoBackupConfig) (string, error) {
	if strings.TrimSpace(cfg.BackupDir) != "" {
		dir := filepath.Clean(strings.TrimSpace(cfg.BackupDir))
		if !filepath.IsAbs(dir) {
			return "", errors.New("备份目录必须为绝对路径")
		}
		return dir, nil
	}
	if model.DB != nil {
		if v, ok := model.DB.Statement.Settings.Load("happyrelay:database-file"); ok {
			if dbPath, ok := v.(string); ok && dbPath != "" {
				return filepath.Join(filepath.Dir(dbPath), "backups"), nil
			}
		}
	}
	return "", errors.New("当前 SQLite 数据库没有可用的本地文件，请在备份设置中指定绝对备份目录")
}

// RunDatabaseBackup 执行一次 SQLite 在线一致性热备并按 keep_count 轮转清理旧备份
func RunDatabaseBackup(ctx context.Context, trigger string) (BackupFileInfo, error) {
	backupMu.Lock()
	defer backupMu.Unlock()

	if model.DB == nil {
		return BackupFileInfo{}, errors.New("数据库未初始化")
	}
	if model.DB.Dialector.Name() != "sqlite" {
		return BackupFileInfo{}, errors.New("内置热备仅支持 SQLite 数据库")
	}

	cfg := GetAutoBackupConfig(ctx)
	dir, err := resolveBackupDir(cfg)
	if err != nil {
		lastBackupErr = err.Error()
		return BackupFileInfo{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		lastBackupErr = err.Error()
		return BackupFileInfo{}, fmt.Errorf("创建备份目录失败: %w", err)
	}

	prefix := "happyrelay-auto-"
	if trigger == "manual" {
		prefix = "happyrelay-manual-"
	}
	name := fmt.Sprintf("%s%s.db", prefix, time.Now().Format("20060102-150405"))
	dest := filepath.Join(dir, name)
	escaped := strings.ReplaceAll(dest, "'", "''")

	if err := model.DB.WithContext(ctx).Exec(fmt.Sprintf("VACUUM INTO '%s'", escaped)).Error; err != nil {
		lastBackupErr = err.Error()
		return BackupFileInfo{}, fmt.Errorf("执行 SQLite 热备失败: %w", err)
	}
	_ = os.Chmod(dest, 0o600)

	info, err := os.Stat(dest)
	if err != nil {
		lastBackupErr = err.Error()
		return BackupFileInfo{}, err
	}

	// 按 keep_count 自动轮转清理超出保留数量的自动备份文件
	pruneOldBackups(dir, "happyrelay-auto-", cfg.KeepCount)

	lastBackupAt = time.Now()
	lastBackupFile = name
	lastBackupErr = ""
	return BackupFileInfo{
		Name:       name,
		Size:       info.Size(),
		ModifiedAt: info.ModTime().Unix(),
	}, nil
}

func pruneOldBackups(dir, prefix string, keep int) {
	if keep < 1 {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var files []os.FileInfo
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) || !strings.HasSuffix(entry.Name(), ".db") {
			continue
		}
		if fi, err := entry.Info(); err == nil {
			files = append(files, fi)
		}
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime().After(files[j].ModTime())
	})
	for i := keep; i < len(files); i++ {
		_ = os.Remove(filepath.Join(dir, files[i].Name()))
	}
}

// ListDatabaseBackups 返回当前备份目录与已有备份列表
func ListDatabaseBackups(ctx context.Context) map[string]interface{} {
	cfg := GetAutoBackupConfig(ctx)
	dir, dirErr := resolveBackupDir(cfg)
	files := make([]BackupFileInfo, 0)
	if dirErr == nil {
		if entries, err := os.ReadDir(dir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".db") {
					continue
				}
				if fi, err := entry.Info(); err == nil {
					files = append(files, BackupFileInfo{
						Name:       entry.Name(),
						Size:       fi.Size(),
						ModifiedAt: fi.ModTime().Unix(),
					})
				}
			}
			sort.Slice(files, func(i, j int) bool {
				return files[i].ModifiedAt > files[j].ModifiedAt
			})
		}
	}

	backupMu.Lock()
	var lastTs int64
	if !lastBackupAt.IsZero() {
		lastTs = lastBackupAt.Unix()
	}
	lastFile := lastBackupFile
	lastErr := lastBackupErr
	backupMu.Unlock()

	return map[string]interface{}{
		"config":           cfg,
		"backup_dir":       dir,
		"files":            files,
		"last_backup_time": lastTs,
		"last_backup_file": lastFile,
		"last_error":       lastErr,
	}
}

// StartAutoBackup 启动后台定时数据库备份协程（每分钟检查一次是否到达备份间隔）
func StartAutoBackup(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cfg := GetAutoBackupConfig(ctx)
				if !cfg.Enable {
					continue
				}
				backupMu.Lock()
				due := lastBackupAt.IsZero() || time.Since(lastBackupAt) >= time.Duration(cfg.IntervalHours)*time.Hour
				backupMu.Unlock()
				if !due {
					continue
				}
				if fi, err := RunDatabaseBackup(ctx, "auto"); err != nil {
					logrus.Warnf("[AutoBackup] 定时备份失败: %v", err)
				} else {
					logrus.Infof("[AutoBackup] SQLite 定时备份完成: %s (%d bytes)", fi.Name, fi.Size)
				}
			}
		}
	}()
}
