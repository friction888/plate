package main

import (
	"strings"
	"testing"
	"time"
)

func TestParseServer(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.Local)
	out := `updates 24
reboot
failed nginx.service
container ok|Up 2 hours (healthy)
container sick|Up 2 hours (unhealthy)
container stopped|Exited (143) 3 months ago
container crashed|Exited (1) 2 hours ago
disk 11 BoxSys
disk 90 Box01
backup ` + "1764800000.5" // 2025-12-03, long ago
	var got []string
	for _, f := range parseServer(out, now, nil, "me@server") {
		got = append(got, f.Title)
	}
	want := "Update server|Restart server|Service failed: nginx.service|Container down: sick|Container down: crashed|Box01 is 90 % full|Backup is late"
	if strings.Join(got, "|") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(got, "|"), want)
	}
	fresh := "backup 1796500000\nupdates 0\nbackup " // recent backup, no updates; a server without a borg folder gives an empty "backup"
	if items := parseServer(fresh, now, nil, "me@server"); len(items) != 0 {
		t.Fatalf("expected nothing, got %v", items)
	}
}
