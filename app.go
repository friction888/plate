package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// App holds the methods the web page can call (Wails exposes them as window.go.main.App.*).
// The page owns the data model; Go only reads and writes it as one JSON file.
type App struct {
	path string
	ctx  context.Context // set when the window starts; needed to talk to it from Go
}

func NewApp() *App {
	home, _ := os.UserHomeDir()
	return &App{path: filepath.Join(home, ".local", "share", "plate", "plate.json")}
}

// Load returns the saved JSON, or "" on the first run.
func (a *App) Load() (string, error) {
	b, err := os.ReadFile(a.path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(b), err
}

// Save writes the JSON to a temp file and renames it over the old one,
// so a crash mid-write never leaves a half-written plate.json.
func (a *App) Save(data string) error {
	if !json.Valid([]byte(data)) {
		return errors.New("refusing to save: not valid JSON")
	}
	if err := os.MkdirAll(filepath.Dir(a.path), 0o755); err != nil {
		return err
	}
	saveMu.Lock() // Wails runs calls from the page at the same time; two saves sharing one temp file broke the rename
	defer saveMu.Unlock()
	tmp := a.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(data), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, a.path)
}

var saveMu sync.Mutex

// lockID tells copies of Plate with different data folders apart (one Plate per data folder).
func (a *App) lockID() string {
	sum := sha1.Sum([]byte(a.path))
	return hex.EncodeToString(sum[:4])
}

// TakeInbox hands the page the lines put in inbox.md (next to plate.json), then empties it: the way an AI or a
// script puts a task in Plate ("- Title — details", one per line). The file is moved aside before it's read, so a
// line added meanwhile lands in a new inbox.md for next time.
func (a *App) TakeInbox() []string {
	inbox := filepath.Join(filepath.Dir(a.path), "inbox.md")
	taking := inbox + ".taking"
	if err := os.Rename(inbox, taking); err != nil {
		return []string{}
	}
	b, _ := os.ReadFile(taking)
	os.Remove(taking)
	lines := []string{}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(l), "- [ ] "), "- "))
		if l != "" && !strings.HasPrefix(l, "#") {
			lines = append(lines, l)
		}
	}
	return lines
}
