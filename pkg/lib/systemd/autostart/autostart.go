//go:build linux

package autostart

import (
	"minus_screen_report/pkg/lib/config"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/systemd"
	"os"
	"path/filepath"
)

var fSystemd = config.String("systemd.name", filepath.Base(os.Args[0]), "systemd name")

func init() {
	if err := systemd.AutoStart(*fSystemd); err != nil {
		log.Fatal("systemd.AutoStart", err)
	}
}
