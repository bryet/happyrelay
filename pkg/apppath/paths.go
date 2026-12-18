// Package apppath defines the default installation and persistence layout.
package apppath

import (
	"os"
	"path/filepath"
	"runtime"
)

const Root = "/opt/happyrelay"

// RootDirectory keeps Windows binaries usable with the same directory layout.
func RootDirectory() string {
	if runtime.GOOS == "windows" {
		drive := os.Getenv("SystemDrive")
		if len(drive) != 2 || drive[1] != ':' || !((drive[0] >= 'A' && drive[0] <= 'Z') || (drive[0] >= 'a' && drive[0] <= 'z')) {
			drive = "C:"
		}
		return filepath.Join(drive+string(filepath.Separator), "opt", "happyrelay")
	}
	return Root
}

func MasterDirectory() string       { return filepath.Join(RootDirectory(), "master") }
func NodeDirectory() string         { return filepath.Join(RootDirectory(), "node") }
func MasterConfigFile() string      { return filepath.Join(MasterDirectory(), "config", "config.yml") }
func MasterDatabaseFile() string    { return filepath.Join(MasterDirectory(), "data", "data.db") }
func MasterPublicDirectory() string { return filepath.Join(MasterDirectory(), "public") }
func MasterBackupDirectory() string { return filepath.Join(MasterDirectory(), "backups") }
func NodeStateDirectory() string    { return filepath.Join(NodeDirectory(), "data", "state") }
func NodePublicKeyFile() string     { return filepath.Join(NodeDirectory(), "keys", "release-signing.pub") }
