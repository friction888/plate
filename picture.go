package main

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Pictures you pick for a task's card are copied into Plate's own folder, so the card keeps its picture
// even if the original moves. The page shows them through the local server: /picture/<name>.

var pictureExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true, ".svg": true}

func pictureDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "plate", "pictures")
}

// PickPicture shows a file picker and returns the copy's name, or "" if you cancelled.
func (a *App) PickPicture() (string, error) {
	home, _ := os.UserHomeDir()
	src, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Picture for the card",
		DefaultDirectory: home,
		Filters:          []runtime.FileFilter{{DisplayName: "Pictures", Pattern: "*.jpg;*.jpeg;*.png;*.webp;*.gif"}},
	})
	if err != nil || src == "" {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(src))
	if !pictureExt[ext] {
		return "", errors.New("not a picture: " + filepath.Base(src))
	}
	if err := os.MkdirAll(pictureDir(), 0o755); err != nil {
		return "", err
	}
	name := strconv.FormatInt(time.Now().UnixNano(), 10) + ext
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.Create(filepath.Join(pictureDir(), name))
	if err != nil {
		return "", err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return name, err
}

// servePicture serves a copied picture by name; a name with a slash or an unknown kind is refused.
func servePicture(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/picture/")
	if strings.ContainsAny(name, `/\`) || !pictureExt[strings.ToLower(filepath.Ext(name))] {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(pictureDir(), name))
}
