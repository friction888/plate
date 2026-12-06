package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestServePicture(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	os.MkdirAll(pictureDir(), 0o755)
	os.WriteFile(filepath.Join(pictureDir(), "1.png"), []byte("png"), 0o644)
	for path, want := range map[string]int{"/picture/1.png": 200, "/picture/..%2Fplate.json": 404, "/picture/notes.txt": 404, "/picture/2.png": 404} {
		w := httptest.NewRecorder()
		servePicture(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", path, w.Code, want)
		}
	}
}
