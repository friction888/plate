package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// A home server, checked over SSH with a key login (Settings → Sources → server).
// One read-only script; it changes nothing on the server. Each line it prints is one fact.
const serverScript = `
echo "updates $(apt list --upgradable 2>/dev/null | tail -n +2 | wc -l)"
[ -e /var/run/reboot-required ] && echo reboot
systemctl --failed --no-legend --plain | awk '{print "failed " $1}'
docker ps -a --format 'container {{.Names}}|{{.Status}}'
df --output=source,pcent,target | tail -n +2 | while read s p t; do
  case "$t" in /|/srv/*) l=$(lsblk -no LABEL "$s" 2>/dev/null); echo "disk ${p%\%} ${l:-$(basename "$s")}";; esac
done
echo "backup $(find /srv/*/borg -maxdepth 1 -type f -printf '%T@\n' 2>/dev/null | sort -n | tail -1)"
`

func (a *App) Server(cfg SourceConfig) SourceResult {
	host := strings.TrimSpace(cfg.ServerHost)
	if host == "" || strings.HasPrefix(host, "-") { // a leading "-" would be read as an ssh option
		return SourceResult{Items: []Found{}}
	}
	cmd := exec.Command("ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=5", host, serverScript)
	out, err := cmd.Output()
	if err != nil {
		return SourceResult{Items: []Found{}} // unreachable (away from home, VPN off): leave its tasks
	}
	return SourceResult{Ok: true, Items: parseServer(string(out), time.Now(), diskNames(cfg.DiskNames), host)}
}

func parseServer(out string, now time.Time, names map[string]string, host string) []Found {
	items, name := []Found{}, serverName(host)
	add := func(key, title, act, notes string) {
		items = append(items, Found{Key: "server:" + key, Title: title, Act: act, Src: name, Notes: notes})
	}
	for _, line := range strings.Split(out, "\n") {
		kind, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
		switch kind {
		case "updates":
			if n, _ := strconv.Atoi(rest); n > 0 {
				add("updates", "Update "+name, "Do", fmt.Sprintf("%d updates waiting.", n))
			}
		case "reboot":
			add("reboot", "Restart "+name, "Do", "Updates need a restart to take effect.")
		case "failed":
			add("failed:"+rest, "Service failed: "+rest, "Do", "systemctl status "+rest)
		case "container":
			name, status, _ := strings.Cut(rest, "|")
			if containerTrouble(status) {
				add("container:"+name, "Container down: "+name, "Do", status)
			}
		case "disk":
			pct, where, _ := strings.Cut(rest, " ")
			if p, _ := strconv.Atoi(pct); p >= 90 {
				name := names[where]
				if name == "" {
					name = where
				}
				add("disk:"+where, name+" is "+pct+" % full", "Decide", "Free up space or move data. Disk: "+where)
			}
		case "backup":
			sec, err := strconv.ParseFloat(rest, 64)
			last := time.Unix(int64(sec), 0)
			if err != nil {
				continue // no borg backup folder on this server: nothing to check
			} else if now.Sub(last) > 36*time.Hour { // daily at 03:30, so over a day and a half means a missed run
				add("backup", "Backup is late", "Do", "Last backup: "+last.Format("2 Jan 15:04"))
			}
		}
	}
	return items
}

// diskNames reads "sdc1=Box01, sdd1=Box02": names for disks without labels (lsblk gives only the device).
func diskNames(s string) map[string]string {
	m := map[string]string{}
	for _, pair := range list(s) {
		if dev, name, ok := strings.Cut(pair, "="); ok {
			m[strings.TrimSpace(dev)] = strings.TrimSpace(name)
		}
	}
	return m
}

// containerTrouble: unhealthy, restarting, or stopped by a crash. Exit 0 and 143 (stopped on purpose) are fine.
func containerTrouble(status string) bool {
	if strings.Contains(status, "(unhealthy)") || strings.HasPrefix(status, "Restarting") {
		return true
	}
	if code, ok := strings.CutPrefix(status, "Exited ("); ok {
		code, _, _ = strings.Cut(code, ")")
		return code != "0" && code != "143"
	}
	return false
}

// serverName: "me@myserver" → "myserver", shown on its cards.
func serverName(host string) string {
	_, name, ok := strings.Cut(host, "@")
	if !ok {
		name = host
	}
	return name
}
