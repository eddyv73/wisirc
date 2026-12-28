package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/eddyv73/wisirc/internal/irc"
	"github.com/eddyv73/wisirc/internal/state"
)

// threeBuffers leaves the sidebar as: 1 examplenet, 2 #lobby, 3 #dev.
func (h *harness) threeBuffers() {
	h.t.Helper()
	h.joinLobby()
	h.irc(":alice!k@h JOIN #dev")
}

func (h *harness) ctrl(r rune) {
	h.t.Helper()
	h.do(tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl})
}

func (h *harness) alt(r rune) {
	h.t.Helper()
	h.do(tea.KeyPressMsg{Code: r, Mod: tea.ModAlt})
}

func (h *harness) active() string { return h.m.st.Active.Network + "/" + h.m.st.Active.Name }

func TestCtrlAndAltDigitsGoToBuffer(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	h.ctrl('2')
	if got := h.active(); got != netName+"/#lobby" {
		t.Fatalf("Ctrl+2 went to %s", got)
	}
	h.alt('3')
	if got := h.active(); got != netName+"/#dev" {
		t.Fatalf("Alt+3 went to %s", got)
	}
	h.ctrl('1')
	if got := h.active(); got != netName+"/" {
		t.Fatalf("Ctrl+1 went to %s", got)
	}
	h.ctrl('9') // nothing there: stays
	if got := h.active(); got != netName+"/" {
		t.Fatalf("Ctrl+9 moved to %s", got)
	}
}

func TestSidebarShowsBufferNumbers(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	for _, row := range strings.Split(h.view(), "\n") {
		side := ansi.Cut(row, 0, h.m.Layout().Sidebar.W)
		if strings.Contains(side, "#dev") {
			if !strings.Contains(side, "3") {
				t.Fatalf("no number next to #dev: %q", side)
			}
			return
		}
	}
	t.Fatalf("#dev not in the sidebar:\n%s", h.view())
}

func TestDigitsFollowVisibleRows(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	h.send(eventMsg(irc.Event{Network: "darkstar", Kind: irc.EvConnected, Msg: irc.Message{Command: "001", Params: []string{"alice", "hi"}}}))
	h.m.st.Network(netName).Collapsed = true // its channels are hidden
	h.alt('2')
	if got := h.active(); got != "darkstar/" {
		t.Fatalf("Alt+2 with the first server collapsed went to %s", got)
	}
}

func TestQuickSwitcherFiltersAndSwitches(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	h.typeText("a medias")
	h.ctrl('k')
	v := h.view()
	if !strings.Contains(v, "#lobby") || !strings.Contains(v, "Go to") {
		t.Fatalf("Ctrl+K should list the buffers:\n%s", v)
	}
	h.typeText("de")
	if got := h.m.input.Value(); got != "a medias" {
		t.Fatalf("typing in the switcher changed the input: %q", got)
	}
	h.key(tea.KeyEnter)
	if got := h.active(); got != netName+"/#dev" {
		t.Fatalf("switcher went to %s", got)
	}
	if h.m.picker != nil || strings.Contains(h.view(), "Go to") {
		t.Fatalf("switcher still open:\n%s", h.view())
	}
	if got := h.m.input.Value(); got != "a medias" {
		t.Fatalf("input lost: %q", got)
	}
}

func TestQuickSwitcherArrowsBackspaceEsc(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	h.switchToRef(state.BufRef{Network: netName})
	h.ctrl('k')
	h.typeText("zz")
	if !strings.Contains(h.view(), "No matches") {
		t.Fatalf("no 'No matches' for zz:\n%s", h.view())
	}
	h.key(tea.KeyBackspace)
	h.key(tea.KeyBackspace)
	h.key(tea.KeyDown) // 1 examplenet, 2 #lobby
	h.key(tea.KeyEnter)
	if got := h.active(); got != netName+"/#lobby" {
		t.Fatalf("↓ Enter went to %s", got)
	}
	h.ctrl('k')
	h.key(tea.KeyEscape)
	if h.m.picker != nil {
		t.Fatal("Esc did not close the switcher")
	}
	if got := h.active(); got != netName+"/#lobby" {
		t.Fatalf("Esc moved to %s", got)
	}
}

