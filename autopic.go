package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"image"
	"image/color"
	_ "image/gif" // registers GIF decoding for image.Decode
	"image/jpeg"
	_ "image/png" // registers PNG decoding
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Automatic card pictures: a repo card gets its README's first image, else a screenshot,
// else its logo or icon; a photo shoot its newest photo; a song a cover image in its folder. Plate keeps a small
// copy (the originals can be 20 MB camera photos) in its pictures folder and shows that. A picture picked by hand
// wins, and Settings can turn this off.

var (
	readmeImg   = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)|<img[^>]*\bsrc="([^"]+)"`)
	skipDirs    = map[string]bool{"node_modules": true, ".git": true, "build": true, "dist": true, "target": true, ".svelte-kit": true, "vendor": true, "test": true, "tests": true, "testdata": true, "mockups": true}
	readableExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".svg": true}
)

// repoPicture: the README's first local image, else a screenshot, else a logo, else an icon (looked for three
// folders deep). Logos and icons are marked, so the card shows them small on its colour instead of covering it.
func repoPicture(dir string) (path string, icon bool) {
	if b, err := os.ReadFile(filepath.Join(dir, "README.md")); err == nil {
		for _, m := range readmeImg.FindAllStringSubmatch(string(b), -1) {
			src := m[1] + m[2]
			if !strings.Contains(src, "://") && readableExt[strings.ToLower(filepath.Ext(src))] && fileExists(filepath.Join(dir, src)) {
				return filepath.Join(dir, src), false
			}
		}
	}
	var shots, logos, icons []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		depth := strings.Count(strings.TrimPrefix(p, dir), string(filepath.Separator))
		if d.IsDir() {
			if p != dir && (skipDirs[d.Name()] || depth > 3) {
				return filepath.SkipDir
			}
			return nil
		}
		name := strings.ToLower(d.Name())
		if !readableExt[filepath.Ext(name)] {
			return nil
		}
		switch {
		case strings.Contains(name, "screenshot"):
			shots = append(shots, p)
		case strings.Contains(name, "logo"):
			logos = append(logos, p)
		case strings.Contains(name, "icon"):
			icons = append(icons, p)
		}
		return nil
	})
	if len(shots) > 0 {
		sort.Strings(shots)
		return shots[0], false
	}
	for _, list := range [][]string{logos, icons} {
		if p := bestIcon(list, strings.ToLower(filepath.Base(dir))); p != "" {
			return p, true
		}
	}
	return "", false
}

// bestIcon prefers one with the repo's name in it (a repo keeps old logos too), then an SVG (sharp at any size),
// else the biggest file.
func bestIcon(list []string, repo string) string {
	sort.Strings(list)
	var named []string
	for _, p := range list {
		if strings.Contains(strings.ToLower(filepath.Base(p)), repo) {
			named = append(named, p)
		}
	}
	if len(named) > 0 {
		list = named
	}
	best, bestSize := "", int64(-1)
	for _, p := range list {
		if strings.HasSuffix(strings.ToLower(p), ".svg") {
			return p
		}
		if info, err := os.Stat(p); err == nil && info.Size() > bestSize {
			best, bestSize = p, info.Size()
		}
	}
	return best
}

// newestPhoto: the most recently changed photo in a shoot folder (and one level down). RAW files are skipped:
// the standard library can't read them.
func newestPhoto(dir string) string {
	var best string
	var bestTime int64
	for _, pattern := range []string{"*", "*/*"} {
		files, _ := filepath.Glob(filepath.Join(dir, pattern))
		for _, f := range files {
			ext := strings.ToLower(filepath.Ext(f))
			if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
				continue
			}
			if info, err := os.Stat(f); err == nil && info.ModTime().Unix() > bestTime {
				best, bestTime = f, info.ModTime().Unix()
			}
		}
	}
	return best
}

// songCover: cover.jpg, folder.png, artwork.jpg or front.jpg in a song folder.
func songCover(dir string) string {
	files, _ := filepath.Glob(filepath.Join(dir, "*"))
	for _, f := range files {
		base := strings.ToLower(strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)))
		ext := strings.ToLower(filepath.Ext(f))
		if (base == "cover" || base == "folder" || base == "artwork" || base == "front") && (ext == ".jpg" || ext == ".jpeg" || ext == ".png") {
			return f
		}
	}
	return ""
}

