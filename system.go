package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Desktop extras, each switched on and off from Settings: start on login, notifications.

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// exePath is the installed copy if there is one (install.sh), else this program.
func exePath() string {
	home, _ := os.UserHomeDir()
	if p := filepath.Join(home, ".local", "bin", "plate"); fileExists(p) {
		return p
	}
	p, _ := os.Executable()
	return p
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// SetAutostart adds or removes ~/.config/autostart/plate.desktop, which Linux desktops open at login.
func (a *App) SetAutostart(on bool) error {
	dir, _ := os.UserConfigDir()
	path := filepath.Join(dir, "autostart", "plate.desktop")
	if !on {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	entry := "[Desktop Entry]\nType=Application\nName=Plate\nExec=" + exePath() + "\nIcon=plate\n"
	return os.WriteFile(path, []byte(entry), 0o644)
}

// Notify shows a desktop notification through notify-send (part of libnotify, on almost every desktop).
func (a *App) Notify(title, body string) error {
	return exec.Command("notify-send", "-a", "Plate", "-i", "plate", title, body).Run()
}

// onSecondInstance runs when Plate is started again from the menu while it's open: bring the window forward.
func (a *App) onSecondInstance() {
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}
