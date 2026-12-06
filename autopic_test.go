package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepoPicture(t *testing.T) {
	dir := t.TempDir()
	write := func(p string) {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte("x"), 0o644)
	}
	dir = filepath.Join(dir, "gro")
	write("static/icon-16.png")
	write("static/bord_logo.svg") // an old logo: the one with the repo's name wins
	write("static/gro_logo.svg")
	write("node_modules/x/screenshot.png") // skipped folder
	if p, icon := repoPicture(dir); filepath.Base(p) != "gro_logo.svg" || !icon {
		t.Fatalf("logo first among logos and icons: %s %v", p, icon)
	}
	write("docs/screenshot-board.png")
	if p, icon := repoPicture(dir); filepath.Base(p) != "screenshot-board.png" || icon {
		t.Fatalf("a screenshot beats a logo: %s", p)
	}
	write("docs/shot.png")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# X\n\n<img src=\"docs/shot.png\" width=400>\n"), 0o644)
	if p, _ := repoPicture(dir); filepath.Base(p) != "shot.png" {
		t.Fatalf("the README's image wins: %s", p)
	}
}

func TestCachedPicture(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	src := filepath.Join(t.TempDir(), "big.png")
	f, _ := os.Create(src)
	png.Encode(f, image.NewRGBA(image.Rect(0, 0, 2000, 1000)))
	f.Close()
	name := cachedPicture(src, false)
	if !strings.HasPrefix(name, "auto-") || !strings.HasSuffix(name, ".jpg") {
		t.Fatalf("name %q", name)
	}
	in, _ := os.Open(filepath.Join(pictureDir(), name))
	img, _, err := image.Decode(in)
	if err != nil || img.Bounds().Dx() > 800 {
		t.Fatalf("not shrunk: %v %v", err, img.Bounds())
	}
	if again := cachedPicture(src, false); again != name {
		t.Fatal("made a second copy of the same picture")
	}
	if cachedPicture(filepath.Join(t.TempDir(), "missing.jpg"), false) != "" {
		t.Fatal("a missing file gave a picture")
	}
}

func TestTurn(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if b := turn(img, 6).Bounds(); b.Dx() != 2 || b.Dy() != 4 {
		t.Fatalf("a quarter turn should swap width and height: %v", b)
	}
	if b := turn(img, 1).Bounds(); b.Dx() != 4 {
		t.Fatal("upright changed")
	}
	if exifOrientation(strings.NewReader("not a jpeg")) != 1 {
		t.Fatal("no note should mean upright")
	}
}
