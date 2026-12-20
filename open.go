package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

// DesktopApp is a program from the desktop's app menu, for a rule's "Open with".
type DesktopApp struct {
	ID   string `json:"id"` // the .desktop file's name without .desktop, e.g. "org.kde.dolphin"
	Name string `json:"name"`
}

// Apps lists the programs in the app menu, by name. Your own ones (~/.local) win over the system's.
func (a *App) Apps() []DesktopApp {
	seen := map[string]bool{}
	apps := []DesktopApp{}
	for _, dir := range appDirs() {
		files, _ := filepath.Glob(filepath.Join(dir, "*.desktop"))
		for _, f := range files {
			id := strings.TrimSuffix(filepath.Base(f), ".desktop")
			if seen[id] {
				continue
			}
			seen[id] = true
			b, _ := os.ReadFile(f)
			if name := menuName(string(b)); name != "" {
				apps = append(apps, DesktopApp{id, name})
			}
		}
	}
	slices.SortFunc(apps, func(x, y DesktopApp) int { return strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name)) })
	return apps
}

// menuName is a .desktop file's Name, or "" when it isn't an app shown in the menu.
func menuName(desktop string) string {
	name, in := "", false
	for _, line := range strings.Split(desktop, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			in = line == "[Desktop Entry]"
			continue
		}
		switch {
		case !in:
		case line == "NoDisplay=true", line == "Hidden=true", strings.HasPrefix(line, "Type=") && line != "Type=Application":
			return ""
		case strings.HasPrefix(line, "Name="):
			name = strings.TrimPrefix(line, "Name=")
		}
	}
	return name
}

// OpenWith opens a card's file or folder in the program a rule names, through the desktop's own launcher.
func (a *App) OpenWith(app, target string) error {
	target = expandHome(target)
	if _, err := os.Stat(target); err != nil {
		return err // e.g. the drive isn't plugged in
	}
	if _, err := exec.LookPath("gtk-launch"); err != nil || app == "" {
		return a.Open(target)
	}
	return exec.Command("gtk-launch", app, target).Start()
}

// appDirs: where the desktop keeps its app menu entries, your own first.
func appDirs() []string {
	home, _ := os.UserHomeDir()
	return []string{filepath.Join(home, ".local/share/applications"), filepath.Join(home, ".local/share/flatpak/exports/share/applications"),
		"/var/lib/flatpak/exports/share/applications", "/usr/local/share/applications", "/usr/share/applications"}
}

// Opener names the program a card opens in: the rule's own pick, REAPER for a REAPER project, else the desktop's
// usual app for that kind of file. "" for a web page or when it can't tell.
func (a *App) Opener(app, target string) string {
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		return ""
	}
	target = expandHome(target)
	if app == "" {
		if _, err := exec.LookPath("reaper"); err == nil && strings.EqualFold(filepath.Ext(target), ".rpp") {
			return "REAPER"
		}
		mime, err := exec.Command("xdg-mime", "query", "filetype", target).Output()
		if err != nil {
			return ""
		}
		def, err := exec.Command("xdg-mime", "query", "default", strings.TrimSpace(string(mime))).Output()
		if err != nil {
			return ""
		}
		app = strings.TrimSuffix(strings.TrimSpace(string(def)), ".desktop")
	}
	for _, dir := range appDirs() {
		if b, err := os.ReadFile(filepath.Join(dir, app+".desktop")); err == nil {
			return menuName(string(b))
		}
	}
	return ""
}