// cachedPicture makes (once) a small copy of a picture in Plate's pictures folder and returns its name, which
// starts with "icon-" for logos and icons. A changed original gets a new copy. "" when it can't be read.
func cachedPicture(src string, icon bool) string {
	info, err := os.Stat(src)
	if err != nil || src == "" {
		return ""
	}
	sum := sha1.Sum([]byte(src + strconv.FormatInt(info.ModTime().UnixNano(), 10)))
	prefix := "auto-"
	if icon {
		prefix = "icon-"
	}
	name := prefix + hex.EncodeToString(sum[:8])
	if strings.EqualFold(filepath.Ext(src), ".svg") {
		name += ".svg" // drawn, not pixels: copied as it is
	} else {
		name += ".jpg"
	}
	dst := filepath.Join(pictureDir(), name)
	if fileExists(dst) {
		return name
	}
	if err := os.MkdirAll(pictureDir(), 0o755); err != nil {
		return ""
	}
	if strings.HasSuffix(name, ".svg") {
		if copyFile(src, dst) != nil {
			return ""
		}
		return name
	}
	in, err := os.Open(src)
	if err != nil {
		return ""
	}
	defer in.Close()
	img, _, err := image.Decode(in)
	if err != nil {
		return ""
	}
	in.Seek(0, io.SeekStart)
	img = turn(shrink(img, 800), exifOrientation(in)) // a portrait photo is stored on its side with a note to turn it
	out, err := os.Create(dst)
	if err != nil {
		return ""
	}
	defer out.Close()
	if jpeg.Encode(out, img, &jpeg.Options{Quality: 82}) != nil {
		os.Remove(dst)
		return ""
	}
	return name
}

// shrink scales a picture down so its longest side is at most limit pixels, averaging each block of pixels
// (plain and good enough for a card background; no extra library needed).
func shrink(img image.Image, limit int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	step := (max(w, h) + limit - 1) / limit
	if step <= 1 {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, w/step, h/step))
	for y := 0; y < h/step; y++ {
		for x := 0; x < w/step; x++ {
			var r, g, bl, n uint32
			for dy := 0; dy < step; dy++ {
				for dx := 0; dx < step; dx++ {
					cr, cg, cb, _ := img.At(b.Min.X+x*step+dx, b.Min.Y+y*step+dy).RGBA()
					r, g, bl, n = r+cr, g+cg, bl+cb, n+1
				}
			}
			out.Set(x, y, color.RGBA{uint8(r / n >> 8), uint8(g / n >> 8), uint8(bl / n >> 8), 255})
		}
	}
	return out
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// exifOrientation reads a JPEG's orientation note (1 upright, 3 upside down, 6 and 8 turned a quarter), or 1.
func exifOrientation(r io.Reader) int {
	head := make([]byte, 64*1024) // the note sits near the start of the file
	n, _ := io.ReadFull(r, head)
	b := head[:n]
	i := bytes.Index(b, []byte("Exif\x00\x00"))
	if i < 0 || len(b) < i+14 {
		return 1
	}
	tiff := b[i+6:]
	var order binary.ByteOrder = binary.BigEndian
	if string(tiff[:2]) == "II" {
		order = binary.LittleEndian
	}
	ifd := int(order.Uint32(tiff[4:8]))
	if ifd+2 > len(tiff) {
		return 1
	}
	for e := 0; e < int(order.Uint16(tiff[ifd:])); e++ {
		at := ifd + 2 + e*12
		if at+12 > len(tiff) {
			break
		}
		if order.Uint16(tiff[at:]) == 0x0112 {
			return int(order.Uint16(tiff[at+8:]))
		}
	}
	return 1
}

// turn rotates a picture so it shows upright, by its orientation note.
func turn(img image.Image, orientation int) image.Image {
	if orientation != 3 && orientation != 6 && orientation != 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	var out *image.RGBA
	if orientation == 3 {
		out = image.NewRGBA(image.Rect(0, 0, w, h))
	} else {
		out = image.NewRGBA(image.Rect(0, 0, h, w))
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.At(b.Min.X+x, b.Min.Y+y)
			switch orientation {
			case 3:
				out.Set(w-1-x, h-1-y, c)
			case 6: // turned right
				out.Set(h-1-y, x, c)
			case 8: // turned left
				out.Set(y, w-1-x, c)
			}
		}
	}
	return out
}
