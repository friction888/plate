package main

import (
	"strings"
	"testing"
)

func TestHAProblems(t *testing.T) {
	s := func(id, state, class, name string) haState {
		return haState{EntityID: id, State: state, Attributes: map[string]any{"device_class": class, "friendly_name": name}}
	}
	states := []haState{
		s("sensor.knapp_battery", "12", "battery", "Ljusknapp Battery"),
		s("sensor.remote_battery", "80", "battery", "Remote Battery"),
		s("sensor.button_battery", "unavailable", "battery", "Button Battery"),
		s("sensor.phone_battery_level", "5", "battery", "Phone"), // phones are skipped
		s("binary_sensor.door_battery", "on", "battery", "Door"),
		s("light.hall", "unavailable", "", "Hall-Window"),
		s("light.lr", "on", "", "LR-Red-Floor"),
		s("media_player.tv", "unavailable", "", "TV"), // not a lamp or plug: ignored
	}
	var got []string
	for _, f := range haProblems(states) {
		got = append(got, f.Title)
	}
	if want := "Battery low: Ljusknapp|Battery dead? Button|Battery low: Door|Hall-Window is offline"; strings.Join(got, "|") != want {
		t.Fatalf("got %s", strings.Join(got, "|"))
	}
}
