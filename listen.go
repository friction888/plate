package main

import (
	"crypto/sha1"
	"encoding/hex"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

var (
	audioMu  sync.Mutex
	audioIDs = map[string]string{} // id → path of every file a rule found, so the page never sends paths
	fileExts = map[string]map[string]bool{
		"audio":    {".wav": true, ".mp3": true, ".flac": true, ".ogg": true, ".m4a": true},
		"pictures": {".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true, ".heic": true, ".tif": true, ".tiff": true},
		"pdf":      {".pdf": true},
	}
)

// songKey joins names across folders: "Wolfie (Ola)" and "wolfie ola" are the same song.
func songKey(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}

// newestFiles: the newest file of a type in each folder of the rule's folder (by when it was last saved). Files in
// the rule's "own name" folder (MixdownFolder) each count for the folder they're named after; SkipFolder is left out.
// Audio gets a play button; a folder's REAPER project and cover picture go on its card.
func newestFiles(r Rule) SourceResult {
	root := findFolder(r.Folder)
	if root == "" {
		return SourceResult{Items: []Found{}} // the drive isn't plugged in: keep what's on the board
	}
	exts := fileExts[r.Type] // nil: any file
	type found struct {
		group, path string
		mod         int64
	}
	newest := map[string]found{}
	consider := func(group, path string) {
		if exts != nil && !exts[strings.ToLower(filepath.Ext(path))] || strings.HasPrefix(filepath.Base(path), ".") {
			return
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			return
		}
		k, mod := songKey(group), info.ModTime().Unix()
		if old, ok := newest[k]; !ok || mod > old.mod {
			newest[k] = found{group, path, mod}
		}
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return SourceResult{Items: []Found{}}
	}
	groupDirs := map[string]string{} // group key → its folder, for the project and picture of a file in the own-name folder
	for _, d := range dirs {
		if !d.IsDir() || (r.SkipFolder != "" && d.Name() == r.SkipFolder) {
			continue
		}
		groupDirs[songKey(d.Name())] = filepath.Join(root, d.Name())
		files, _ := os.ReadDir(filepath.Join(root, d.Name()))
		for _, f := range files {
			path := filepath.Join(root, d.Name(), f.Name())
			if r.MixdownFolder != "" && d.Name() == r.MixdownFolder {
				consider(strings.TrimSuffix(f.Name(), filepath.Ext(f.Name())), path)
			} else {
				consider(d.Name(), path)
			}
		}
	}
	out := SourceResult{Ok: true, Items: []Found{}}
	audioMu.Lock()
	defer audioMu.Unlock()
	for _, f := range newest {
		file := filepath.Base(f.path)
		item := Found{Key: songKey(f.group) + ":" + file + ":" + strconv.FormatInt(f.mod, 10), Title: f.group, Notes: file, Src: filepath.Base(root), Open: filepath.Dir(f.path)}
		if dir, ok := groupDirs[songKey(f.group)]; ok {
			if rpp := songProject(dir); rpp != "" {
				item.Open = rpp
			}
			item.AutoPic = cachedPicture(songCover(dir), false)
		}
		if fileExts["audio"][strings.ToLower(filepath.Ext(f.path))] {
			sum := sha1.Sum([]byte(f.path))
			item.Audio = hex.EncodeToString(sum[:8])
			item.Act = "Listen"
			// ponytail: ids pile up until Plate restarts; prune per scan if that ever matters
			audioIDs[item.Audio] = f.path
		}
		out.Items = append(out.Items, item)
	}
	return out
}

// The webview can't stream audio from Wails' own wails:// scheme on Linux (GStreamer doesn't read it), so mixdowns
// are served by a small HTTP server on 127.0.0.1 at a free port. It only answers requests addressed to itself
// (no other host name, so a website can't reach it by DNS tricks) and only plays files from the last scan.
var audioBase string

func startAudioServer() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	addr := ln.Addr().String()
	audioBase = "http://" + addr
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			http.Error(w, "wrong host", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/picture/") {
			servePicture(w, r) // card pictures (picture.go)
			return
		}
		serveAudio(w, r)
	}))
	return nil
}

// AudioBase tells the page where the audio server is, e.g. http://127.0.0.1:41234.
func (a *App) AudioBase() string { return audioBase }

// serveAudio plays files from the last scan. http.ServeFile handles Range requests, so the player can seek.
func serveAudio(w http.ResponseWriter, r *http.Request) {
	audioMu.Lock()
	path, ok := audioIDs[strings.TrimPrefix(r.URL.Path, "/audio/")]
	audioMu.Unlock()
	if !strings.HasPrefix(r.URL.Path, "/audio/") || !ok {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, path)
}
