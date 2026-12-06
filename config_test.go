package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigHelpers(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	os.MkdirAll(filepath.Join(home, "Pictures"), 0o755)
	if got := findFolder("Pictures"); got != filepath.Join(home, "Pictures") {
		t.Errorf("a folder name in the home folder: %q", got)
	}
	if got := findFolder("~/Pictures"); got != filepath.Join(home, "Pictures") {
		t.Errorf("~/: %q", got)
	}
	if findFolder("NoSuchDrive") != "" || findFolder("") != "" {
		t.Error("a missing folder should give \"\"")
	}
	if got := strings.Join(list("a.se\n b.com, ,c.org"), "|"); got != "a.se|b.com|c.org" {
		t.Errorf("list: %q", got)
	}
	re := editedSuffix("Edited, Redigerat")
	for _, name := range []string{"Kreta - Edited", "Kreta Redigerat", "kreta - EDITED"} {
		if re.ReplaceAllString(name, "") != strings.Split(name, " ")[0] {
			t.Errorf("edited suffix not stripped from %q", name)
		}
	}
	if editedSuffix("") != nil {
		t.Error("no words should mean no rule")
	}
	if m := diskNames("sdc1=Box01, sdd1 = Box02"); m["sdc1"] != "Box01" || m["sdd1"] != "Box02" {
		t.Errorf("diskNames: %v", m)
	}
	if serverName("me@nas") != "nas" || serverName("nas") != "nas" {
		t.Error("serverName")
	}
}
