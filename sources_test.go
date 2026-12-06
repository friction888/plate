package main

import (
	"reflect"
	"testing"
)

func TestUnedited(t *testing.T) {
	shoots := []string{"2025 Sommar", "2025 Franks, Höbollar, Kräftskiva", "2026-09-02 KidsFest", "2026-03-10 MarsFest"}
	edited := []string{"2025 sommar milou rider", "2025 franks, höbollar", "2026-03-10 marsfest"}
	if got := unedited(shoots, edited); !reflect.DeepEqual(got, []string{"2026-09-02 KidsFest"}) {
		t.Fatalf("got %q", got)
	}
	if editedSuffix("Redigerat, Redigerade").ReplaceAllString("2025-06-23 Dublin Kreta - Redigerade", "") != "2025-06-23 Dublin Kreta" {
		t.Fatal("suffix not stripped")
	}
}
