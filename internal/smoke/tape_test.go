package smoke

import (
	"os"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kontrolplane/lekture/internal/deck"
	"github.com/kontrolplane/lekture/internal/meta"
	"github.com/kontrolplane/lekture/internal/model"
)

// press replays a vhs key directive against the model.
func press(t *testing.T, m model.Model, directive string) model.Model {
	t.Helper()
	var msg tea.KeyPressMsg
	switch directive {
	case "Right":
		msg = tea.KeyPressMsg{Code: tea.KeyRight}
	case "Left":
		msg = tea.KeyPressMsg{Code: tea.KeyLeft}
	case "Tab":
		msg = tea.KeyPressMsg{Code: tea.KeyTab}
	case "Enter":
		msg = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "Escape":
		msg = tea.KeyPressMsg{Code: tea.KeyEscape}
	case "Ctrl+E":
		msg = tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl}
	case "Ctrl+N":
		msg = tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}
	case "Ctrl+P":
		msg = tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl}
	case "Shift+G":
		msg = tea.KeyPressMsg{Code: 'g', ShiftedCode: 'G', Mod: tea.ModShift, Text: "G"}
	default:
		t.Fatalf("unhandled directive %q", directive)
	}
	next, _ := m.Update(msg)
	return next.(model.Model)
}

func typeRunes(m model.Model, s string) model.Model {
	for _, r := range s {
		next, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = next.(model.Model)
	}
	return m
}

func exampleModel(t *testing.T) (model.Model, *deck.Deck) {
	t.Helper()
	d, err := deck.Load("../../example/presentation.md", meta.Meta{})
	if err != nil {
		t.Skip("example deck not reachable")
	}
	return model.New(d.Slides, "../../example", d.Meta).WithSize(120, 40), d
}

func heading(md string) string {
	for _, l := range strings.Split(md, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "#") {
			return strings.TrimSpace(strings.TrimLeft(l, "# "))
		}
	}
	return "(untitled)"
}

// TestScreenshotTapeLandsOnIntendedSlides replays the key directives from
// vhs/screenshots.tape so the capture points stay correct even though the tape
// itself can only be run where vhs is installed.
func TestScreenshotTapeLandsOnIntendedSlides(t *testing.T) {
	m, d := exampleModel(t)

	// Screenshot 1: the overview of the deck, partly revealed.
	m = press(t, m, "Right")
	m = press(t, m, "Right")
	if got := heading(d.Slides[slideOf(t, m)].RawMarkdown); got != "what this deck covers" {
		t.Errorf("reveal.png would capture %q, want \"what this deck covers\"", got)
	}
	if view := m.View().Content; !strings.Contains(view, "(2/3)") {
		t.Errorf("reveal.png should show a partial reveal counter")
	}
	if view := m.View().Content; strings.Contains(view, "configuring") {
		t.Error("reveal.png should not show the final reveal's content")
	}

	// Screenshot 2: slide overview. One press finishes the reveals, one
	// passes "a deck is one markdown file", one lands on the slide.
	m = press(t, m, "Right")
	m = press(t, m, "Right")
	m = press(t, m, "Right")
	if got := heading(d.Slides[slideOf(t, m)].RawMarkdown); got != "what a slide can hold" {
		t.Errorf("overview.png would capture %q, want \"what a slide can hold\"", got)
	}

	// Screenshot 3: the code block slide. One press shows "images", three
	// walk the reveals of "revealing a slide in stages", the fifth lands on
	// the slide.
	for i := 0; i < 5; i++ {
		m = press(t, m, "Right")
	}
	idx := slideOf(t, m)
	if got := heading(d.Slides[idx].RawMarkdown); got != "running code" {
		t.Fatalf("code-block.png would capture %q, want \"running code\"", got)
	}
	if n := len(d.Slides[idx].CodeBlocks); n != 2 {
		t.Errorf("the code slide has %d code blocks, want 2 so Tab has something to select", n)
	}
	if d.Slides[idx].CodeBlocks[0].Language != "go" {
		t.Errorf("first block is %q, want go — Ctrl+E runs it for code-execution.png",
			d.Slides[idx].CodeBlocks[0].Language)
	}

	// Screenshot 5: the keymap overlay.
	m = typeRunes(m, "?")
	if !strings.Contains(m.View().Content, "Keybindings") {
		t.Error("help.png would not capture the keymap overlay")
	}
}

// slideOf reads the slide number out of the rendered status bar.
var pagingRe = regexp.MustCompile(`(\d+) / \d+`)

func slideOf(t *testing.T, m model.Model) int {
	t.Helper()
	match := pagingRe.FindStringSubmatch(stripANSI(m.View().Content))
	if match == nil {
		t.Fatal("no slide counter in the status bar")
	}
	var n int
	for _, r := range match[1] {
		n = n*10 + int(r-'0')
	}
	return n - 1
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

// TestTapesReferenceExistingAssets keeps the tape output paths and the README
// image references from drifting apart.
func TestTapesReferenceExistingAssets(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Skip("README not reachable")
	}
	tape, err := os.ReadFile("../../vhs/screenshots.tape")
	if err != nil {
		t.Skip("tape not reachable")
	}

	shots := regexp.MustCompile(`(?m)^Screenshot (\S+)`).FindAllStringSubmatch(string(tape), -1)
	if len(shots) == 0 {
		t.Fatal("no screenshots declared in the tape")
	}
	for _, s := range shots {
		path := s[1]
		if !strings.Contains(string(readme), strings.TrimPrefix(path, "assets/")) {
			t.Errorf("tape writes %s but the README never shows it", path)
		}
	}
}
