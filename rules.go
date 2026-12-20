package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Rule is one rule from Settings → Rules: what to watch, and the settings that kind needs (SourceConfig's fields,
// e.g. sites or serverHost; embedded, so they sit at the top level of the rule's JSON).
type Rule struct {
	SourceConfig
	Kind    string   `json:"kind"`    // folders, files, section, newest, undone, wiki, sites, server, ha
	Folder  string   `json:"folder"`  // the folder or drive the folder kinds look in
	File    string   `json:"file"`    // section: the file read in each folder, e.g. TODO.md
	Type    string   `json:"type"`    // newest: audio, pictures, pdf, or "" for any file
	DoneHow string   `json:"doneHow"` // undone: when a folder counts as done, see notDone
	DoneIn  string   `json:"doneIn"`  // undone: the other place, for "elsewhere"
	Seen    []string `json:"seen"`    // keys found when the rule was made: never a card, so only what comes later counts
}

// Watch returns a rule's cards. Ok false means it couldn't look (drive unplugged, no network): its cards are left alone.
func (a *App) Watch(r Rule) SourceResult {
	folder := expandHome(r.Folder)
	cfg := r.SourceConfig
	var res SourceResult
	switch r.Kind {
	case "section":
		res = a.section(folder, r)
	case "folders", "files":
		es, err := os.ReadDir(folder)
		if err != nil {
			return SourceResult{Items: []Found{}}
		}
		res = SourceResult{Ok: true, Items: newEntries(folder, r.Kind, es)}
	case "newest":
		res = newestFiles(r)
	case "undone":
		res = notDone(r)
	case "wiki":
		cfg.Wiki = r.Folder
		res = a.WikiDigest(cfg)
	case "sites":
		res = a.Sites(cfg)
	case "server":
		res = a.Server(cfg)
	case "ha":
		res = a.HomeAssistant(cfg)
	default:
		return SourceResult{Items: []Found{}}
	}
	res.Items = slices.DeleteFunc(res.Items, func(f Found) bool { return slices.Contains(r.Seen, f.Key) })
	return res
}

// section: the open lines under "## <Heading>" in the rule's file in each folder.
func (a *App) section(folder string, r Rule) SourceResult {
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

// newEntries: the folders (or files) in a folder, hidden ones left out.
func newEntries(folder, kind string, es []os.DirEntry) []Found {
	items := []Found{}
	for _, e := range es {
		name := e.Name()
		if strings.HasPrefix(name, ".") || e.IsDir() != (kind == "folders") {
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
