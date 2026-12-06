package main

import (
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
