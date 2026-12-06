package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseTodos(t *testing.T) {
	md := `# TODO

## Me

- [ ] Listen to the **new mix**
  and say if the bass is too loud.
- [x] Already done
  more about the done one
- Decide: ` + "`gro`" + ` creative tools?
  - a detail, not part of the title
1. Numbered item

## Next

- [ ] Not for me
`
	want := []string{
		"Listen to the new mix and say if the bass is too loud.",
		"Decide: gro creative tools?",
		"Numbered item",
	}
	if got := parseTodos(md, "Me"); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	if got := parseTodos("## Next\n- nothing\n", "Me"); len(got) != 0 {
		t.Fatalf("no Me section: got %q", got)
	}
}

func TestSplitTitle(t *testing.T) {
	if ti, n := splitTitle("Paint Fast Sketch — decide: a canvas tile?"); ti != "Paint Fast Sketch" || n != "decide: a canvas tile?" {
		t.Fatalf("%q %q", ti, n)
	}
	if ti, n := splitTitle("No dash here"); ti != "No dash here" || n != "" {
		t.Fatalf("%q %q", ti, n)
	}
}

func TestTickTodo(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, "dev", "proj", "TODO.md")
	os.MkdirAll(filepath.Dir(path), 0o755)
	md := "# TODO\n\n## Me\n\n- [ ] Listen — the new mix\n- Plain item — no box\n\n## Next\n\n- [ ] Listen — the new mix\n"
	os.WriteFile(path, []byte(md), 0o644)
	cfg := SourceConfig{Repos: filepath.Join(home, "dev"), Heading: "Me"}
	a := &App{}
	read := func() string { b, _ := os.ReadFile(path); return string(b) }

	if err := a.TickTodo(cfg, path, "proj:Listen — the new mix", true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(), "## Me\n\n- [x] Listen — the new mix\n") || !strings.Contains(read(), "## Next\n\n- [ ] Listen") {
		t.Fatalf("tick touched the wrong line:\n%s", read())
	}
	a.TickTodo(cfg, path, "proj:Plain item — no box", true)
	if !strings.Contains(read(), "- [x] Plain item — no box") {
		t.Fatalf("plain item not ticked:\n%s", read())
	}
	a.TickTodo(cfg, path, "proj:Listen — the new mix", false)
	if !strings.Contains(read(), "## Me\n\n- [ ] Listen — the new mix\n") {
		t.Fatalf("untick failed:\n%s", read())
	}
	if err := a.TickTodo(cfg, filepath.Join(home, "elsewhere.md"), "x", true); err == nil {
		t.Fatal("a file outside ~/dev/*/TODO.md was accepted")
	}
}
