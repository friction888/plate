package main

import (
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
)

// SourceConfig is what each automatic source needs to know, set in Settings → Sources and saved with the tasks
// (the page owns it and hands it to every call). Nothing personal is built into the program.
type SourceConfig struct {
	Repos         string `json:"repos"`         // folder that holds your projects, e.g. ~/dev (each with a TODO.md)
	Heading       string `json:"heading"`       // the heading in those TODO.md files: "## <Heading>"
	TodoFile      string `json:"todoFile"`      // the file to read in each project, "" means TODO.md
	Music         string `json:"music"`         // music folder: a full path, or a drive or folder name to look for
	MixdownFolder string `json:"mixdownFolder"` // a folder of mixdowns named after their songs, inside the music folder
	SkipFolder    string `json:"skipFolder"`    // a folder in the music folder to leave out (old projects)
	Photos        string `json:"photos"`        // photo folder: a full path, or a drive or folder name
	EditedWords   string `json:"editedWords"`   // an edited shoot's folder ends with one of these, e.g. "Edited"
	Sites         string `json:"sites"`         // websites to check, one per line
	Wiki          string `json:"wiki"`          // a git folder whose changes from yesterday become a Read task
	ServerHost    string `json:"serverHost"`    // home server to check over SSH, e.g. me@server (key login)
	DiskNames     string `json:"diskNames"`     // friendly disk names, e.g. "sdc1=Box01, sdd1=Box02"
	HAURL         string `json:"haUrl"`         // Home Assistant's address, e.g. http://homeassistant.local:8123
	HAToken       string `json:"haToken"`       // a long-lived token from Home Assistant (Profile → Security)
	HAFromClaude  bool   `json:"haFromClaude"`  // use the address and token Claude Code already has instead
}

// DefaultHeading is the first name on this computer's account, else "Me": the heading new users look for.
func (a *App) DefaultHeading() string {
	if u, err := user.Current(); err == nil {
		if first, _, _ := strings.Cut(strings.TrimSpace(u.Name), " "); first != "" {
			return first
		}
	}
	return "Me"
}

// expandHome turns "~/dev" into /home/<you>/dev.
func expandHome(p string) string {
	p = strings.TrimSpace(p)
	if rest, ok := strings.CutPrefix(p, "~/"); ok {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, rest)
	}
	if p == "~" {
		home, _ := os.UserHomeDir()
		return home
	}
	return p
}

// findFolder: a full path as it is, or a drive or folder name looked for where drives get mounted and in your
// home folder, so "FOTO" works wherever the drive ended up. "" when it isn't there (e.g. unplugged).
func findFolder(name string) string {
	name = expandHome(name)
	if name == "" {
		return ""
	}
	if filepath.IsAbs(name) {
		if info, err := os.Stat(name); err == nil && info.IsDir() {
			return name
		}
		return ""
	}
	home, _ := os.UserHomeDir()
	for _, p := range []string{"/run/media/*/" + name, "/run/media/*/*/" + name, "/media/*/" + name, "/media/*/*/" + name, filepath.Join(home, name)} {
		if m, _ := filepath.Glob(p); len(m) > 0 {
			return m[0]
		}
	}
	return ""
}

// list splits a setting written one per line or comma-separated.
func list(s string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == ',' }) {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// editedSuffix matches a folder name ending in one of the edited words: "Kreta - Edited", "Kreta Redigerat".
func editedSuffix(words string) *regexp.Regexp {
	var quoted []string
	for _, w := range list(words) {
		quoted = append(quoted, regexp.QuoteMeta(w))
	}
	if len(quoted) == 0 {
		return nil
	}
	return regexp.MustCompile(`(?i)\s*-?\s*(` + strings.Join(quoted, "|") + `)$`)
}
