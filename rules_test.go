package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWatch(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "old shoot"), 0o755)
	a := &App{}
	seen := a.Entries(dir)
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
	r := a.Watch(Rule{Folder: dir, Kind: "section", File: "PLATE.md", Heading: "Plate"})
	if !r.Ok || len(r.Items) != 1 || r.Items[0].Title != "Pick the cover" || r.Items[0].Src != "new shoot/PLATE.md" {
		t.Fatalf("section: %+v", r)
	}
}
