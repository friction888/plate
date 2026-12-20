package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestSaveLoad(t *testing.T) {
	a := &App{path: filepath.Join(t.TempDir(), "sub", "plate.json")}

	if s, err := a.Load(); s != "" || err != nil {
		t.Fatalf("first run: got %q, %v", s, err)
	}
	if err := a.Save(`{"tasks":[]}`); err != nil {
		t.Fatal(err)
	}
	if s, _ := a.Load(); s != `{"tasks":[]}` {
		t.Fatalf("round trip: got %q", s)
	}
	if err := a.Save(`{broken`); err == nil {
		t.Fatal("broken JSON was saved")
	}
	if s, _ := a.Load(); s != `{"tasks":[]}` {
		t.Fatalf("broken save changed the file: %q", s)
	}
}

func TestSaveAtTheSameTime(t *testing.T) {
	a := &App{path: filepath.Join(t.TempDir(), "plate.json")}
	var wg sync.WaitGroup
	for n := 0; n < 50; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := a.Save(`{"tasks":[]}`); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}

func TestTakeInbox(t *testing.T) {
	a := &App{path: filepath.Join(t.TempDir(), "plate.json")}
	if got := a.TakeInbox(); len(got) != 0 {
		t.Fatalf("no inbox: %q", got)
	}
	os.WriteFile(filepath.Join(filepath.Dir(a.path), "inbox.md"), []byte("# from Claude\n- Call the printer — about the posters\n\n- [ ] Buy strings\n"), 0o644)
	if got := a.TakeInbox(); len(got) != 2 || got[0] != "Call the printer — about the posters" || got[1] != "Buy strings" {
		t.Fatalf("got %q", got)
	}
	if got := a.TakeInbox(); len(got) != 0 {
		t.Fatalf("taken twice: %q", got)
	}
}
