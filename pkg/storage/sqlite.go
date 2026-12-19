package storage

import (
	"errors"
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
)

// SQLiteDSN accepts local paths and SQLite URIs without treating other database
// connection strings as filenames.
func SQLiteDSN(value string) (string, error) {
	value = strings.TrimSpace(value)
	for _, prefix := range []string{"sqlite3://", "sqlite://"} {
		if strings.HasPrefix(value, prefix) {
			value = strings.TrimPrefix(value, prefix)
			break
		}
	}
	if value == "" {
		return "", errors.New("SQLite 数据库路径不能为空")
	}
	if value == ":memory:" {
		return value, nil
	}
	if strings.HasPrefix(value, "file:") {
		uri, err := url.Parse(value)
		if err != nil || uri.User != nil || (uri.Host != "" && uri.Host != "localhost") {
			return "", errors.New("SQLite 文件 URI 无效")
		}
		if uri.Path == "" && uri.Opaque == "" && uri.Query().Get("mode") != "memory" {
			return "", errors.New("SQLite 数据库路径不能为空")
		}
		return value, nil
	}
	colon := strings.IndexByte(value, ':')
	separator := strings.IndexAny(value, `/\`)
	drive := colon == 1 && ((value[0] >= 'A' && value[0] <= 'Z') || (value[0] >= 'a' && value[0] <= 'z'))
	if strings.Contains(value, "://") || (colon >= 0 && (separator < 0 || colon < separator) && !drive) {
		return "", errors.New("仅支持 SQLite 数据库路径或 sqlite://、sqlite3://、file: URI")
	}
	return value, nil
}

// SQLiteFilePath resolves backing files for maintenance and disk/backup metadata.
// Memory databases do not have an on-disk file.
func SQLiteFilePath(value string) (string, bool) {
	value, err := SQLiteDSN(value)
	if err != nil || value == ":memory:" {
		return "", false
	}
	if !strings.HasPrefix(value, "file:") {
		return value, true
	}
	uri, err := url.Parse(value)
	if err != nil || uri.Query().Get("mode") == "memory" {
		return "", false
	}
	name := uri.Path
	if uri.Opaque != "" {
		name, err = url.PathUnescape(uri.Opaque)
	}
	if err != nil || name == "" || name == ":memory:" {
		return "", false
	}
	if runtime.GOOS == "windows" && len(name) >= 3 && name[0] == '/' && name[2] == ':' {
		name = name[1:]
	}
	return filepath.FromSlash(name), true
}
