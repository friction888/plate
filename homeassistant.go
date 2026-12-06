package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Home Assistant: low batteries, and lamps and plugs that are offline.
// The address and token come from Settings → Sources, or (an option) from the Home Assistant connection Claude Code
// already has (~/.claude.json, mcpServers["home-assistant"]). Read only.

func haLogin() (base, auth string) {
	home, _ := os.UserHomeDir()
	b, err := os.ReadFile(filepath.Join(home, ".claude.json"))
	if err != nil {
		return "", ""
	}
	var cfg struct {
		MCPServers map[string]struct {
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if json.Unmarshal(b, &cfg) != nil {
		return "", ""
	}
	s := cfg.MCPServers["home-assistant"]
	return strings.TrimSuffix(s.URL, "/api/mcp"), s.Headers["Authorization"]
}

type haState struct {
	EntityID   string         `json:"entity_id"`
	State      string         `json:"state"`
	Attributes map[string]any `json:"attributes"`
}

func (a *App) HomeAssistant(cfg SourceConfig) SourceResult {
	base, auth := strings.TrimSuffix(strings.TrimSpace(cfg.HAURL), "/"), ""
	if t := strings.TrimSpace(cfg.HAToken); t != "" {
		auth = "Bearer " + t
	}
	if cfg.HAFromClaude {
		base, auth = haLogin()
	}
	if base == "" || auth == "" {
		return SourceResult{Items: []Found{}}
	}
	client := &http.Client{Timeout: 8 * time.Second}
	for _, b := range []string{base} {
		req, _ := http.NewRequest("GET", b+"/api/states", nil)
		req.Header.Set("Authorization", auth)
		res, err := client.Do(req)
		if err != nil {
			continue
		}
		var states []haState
		err = json.NewDecoder(res.Body).Decode(&states)
		res.Body.Close()
		if res.StatusCode == http.StatusOK && err == nil {
			items := haProblems(states)
			for n := range items {
				items[n].Open = b // Home Assistant's own page
			}
			return SourceResult{Ok: true, Items: items}
		}
	}
	return SourceResult{Items: []Found{}} // can't reach it: leave its tasks alone
}

func haProblems(states []haState) []Found {
	items := []Found{}
	for _, s := range states {
		name, _ := s.Attributes["friendly_name"].(string)
		if name == "" {
			name = s.EntityID
		}
		domain, _, _ := strings.Cut(s.EntityID, ".")
		class, _ := s.Attributes["device_class"].(string)
		switch {
		case class == "battery" && strings.HasSuffix(s.EntityID, "_battery_level"):
			// phones (Home Assistant's mobile app names them *_battery_level): not something to fix
		case class == "battery" && domain == "sensor" && s.State == "unavailable":
			items = append(items, Found{Key: "ha:battery:" + s.EntityID, Title: "Battery dead? " + strings.TrimSuffix(name, " Battery"),
				Act: "Do", Src: "Home Assistant", Notes: "Its battery sensor stopped reporting, which usually means an empty battery."})
		case class == "battery" && domain == "sensor":
			if pct, err := strconv.ParseFloat(s.State, 64); err == nil && pct < 20 {
				items = append(items, Found{Key: "ha:battery:" + s.EntityID, Title: "Battery low: " + strings.TrimSuffix(name, " Battery"),
					Act: "Do", Src: "Home Assistant", Notes: fmt.Sprintf("%.0f %% left", pct)})
			}
		case class == "battery" && domain == "binary_sensor" && s.State == "on": // "on" means low for this kind
			items = append(items, Found{Key: "ha:battery:" + s.EntityID, Title: "Battery low: " + name, Act: "Do", Src: "Home Assistant"})
		case (domain == "light" || domain == "switch") && s.State == "unavailable":
			items = append(items, Found{Key: "ha:offline:" + s.EntityID, Title: name + " is offline", Act: "Do", Src: "Home Assistant",
				Notes: "Check its power, or re-pair it in Home Assistant (" + s.EntityID + ")"})
		}
	}
	return items
}
