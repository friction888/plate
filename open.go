package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Open shows a task's source: a web address in the browser, a REAPER project in REAPER, any other file or
// folder in its usual app (xdg-open). Plate only opens things; it never changes them.
func (a *App) Open(target string) error {
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		return exec.Command("xdg-open", target).Start()
	}
	if rest, ok := strings.CutPrefix(target, "~/"); ok { // links you type may start with ~/
		home, _ := os.UserHomeDir()
		target = filepath.Join(home, rest)
	}
	if !filepath.IsAbs(target) {
		return errors.New("not a full path: " + target)
	}
	if _, err := os.Stat(target); err != nil {
		return err // e.g. the drive isn't plugged in
	}
	if strings.EqualFold(filepath.Ext(target), ".rpp") {
		if reaper, err := exec.LookPath("reaper"); err == nil {
			return exec.Command(reaper, "-nonewinst", target).Start() // into the REAPER that's already open
		}
	}
	return exec.Command("xdg-open", target).Start()
}

// songProject is a song folder's main REAPER project: the one named after the folder, else the newest
// one without "backup" in its name. "" when there's none.
func songProject(dir string) string {
	files, _ := filepath.Glob(filepath.Join(dir, "*.[rR][pP][pP]"))
	var best string
	var bestTime int64
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
		if strings.EqualFold(name, filepath.Base(dir)) {
			return f
		}
		if strings.Contains(strings.ToLower(name), "backup") {
			continue
		}
		if info, err := os.Stat(f); err == nil && info.ModTime().Unix() > bestTime {
			best, bestTime = f, info.ModTime().Unix()
		}
	}
	return best
}
