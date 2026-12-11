package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Found is one automatic task from a source. The page fills in the area from Settings.
type Found struct {
	Key     string `json:"key"`
	Title   string `json:"t"`
	Act     string `json:"act"`
	Src     string `json:"src"`
	Notes   string `json:"notes"`
	Open    string `json:"open"`    // what the card's source link opens: a web address, file or folder
	AutoPic string `json:"autoPic"` // a picture for the card (autopic.go), "" if none
	Project string `json:"project,omitempty"`
}

// SourceResult: Ok false means "couldn't look" (drive unplugged, no network), so the page leaves that source's tasks alone.
type SourceResult struct {
	Ok    bool    `json:"ok"`
	Items []Found `json:"items"`
}

// ---- Websites: down, or the HTTPS certificate runs out within two weeks ----

func (a *App) Sites(cfg SourceConfig) SourceResult {
	sites := list(cfg.Sites)
	if len(sites) == 0 {
		return SourceResult{Items: []Found{}}
	}
	type check struct {
		site   string
		err    error
		status int
		expiry time.Time
	}
	results := make([]check, len(sites))
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 10 * time.Second}
	for n, s := range sites {
		wg.Add(1)
		go func() { // the three sites are checked at the same time
			defer wg.Done()
			c := check{site: s}
			res, err := client.Get("https://" + s)
			if err != nil {
				c.err = err
			} else {
				res.Body.Close()
				c.status = res.StatusCode
				if res.TLS != nil && len(res.TLS.PeerCertificates) > 0 {
					c.expiry = res.TLS.PeerCertificates[0].NotAfter
				}
			}
			results[n] = c
		}()
	}
	wg.Wait()
	if !online() {
		return SourceResult{Items: []Found{}} // the laptop is offline, not the sites
	}
	out := SourceResult{Ok: true, Items: []Found{}}
	for _, c := range results {
		src := "site check"
		switch {
		case c.err != nil:
			out.Items = append(out.Items, Found{Key: "site:" + c.site + ":down", Title: c.site + " is down", Act: "Do", Src: src, Notes: shortErr(c.err), Open: "https://" + c.site})
		case c.status >= 400:
			out.Items = append(out.Items, Found{Key: "site:" + c.site + ":down", Title: c.site + " is down", Act: "Do", Src: src, Notes: fmt.Sprintf("HTTP %d", c.status), Open: "https://" + c.site})
		}
		if days := int(time.Until(c.expiry).Hours() / 24); !c.expiry.IsZero() && days < 14 {
			out.Items = append(out.Items, Found{Key: "site:" + c.site + ":cert", Title: fmt.Sprintf("%s's certificate runs out in %d days", c.site, days),
				Act: "Do", Src: src, Notes: "Renew it with your web host. Runs out " + c.expiry.Format("2 Jan 2006") + ".", Open: "https://" + c.site})
		}
	}
	return out
}

// online: can we reach a site that is always up? Stops an offline laptop from reporting every site as down.
func online() bool {
	c := &http.Client{Timeout: 5 * time.Second}
	res, err := c.Head("https://www.google.com")
	if err != nil {
		return false
	}
	res.Body.Close()
	return true
}

func shortErr(err error) string {
	s := err.Error()
	if i := strings.LastIndex(s, ": "); i >= 0 {
		s = s[i+2:] // "Get "https://x": dial tcp: lookup x: no such host" → "no such host"
	}
	return s
}

// ---- Photos: shoot folders in the photo folder without an edited one ("<shoot> - Edited") ----

var (
	shootName = regexp.MustCompile(`^\d{4}`) // shoots are named after when they were taken: "2026-09-02 KidsFest"
	photoExt  = map[string]bool{".jpg": true, ".jpeg": true, ".raf": true, ".rw2": true, ".dng": true, ".arw": true, ".cr3": true, ".nef": true}
)

func (a *App) Photos(cfg SourceConfig) SourceResult {
	root, editedName := findFolder(cfg.Photos), editedSuffix(cfg.EditedWords)
	if root == "" || editedName == nil {
		return SourceResult{Items: []Found{}}
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return SourceResult{Items: []Found{}}
	}
	var shoots, edited []string
	for _, d := range dirs {
		switch name := d.Name(); {
		case !d.IsDir():
		case editedName.MatchString(name):
			edited = append(edited, strings.ToLower(editedName.ReplaceAllString(name, "")))
		case shootName.MatchString(name):
			shoots = append(shoots, name)
		}
	}
	out := SourceResult{Ok: true, Items: []Found{}}
	for _, s := range unedited(shoots, edited) {
		photos, touched := countPhotos(filepath.Join(root, s))
		if photos == 0 {
			continue
		}
		notes := fmt.Sprintf("%d photos", photos)
		if touched > 0 {
			notes += fmt.Sprintf(", %d started in RapidRAW", touched)
		}
		out.Items = append(out.Items, Found{Key: "photo:" + s, Title: s, Act: "Do", Src: "photo drive", Notes: notes, Open: filepath.Join(root, s),
			AutoPic: cachedPicture(newestPhoto(filepath.Join(root, s)), false)})
	}
	return out
}

// unedited returns the shoots with no edited folder. They match when one name starts with the other:
// "2025 Sommar" ↔ "2025 Sommar Milou Rider - Redigerat", "2025 Franks, Höbollar, Kräftskiva" ↔ "2025 Franks, Höbollar - Redigerat".
func unedited(shoots, edited []string) []string {
	var out []string
	for _, s := range shoots {
		l, done := strings.ToLower(s), false
		for _, e := range edited {
			if strings.HasPrefix(l, e) || strings.HasPrefix(e, l) {
				done = true
			}
		}
		if !done {
			out = append(out, s)
		}
	}
	return out
}

// countPhotos counts photos in a folder and one level down, and RapidRAW sidecars (.rrdata) as a sign of work started.
func countPhotos(dir string) (photos, touched int) {
	for _, pattern := range []string{"*", "*/*"} {
		files, _ := filepath.Glob(filepath.Join(dir, pattern))
		for _, f := range files {
			ext := strings.ToLower(filepath.Ext(f))
			if photoExt[ext] {
				photos++
			} else if ext == ".rrdata" {
				touched++
			}
		}
	}
	return
}

// ---- Wiki: what changed yesterday, as one Read task a day ----

func (a *App) WikiDigest(cfg SourceConfig) SourceResult {
	wiki := expandHome(cfg.Wiki)
	if wiki == "" {
		return SourceResult{Items: []Found{}}
	}
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	today := time.Now().Format("2006-01-02")
	cmd := exec.Command("git", "-C", wiki, "log", "--since="+yesterday+" 00:00", "--until="+today+" 00:00", "--format=%s")
	b, err := cmd.Output()
	if err != nil {
		return SourceResult{Items: []Found{}}
	}
	out := SourceResult{Ok: true, Items: []Found{}}
	if s := strings.TrimSpace(string(b)); s != "" {
		subjects := strings.Split(s, "\n")
		out.Items = append(out.Items, Found{Key: "wiki:" + yesterday, Title: fmt.Sprintf("Yesterday in %s: %d changes", filepath.Base(wiki), len(subjects)),
			Act: "Read", Src: filepath.Base(wiki), Notes: strings.Join(subjects, " · "), Open: wiki})
	}
	return out
}
