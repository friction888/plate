package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Found sources for the start screen: Plate looks around before asking, so a new user mostly just confirms.
// Each field is "" when nothing was found; Notes say what was found, for the screen.
type Detected struct {
	Repos      string `json:"repos"`
	ReposNote  string `json:"reposNote"`
	Music      string `json:"music"`
	MusicNote  string `json:"musicNote"`
	Photos     string `json:"photos"`
	PhotosNote string `json:"photosNote"`
	HAURL      string `json:"haUrl"`
	HANote     string `json:"haNote"`
	Wiki       string `json:"wiki"`
	WikiNote   string `json:"wikiNote"`
}

func (a *App) DetectSources() Detected {
	var d Detected
	home, _ := os.UserHomeDir()
	short := func(p string) string { // /home/me/dev → ~/dev
		if rest, ok := strings.CutPrefix(p, home+"/"); ok {
			return "~/" + rest
		}
		return p
	}

	// projects: the first usual folder with projects that have a TODO.md
	for _, name := range []string{"dev", "code", "projects", "Projects", "src", "repos", "git"} {
		todos, _ := filepath.Glob(filepath.Join(home, name, "*", "TODO.md"))
		if len(todos) > 0 {
			d.Repos, d.ReposNote = short(filepath.Join(home, name)), fmt.Sprintf("Found %d projects with a TODO.md in %s", len(todos), short(filepath.Join(home, name)))
			break
		}
	}

	// music and photos: a drive or folder with a fitting name, then the usual home folders
	if p, n := firstWith(a, []string{"*[Mm][Uu][Ss][Ii][Cc]*", "Music"}, func(dir string) int {
		return len(newestFiles(Rule{Folder: dir, Kind: "newest", Type: "audio"}).Items)
	}); p != "" {
		d.Music, d.MusicNote = p, fmt.Sprintf("Found %s, %d songs with mixdowns", short(p), n)
	}
	if p, n := firstWith(a, []string{"*[Ff][Oo][Tt][Oo]*", "*[Pp][Hh][Oo][Tt][Oo]*", "Pictures"}, func(dir string) int {
		return len(notDone(Rule{Folder: dir, DoneHow: "twin", SourceConfig: SourceConfig{EditedWords: "Edited, Redigerat, Redigerade, Bearbetat"}}).Items)
	}); p != "" {
		d.Photos, d.PhotosNote = p, fmt.Sprintf("Found %s, %d folders without an edited one", short(p), n)
	}

	// Home Assistant answers on its usual name
	client := &http.Client{Timeout: 2 * time.Second}
	if res, err := client.Get("http://homeassistant.local:8123/"); err == nil {
		res.Body.Close()
		d.HAURL, d.HANote = "http://homeassistant.local:8123", "Found homeassistant.local; it needs a token from your profile"
	}

	// a notes folder kept in git
	for _, name := range []string{"notes", "wiki", "dev/wiki", "Notes", "Documents/notes"} {
		if fileExists(filepath.Join(home, name, ".git")) {
			d.Wiki, d.WikiNote = "~/"+name, "Found ~/"+name+" (a git folder)"
			break
		}
	}
	return d
}

// firstWith returns the first folder (a mounted drive or a folder in your home) matching a pattern where count
// finds something, with that count. Patterns are tried in order.
func firstWith(a *App, patterns []string, count func(string) int) (string, int) {
	home, _ := os.UserHomeDir()
	for _, pat := range patterns {
		var dirs []string
		for _, where := range []string{"/run/media/*/", "/run/media/*/*/", "/media/*/", home + "/"} {
			m, _ := filepath.Glob(where + pat)
			dirs = append(dirs, m...)
		}
		for _, dir := range dirs {
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				if n := count(dir); n > 0 {
					return dir, n
				}
			}
		}
	}
	return "", 0
}
