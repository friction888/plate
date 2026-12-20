package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestWatch(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "old shoot"), 0o755)
	a := &App{}
	var seen []string
	for _, f := range a.Watch(Rule{Folder: dir, Kind: "folders"}).Items {
		seen = append(seen, f.Key)
	}
	os.Mkdir(filepath.Join(dir, "new shoot"), 0o755)
	os.Mkdir(filepath.Join(dir, ".hidden"), 0o755)
	os.WriteFile(filepath.Join(dir, "new file.txt"), nil, 0o644)

	if r := a.Watch(Rule{Folder: dir, Kind: "folders", Seen: seen}); !r.Ok || len(r.Items) != 1 || r.Items[0].Title != "new shoot" {
		t.Fatalf("folders: %+v", r)
	}
	if r := a.Watch(Rule{Folder: dir, Kind: "files", Seen: seen}); len(r.Items) != 1 || r.Items[0].Title != "new file.txt" {
		t.Fatalf("files: %+v", r)
	}
	if r := a.Watch(Rule{Folder: filepath.Join(dir, "unplugged"), Kind: "folders"}); r.Ok {
		t.Fatal("a missing folder should leave its cards alone")
	}

	os.WriteFile(filepath.Join(dir, "new shoot", "PLATE.md"), []byte("## Plate\n- Pick the cover — the red one?\n"), 0o644)
	r := a.Watch(Rule{Folder: dir, Kind: "section", File: "PLATE.md", SourceConfig: SourceConfig{Heading: "Plate"}})
	if !r.Ok || len(r.Items) != 1 || r.Items[0].Title != "Pick the cover" || r.Items[0].Src != "new shoot/PLATE.md" {
		t.Fatalf("section: %+v", r)
	}
}

func TestNewest(t *testing.T) {
	dir := t.TempDir()
	song, mixes := filepath.Join(dir, "Wolfie (Ola)"), filepath.Join(dir, "Mixdowns")
	os.MkdirAll(song, 0o755)
	os.MkdirAll(mixes, 0o755)
	os.WriteFile(filepath.Join(song, "old.wav"), nil, 0o644)
	os.Chtimes(filepath.Join(song, "old.wav"), time.Now().Add(-time.Hour), time.Now().Add(-time.Hour))
	os.WriteFile(filepath.Join(mixes, "wolfie ola.mp3"), nil, 0o644)
	os.WriteFile(filepath.Join(song, "notes.txt"), nil, 0o644)
	r := (&App{}).Watch(Rule{Folder: dir, Kind: "newest", Type: "audio", SourceConfig: SourceConfig{MixdownFolder: "Mixdowns"}})
	if !r.Ok || len(r.Items) != 1 || r.Items[0].Notes != "wolfie ola.mp3" || r.Items[0].Audio == "" || r.Items[0].Act != "Listen" {
		t.Fatalf("got %+v", r)
	}
}

func TestMenuName(t *testing.T) {
	if n := menuName("[Desktop Entry]\nType=Application\nName=Dolphin\n[Desktop Action new]\nName=New window"); n != "Dolphin" {
		t.Fatalf("got %q", n)
	}
	if n := menuName("[Desktop Entry]\nName=Helper\nNoDisplay=true"); n != "" {
		t.Fatalf("hidden: got %q", n)
	}
}

func TestNotDone(t *testing.T) {
	dir, other := t.TempDir(), t.TempDir()
	for _, d := range []string{"KidsFest", "KidsFest - Redigerade", "Harbour", "Harbour/Edited", "Forest", "Empty"} {
		os.MkdirAll(filepath.Join(dir, d), 0o755)
	}
	for _, d := range []string{"KidsFest", "Forest"} {
		os.WriteFile(filepath.Join(dir, d, "a.jpg"), nil, 0o644)
	}
	os.Mkdir(filepath.Join(other, "forest"), 0o755)
	titles := func(r Rule) (out []string) {
		for _, f := range (&App{}).Watch(r).Items {
			out = append(out, f.Title)
		}
		return
	}
	words := SourceConfig{EditedWords: "Edited, Redigerade"}
	if got := titles(Rule{Kind: "undone", Folder: dir, DoneHow: "twin", SourceConfig: words}); len(got) != 2 { // Harbour, Forest
		t.Fatalf("twin: %q", got)
	}
	if got := titles(Rule{Kind: "undone", Folder: dir, DoneHow: "inside", SourceConfig: words}); len(got) != 2 || slices.Contains(got, "Harbour") {
		t.Fatalf("inside: %q", got)
	}
	if got := titles(Rule{Kind: "undone", Folder: dir, DoneHow: "elsewhere", DoneIn: other}); slices.Contains(got, "Forest") || !slices.Contains(got, "KidsFest") {
		t.Fatalf("elsewhere: %q", got)
	}
}