func (h *harness) switchToRef(r state.BufRef) { h.m.switchTo(r) }

func TestQuickSwitcherMatchesNetworkAndCollapsed(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	h.m.st.Network(netName).Collapsed = true
	h.ctrl('k')
	h.typeText("dev")
	h.key(tea.KeyEnter)
	if got := h.active(); got != netName+"/#dev" {
		t.Fatalf("collapsed channel not reachable, went to %s", got)
	}
	h.ctrl('k')
	h.typeText("example")
	h.key(tea.KeyEnter)
	if got := h.active(); got != netName+"/" {
		t.Fatalf("server name should match its status buffer first, went to %s", got)
	}
}

func TestQuickSwitcherClick(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	h.ctrl('k')
	// the sidebar also shows #dev; the switcher's row is further right
	x, y := -1, -1
	for yy, line := range strings.Split(h.view(), "\n") {
		if i := strings.LastIndex(line, "#dev"); i >= 0 && ansi.StringWidth(line[:i]) > 25 {
			x, y = ansi.StringWidth(line[:i]), yy
		}
	}
	if x < 0 {
		t.Fatalf("#dev not in the switcher:\n%s", h.view())
	}
	h.send(click(x+1, y, tea.MouseLeft))
	if got := h.active(); got != netName+"/#dev" {
		t.Fatalf("click went to %s", got)
	}
	if h.m.picker != nil {
		t.Fatal("switcher still open after the click")
	}
}

func TestQuickSwitcherFromDashboard(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	h.key(tea.KeyF2)
	if h.m.dash == nil {
		t.Fatal("F2 did not open the dashboard")
	}
	h.ctrl('k')
	if h.m.dash != nil || h.m.picker == nil {
		t.Fatalf("Ctrl+K on the dashboard: dash=%v picker=%v", h.m.dash != nil, h.m.picker != nil)
	}
}

func TestGoCommand(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	h.run("/go 3")
	if got := h.active(); got != netName+"/#dev" {
		t.Fatalf("/go 3 went to %s", got)
	}
	h.run("/ir lob")
	if got := h.active(); got != netName+"/#lobby" {
		t.Fatalf("/ir lob went to %s", got)
	}
	h.run("/go nada")
	if !strings.Contains(h.activeLines(), "No buffer matches nada") {
		t.Fatalf("no error for /go nada:\n%s", h.activeLines())
	}
	h.run("/go")
	if h.m.picker == nil {
		t.Fatal("/go alone should open the switcher")
	}
}

func TestF3OpensMenuOfActiveBuffer(t *testing.T) {
	h := newHarness(t)
	h.threeBuffers()
	h.irc(":srv 353 alice = #lobby :alice @bob")
	h.switchToRef(state.BufRef{Network: netName, Name: "#lobby"})
	h.key(tea.KeyF3)
	if h.m.menu == nil || h.m.menu.Kind != MenuChannel || h.m.menu.Ref.Name != "#lobby" {
		t.Fatalf("F3 on #lobby: %+v", h.m.menu)
	}
	h.key(tea.KeyEscape)

	h.typeText("bo")
	h.key(tea.KeyTab) // completes to "bob: "
	h.key(tea.KeyF3)
	if h.m.menu == nil || h.m.menu.Kind != MenuNick || h.m.menu.Nick != "bob" {
		t.Fatalf("F3 with a nick typed: %+v", h.m.menu)
	}
	if got := h.m.input.Value(); got != "" {
		t.Fatalf("typed nick left in the input: %q", got)
	}
	h.key(tea.KeyEscape)
	h.m.input.SetValue("")

	h.switchToRef(state.BufRef{Network: netName})
	h.key(tea.KeyF3)
	if h.m.menu == nil || h.m.menu.Kind != MenuServer {
		t.Fatalf("F3 on the server: %+v", h.m.menu)
	}
	if !strings.Contains(h.view(), "Disconnect") && !strings.Contains(h.view(), "Connect") {
		t.Fatalf("server menu not drawn:\n%s", h.view())
	}
}
