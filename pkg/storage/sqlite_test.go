package storage

import (
	"path/filepath"
	"testing"
)

func TestSQLiteDSNFormats(t *testing.T) {
	for input, want := range map[string]string{
		"data.db":          "data.db",
		"sqlite://data.db": "data.db",
		"sqlite3:///opt/happyrelay/master/data/data.db": "/opt/happyrelay/master/data/data.db",
		":memory:":                              ":memory:",
		"file:state.db?mode=rw":                 "file:state.db?mode=rw",
		"file::memory:?cache=shared":            "file::memory:?cache=shared",
		`C:\opt\happyrelay\master\data\data.db`: `C:\opt\happyrelay\master\data\data.db`,
	} {
		got, err := SQLiteDSN(input)
		if err != nil || got != want {
			t.Fatalf("SQLiteDSN(%q) = %q, %v", input, got, err)
		}
	}
	for _, input := range []string{"", "sqlite://", "mysql://user:secret@tcp(localhost:3306)/data", "mariadb://localhost/data", "postgres://localhost/data", "mysql:data", "sqlite3://mysql://localhost/data", "file://remote/data.db"} {
		if _, err := SQLiteDSN(input); err == nil {
			t.Fatalf("unsupported database accepted: %q", input)
		}
	}
}

func TestSQLiteBackingFileAndMemory(t *testing.T) {
	for input, want := range map[string]string{
		"sqlite3://data.db":              "data.db",
		"file:data%20file.db?mode=rw":    "data file.db",
		"file:/tmp/data.db?cache=shared": "/tmp/data.db",
		"file://localhost/tmp/data.db":   "/tmp/data.db",
	} {
		got, backed := SQLiteFilePath(input)
		if !backed || got != filepath.FromSlash(want) {
			t.Fatalf("SQLiteFilePath(%q) = %q, %v", input, got, backed)
		}
	}
	for _, input := range []string{":memory:", "file::memory:?cache=shared", "file:named?mode=memory&cache=shared", "mysql://localhost/data"} {
		if _, backed := SQLiteFilePath(input); backed {
			t.Fatalf("non-file database treated as local file: %q", input)
		}
	}
}
