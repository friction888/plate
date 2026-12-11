package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// TodoItem is one line under "## <heading>" in a project's TODO.md: something only you can do (listen,
// decide, try, give an OK). The heading is set in Settings → Sources.
// The json tags set the field names the web page sees.
type TodoItem struct {
	Key     string `json:"key"`     // project + text: a changed line counts as a new item
	Project string `json:"project"` // the repo folder, e.g. "gro"
	Text    string `json:"text"`    // the whole line, used to guess the action
	Title   string `json:"title"`   // before " — ": a few words for the card
	Notes   string `json:"notes"`   // after " — ": the details
	Path    string `json:"path"`
	AutoPic string `json:"autoPic"` // the repo's picture (autopic.go), "" if none
}

// splitTitle: lines are written "Short title — details". A line without " — " is all title.
func splitTitle(text string) (title, notes string) {
	if t, n, ok := strings.Cut(text, " — "); ok {
		return strings.TrimSpace(t), strings.TrimSpace(n)
	}
	return text, ""
}

// ProjectTodos reads <repos>/*/TODO.md (Settings → Sources). Plate only reads these files; ticking a card is the
// one change it makes (TickTodo).
func (a *App) ProjectTodos(cfg SourceConfig) ([]TodoItem, error) {
	root := expandHome(cfg.Repos)
	if root == "" || cfg.Heading == "" {
		return []TodoItem{}, nil
	}
	files, err := filepath.Glob(filepath.Join(root, "*", todoFile(cfg)))
	if err != nil {
		return nil, err
	}
	items := []TodoItem{} // not nil, so JavaScript gets [] instead of null
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue // one unreadable file shouldn't hide the rest
		}
		project := filepath.Base(filepath.Dir(f))
		lines := parseTodos(string(b), cfg.Heading)
		pic := ""
		if len(lines) > 0 { // only look for a picture in repos that have items
			pic = cachedPicture(repoPicture(filepath.Dir(f)))
		}
		for _, text := range lines {
			title, notes := splitTitle(text)
			items = append(items, TodoItem{Key: project + ":" + text, Project: project, Text: text, Title: title, Notes: notes, Path: f, AutoPic: pic})
		}
	}
	return items, nil
}

var (
	bullet = regexp.MustCompile(`^(?:[-*]|\d+\.)\s+(?:\[( |x|X)\]\s+)?(.*)$`)
	markup = strings.NewReplacer("**", "", "__", "", "`", "")
)

// todoLine is one item under "## <heading>": its text (continuation lines joined on), which line of the file it
// starts on, and whether it's ticked ("- [x]").
type todoLine struct {
	text   string
	line   int
	ticked bool
}

// todoLines reads the items under "## <heading>": top-level list lines, with indented continuation lines joined
// on. Sub-bullets are details, not part of the title.
func todoLines(md, heading string) []todoLine {
	var out []todoLine
	in := false
	for n, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(line, "#") {
			in = strings.EqualFold(strings.TrimSpace(strings.TrimLeft(line, "#")), heading) && strings.HasPrefix(line, "## ")
			continue
		}
		if !in || strings.TrimSpace(line) == "" {
			continue
		}
		if m := bullet.FindStringSubmatch(line); m != nil {
			out = append(out, todoLine{markup.Replace(strings.TrimSpace(m[2])), n, m[1] == "x" || m[1] == "X"})
		} else if strings.HasPrefix(line, " ") && len(out) > 0 {
			if t := strings.TrimSpace(line); !bullet.MatchString(t) {
				out[len(out)-1].text += " " + markup.Replace(t)
			}
		}
	}
	return out
}

// parseTodos returns the open items. Ticked ones are skipped: the source says they're done.
func parseTodos(md, heading string) []string {
	var out []string
	for _, l := range todoLines(md, heading) {
		if !l.ticked {
			out = append(out, l.text)
		}
	}
	return out
}

var checkbox = regexp.MustCompile(`^((?:[-*]|\d+\.)\s+)(\[[ xX]\]\s+)?`)

// TickTodo ticks (or unticks) a "## <heading>" line when its card is ticked in Plate:
// "- [ ]" becomes "- [x]", so agents see it's done. The only change Plate makes outside its own data. It only
// touches <projects folder>/*/TODO.md, only the "## <heading>" section, and only the one line whose text matches the card.
func (a *App) TickTodo(cfg SourceConfig, path, key string, done bool) error {
	if ok, _ := filepath.Match(filepath.Join(expandHome(cfg.Repos), "*", todoFile(cfg)), path); !ok || cfg.Repos == "" {
		return errors.New("not a project TODO.md: " + path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	project := filepath.Base(filepath.Dir(path))
	lines := strings.Split(string(b), "\n")
	for _, l := range todoLines(string(b), cfg.Heading) {
		if project+":"+l.text != key || l.ticked == done {
			continue
		}
		box := "[ ] "
		if done {
			box = "[x] "
		}
		lines[l.line] = checkbox.ReplaceAllString(lines[l.line], "${1}"+box)
		info, _ := os.Stat(path)
		tmp := path + ".plate-tmp"
		if err := os.WriteFile(tmp, []byte(strings.Join(lines, "\n")), info.Mode().Perm()); err != nil {
			return err
		}
		return os.Rename(tmp, path) // whole file at once, so an agent never reads it half written
	}
	return nil // already as asked, or the line is gone: nothing to do
}

// todoFile is the file each project keeps its list in: TODO.md unless a rule names another.
func todoFile(cfg SourceConfig) string {
	if cfg.TodoFile == "" {
		return "TODO.md"
	}
	return cfg.TodoFile
}
