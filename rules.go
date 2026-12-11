package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Rule is one rule from Settings → Rules: watch a folder and make cards from what turns up in it.
type Rule struct {
	Folder  string   `json:"folder"`
	Kind    string   `json:"kind"`    // "folders", "files" or "section"
	File    string   `json:"file"`    // section: the file read in each project folder, e.g. TODO.md
	Heading string   `json:"heading"` // section: the "## <Heading>" whose lines become cards
	Seen    []string `json:"seen"`    // folders, files: what was there when the rule was made (never a card)
}

// Entries lists what is in a folder now: a new rule's starting point, so only what comes later becomes a card.
func (a *App) Entries(folder string) []string {
	names := []string{}
	es, _ := os.ReadDir(expandHome(folder))
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names
}

// Watch returns a rule's cards. Ok false when the folder isn't there (a drive unplugged): its cards are left alone.
func (a *App) Watch(r Rule) SourceResult {
	folder := expandHome(r.Folder)
	if r.Kind == "section" {
		if info, err := os.Stat(folder); err != nil || !info.IsDir() {
			return SourceResult{Items: []Found{}}
		}
		todos, err := a.ProjectTodos(SourceConfig{Repos: folder, Heading: r.Heading, TodoFile: r.File})
		if err != nil {
			return SourceResult{Items: []Found{}}
		}
		out := SourceResult{Ok: true, Items: []Found{}}
		for _, t := range todos {
			out.Items = append(out.Items, Found{Key: t.Key, Title: t.Title, Notes: t.Notes, Project: t.Project,
				Src: t.Project + "/" + todoFile(SourceConfig{TodoFile: r.File}), Open: t.Path, AutoPic: t.AutoPic})
		}
		return out
	}
	es, err := os.ReadDir(folder)
	if err != nil {
		return SourceResult{Items: []Found{}}
	}
	return SourceResult{Ok: true, Items: newEntries(folder, r.Kind, es, r.Seen)}
}

// newEntries: the folders (or files) that weren't there when the rule was made. Hidden ones are left out.
func newEntries(folder, kind string, es []os.DirEntry, seen []string) []Found {
	items := []Found{}
	for _, e := range es {
		name := e.Name()
		if strings.HasPrefix(name, ".") || e.IsDir() != (kind == "folders") || slices.Contains(seen, name) {
			continue
		}
		items = append(items, Found{Key: name, Title: name, Src: filepath.Base(folder), Open: filepath.Join(folder, name)})
	}
	return items
}

// PickFolder and PickFile open the desktop's own browse window; "" when cancelled.
func (a *App) PickFolder(start string) string {
	p, _ := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Folder to watch", DefaultDirectory: expandHome(start)})
	return p
}

func (a *App) PickFile(start string) string {
	p, _ := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "File to read in each folder", DefaultDirectory: expandHome(start)})
	return p
}
