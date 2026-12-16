package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSlashShowsCommands(t *testing.T) {
	h := newHarness(t)
	h.joinLobby()
	h.typeText("/")
	v := h.view()
	for _, want := range []string{"/ban", "/join", "Join a channel", "/help"} {
		if !strings.Contains(v, want) {
			t.Errorf("%q not suggested after /:\n%s", want, v)
		}
	}
	h.typeText("w")
	v = h.view()
	if !strings.Contains(v, "/whois") || !strings.Contains(v, "/close (wc)") {
		t.Errorf("/w should offer /whois and /close (wc):\n%s", v)
	}
	if strings.Contains(v, "/join") {
		t.Errorf("/join still offered after /w:\n%s", v)
	}
	h.typeText("hois ")
	if strings.Contains(h.view(), "Who is this nick") {
		t.Errorf("suggestions still open after the name:\n%s", h.view())
	}
}

func TestSuggestionsNotForMessages(t *testing.T) {
	h := newHarness(t)
	h.joinLobby()
	for _, text := range []string{"hola", "//w"} {
		h.m.input.SetValue("")
		h.typeText(text)
		if strings.Contains(h.view(), "Join a channel") || strings.Contains(h.view(), "Who is this nick") {
			t.Errorf("suggestions for %q:\n%s", text, h.view())
		}
	}
}

func TestTabCompletesCommand(t *testing.T) {
	h := newHarness(t)
	h.joinLobby()
	h.typeText("/wh")
	h.key(tea.KeyTab)
	if got := h.m.input.Value(); got != "/whois " {
		t.Fatalf("Tab gave %q", got)
	}
}

func TestArrowsPickSuggestion(t *testing.T) {
	h := newHarness(t)
	h.joinLobby()
	h.m.history = []string{"un mensaje viejo"}
	h.m.histPos = 1
	h.typeText("/q") // query, quit, quote
	h.key(tea.KeyDown)
	h.key(tea.KeyDown)
	h.key(tea.KeyTab)
	if got := h.m.input.Value(); got != "/quote " {
		t.Fatalf("↓↓ Tab gave %q (history must not take over)", got)
	}
	h.m.input.SetValue("")
	h.typeText("/q")
	h.key(tea.KeyUp) // wraps to the last one
	h.key(tea.KeyTab)
	if got := h.m.input.Value(); got != "/quote " {
		t.Fatalf("↑ Tab gave %q", got)
	}
}

func TestEnterOnPartialCommand(t *testing.T) {
	h := newHarness(t)
	h.joinLobby()
	before := len(h.nets.sent())
	h.typeText("/jo")
	h.key(tea.KeyEnter)
	if got := h.m.input.Value(); got != "/join " {
		t.Fatalf("Enter on /jo gave %q", got)
	}
	if s := h.nets.sent(); len(s) != before {
		t.Fatalf("sent %v", s[before:])
	}
	// a command without arguments runs right away
	h.m.input.SetValue("")
	h.typeText("/hel")
	h.key(tea.KeyEnter)
	if h.m.overlay == nil || !strings.Contains(h.view(), "wisirc — help") {
		t.Fatalf("Enter on /hel did not open the help:\n%s", h.view())
	}
}

func TestEnterOnFullCommandRunsIt(t *testing.T) {
	h := newHarness(t)
	h.joinLobby()
	h.typeText("/nick")
	h.key(tea.KeyEnter) // a complete name runs as typed (here: its usage)
	if strings.Contains(h.m.input.Value(), "/nick") {
		t.Fatalf("Enter on a full name only completed: %q", h.m.input.Value())
	}
	h.typeText("/join #otro")
	h.key(tea.KeyEnter)
	if s := h.nets.sent(); len(s) == 0 || s[len(s)-1] != "JOIN #otro" {
		t.Fatalf("sent %v", s)
	}
}

func TestEscHidesSuggestions(t *testing.T) {
	h := newHarness(t)
	h.joinLobby()
	h.typeText("/w")
	h.key(tea.KeyEscape)
	if strings.Contains(h.view(), "Who is this nick") {
		t.Fatalf("still shown after Esc:\n%s", h.view())
	}
	if got := h.m.input.Value(); got != "/w" {
		t.Fatalf("Esc changed the input: %q", got)
	}
	h.typeText("h")
	if !strings.Contains(h.view(), "Who is this nick") {
		t.Fatalf("not back after typing:\n%s", h.view())
	}
}

func TestClickSuggestion(t *testing.T) {
	h := newHarness(t)
	h.joinLobby()
	h.typeText("/q")
	x, y := h.find("/quote")
	h.send(click(x+1, y, tea.MouseLeft))
	if got := h.m.input.Value(); got != "/quote " {
		t.Fatalf("click gave %q", got)
	}
}

func TestSuggestionsFitSmallWindow(t *testing.T) {
	h := newHarness(t)
	h.joinLobby()
	h.send(tea.WindowSizeMsg{Width: 60, Height: 12})
	h.typeText("/")
	rows := strings.Split(h.view(), "\n")
	if len(rows) != 12 {
		t.Fatalf("%d rows", len(rows))
	}
	if !strings.Contains(h.view(), "/ban") {
		t.Fatalf("first suggestion missing:\n%s", h.view())
	}
	if !strings.Contains(rows[len(rows)-2], "/") {
		t.Fatalf("input line covered:\n%s", h.view())
	}
	for i := 0; i < 30; i++ { // scrolls with the selection
		h.key(tea.KeyDown)
	}
	h.key(tea.KeyTab)
	if got := h.m.input.Value(); !strings.HasPrefix(got, "/") || got == "/" {
		t.Fatalf("after scrolling Tab gave %q", got)
	}
}

func TestSlashOnDashboardStartsCommand(t *testing.T) {
	h := newHarness(t)
	h.do(tea.KeyPressMsg{Code: tea.KeyF2})
	if h.m.dash == nil {
		t.Fatal("dashboard not open")
	}
	h.typeText("/")
	if h.m.dash != nil || h.m.input.Value() != "/" || !strings.Contains(h.view(), "/join") {
		t.Fatalf("dash=%v input=%q\n%s", h.m.dash != nil, h.m.input.Value(), h.view())
	}
}
