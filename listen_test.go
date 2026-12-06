package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestSongKey(t *testing.T) {
	if songKey("Wolfie (Ola)") != songKey("wolfie ola") || songKey("Wolfie (Ola)") != "wolfieola" {
		t.Fatal(songKey("Wolfie (Ola)"))
	}
}

func TestAudioServer(t *testing.T) {
	f := filepath.Join(t.TempDir(), "song.mp3")
	os.WriteFile(f, []byte("0123456789"), 0o644)
	audioIDs = map[string]string{"abc": f}
	if err := startAudioServer(); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", audioBase+"/audio/abc", nil)
	req.Header.Set("Range", "bytes=2-4")
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != http.StatusPartialContent {
		t.Fatalf("range request: %v %v", err, res)
	}
	if b, _ := io.ReadAll(res.Body); string(b) != "234" {
		t.Fatalf("got %q", b)
	}
	for _, url := range []string{audioBase + "/audio/nope", audioBase + "/x"} {
		if res, _ := http.Get(url); res.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: %d", url, res.StatusCode)
		}
	}
	req, _ = http.NewRequest("GET", audioBase+"/audio/abc", nil)
	req.Host = "evil.example"
	if res, _ := http.DefaultClient.Do(req); res.StatusCode != http.StatusForbidden {
		t.Fatalf("other host: %d", res.StatusCode)
	}
}

func TestSongProject(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Sleepy")
	os.MkdirAll(dir, 0o755)
	for _, f := range []string{"Sleepy - before match backup.rpp", "Other.RPP", "Sleepy.rpp"} {
		os.WriteFile(filepath.Join(dir, f), nil, 0o644)
	}
	if got := filepath.Base(songProject(dir)); got != "Sleepy.rpp" {
		t.Fatalf("named after the folder: got %s", got)
	}
	os.Remove(filepath.Join(dir, "Sleepy.rpp"))
	if got := filepath.Base(songProject(dir)); got != "Other.RPP" {
		t.Fatalf("newest non-backup: got %s", got)
	}
}
