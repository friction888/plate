package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Export and import (Settings → Data): a backup, or a way to move Plate to another computer. The page hands over
// the same JSON it saves; Go only asks where to put it or where to read it from.

// ExportData asks where to save and writes the JSON there. Returns the file's path, or "" if you cancelled.
func (a *App) ExportData(data string) (string, error) {
	if !json.Valid([]byte(data)) {
		return "", errors.New("refusing to export: not valid JSON")
	}
	home, _ := os.UserHomeDir()
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:            "Export Plate",
		DefaultDirectory: home,
		DefaultFilename:  "plate-" + time.Now().Format("2006-01-02") + ".json",
		Filters:          []runtime.FileFilter{{DisplayName: "Plate data (JSON)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if filepath.Ext(path) == "" {
		path += ".json"
	}
	return path, os.WriteFile(path, []byte(data), 0o644)
}

// ImportData asks for a file and returns its JSON, or "" if you cancelled. The page checks it and asks before
// replacing anything.
func (a *App) ImportData() (string, error) {
	home, _ := os.UserHomeDir()
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Import Plate",
		DefaultDirectory: home,
		Filters:          []runtime.FileFilter{{DisplayName: "Plate data (JSON)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if !json.Valid(b) {
		return "", errors.New(filepath.Base(path) + " isn't a Plate file")
	}
	return string(b), nil
}
