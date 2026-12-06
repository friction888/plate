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

// Mixdown is the newest audio file of one song on the music drive.
type Mixdown struct {
	Key     string `json:"key"`     // song + file + time: a new render counts as a new item to hear
	Song    string `json:"song"`    // the song folder's name, e.g. "Wrong Right"
	File    string `json:"file"`    // the file name
	Audio   string `json:"audio"`   // id for /audio/<id>; the page never sends paths
	Open    string `json:"open"`    // the song's REAPER project, else the folder the mixdown is in
	AutoPic string `json:"autoPic"` // a cover image in the song folder, if any
}

type MixdownList struct {
	Mounted bool      `json:"mounted"` // false: the drive isn't plugged in, so keep what's on the board
	Items   []Mixdown `json:"items"`
}

var (
	audioMu  sync.Mutex
	audioIDs = map[string]string{} // id → path, from the last scan only
	audioExt = map[string]bool{".wav": true, ".mp3": true, ".flac": true, ".ogg": true, ".m4a": true}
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

// Mixdowns lists the newest mixdown per song: audio files lying in a song's top-level folder
// (where REAPER renders land) and "- MIXDOWNS 01 -/<song>.*". The old Cubase folder is skipped.
func (a *App) Mixdowns(cfg SourceConfig) (MixdownList, error) {
	root := findFolder(cfg.Music)
	if root == "" {
		return MixdownList{Items: []Mixdown{}}, nil
	}
	type found struct {
		song, path string
		mod        int64
	}
	newest := map[string]found{}
	consider := func(song, path string) {
		if !audioExt[strings.ToLower(filepath.Ext(path))] {
			return
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			return
		}
		k, mod := songKey(song), info.ModTime().Unix()
		if old, ok := newest[k]; !ok || mod > old.mod {
			newest[k] = found{song, path, mod}
		}
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return MixdownList{}, err
	}
	songDirs := map[string]string{} // song key → its folder, to find the REAPER project of a mixdown in "- MIXDOWNS 01 -"
	for _, d := range dirs {
		if !d.IsDir() || (cfg.SkipFolder != "" && d.Name() == cfg.SkipFolder) {
			continue
		}
		songDirs[songKey(d.Name())] = filepath.Join(root, d.Name())
		files, _ := os.ReadDir(filepath.Join(root, d.Name()))
		for _, f := range files {
			path := filepath.Join(root, d.Name(), f.Name())
			if cfg.MixdownFolder != "" && d.Name() == cfg.MixdownFolder {
				consider(strings.TrimSuffix(f.Name(), filepath.Ext(f.Name())), path)
			} else {
				consider(d.Name(), path)
			}
		}
	}

	audioMu.Lock()
	defer audioMu.Unlock()
	audioIDs = map[string]string{}
	list := MixdownList{Mounted: true, Items: []Mixdown{}}
	for _, f := range newest {
		sum := sha1.Sum([]byte(f.path))
		id := hex.EncodeToString(sum[:8])
		audioIDs[id] = f.path
		file := filepath.Base(f.path)
		open, pic := filepath.Dir(f.path), ""
		if dir, ok := songDirs[songKey(f.song)]; ok {
			if rpp := songProject(dir); rpp != "" {
				open = rpp
			}
			pic = cachedPicture(songCover(dir), false)
		}
		list.Items = append(list.Items, Mixdown{
			Key: "listen:" + songKey(f.song) + ":" + file + ":" + strconv.FormatInt(f.mod, 10), Song: f.song, File: file, Audio: id, Open: open, AutoPic: pic,
		})
	}
	return list, nil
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
