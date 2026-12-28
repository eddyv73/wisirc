package ui

import (
	"sort"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/eddyv73/wisirc/internal/i18n"
	"github.com/eddyv73/wisirc/internal/irc"
	"github.com/eddyv73/wisirc/internal/state"
)

// maxPicks is how many buffers the quick switcher shows at once.
const maxPicks = 10

// pickerState is the quick switcher (Ctrl+K): a filter typed apart from the
// input line, so a half-written message survives it.
type pickerState struct {
	query string
	sel   int
	off   int // first visible row
}

type pick struct {
	ref   state.BufRef
	name  string // what is shown and matched
	where string // dimmed detail: the server, or "server"
}

// navRefs is the order the sidebar numbers show: Alt/Ctrl+1..9 and /go N
// follow what is on screen, so a collapsed server's channels are skipped.
func (m *Model) navRefs() []state.BufRef {
	var out []state.BufRef
	for _, r := range SidebarRows(m.st) {
		out = append(out, r.Ref)
	}
	return out
}

// goNumber switches to the n-th sidebar row (1-based); false if there is none.
func (m *Model) goNumber(n int) bool {
	refs := m.navRefs()
	if n < 1 || n > len(refs) {
		return false
	}
	m.switchTo(refs[n-1])
	return true
}

// digitKey reads "alt+3" or "ctrl+3"; 0 stands for 10.
func digitKey(key string) (int, bool) {
	for _, p := range []string{"alt+", "ctrl+"} {
		if d, ok := strings.CutPrefix(key, p); ok && len(d) == 1 && d[0] >= '0' && d[0] <= '9' {
			if d[0] == '0' {
				return 10, true
			}
			return int(d[0] - '0'), true
		}
	}
	return 0, false
}

// picks lists every buffer, collapsed servers included, best match first.
func (m *Model) picks(query string) []pick {
	q := strings.ToLower(strings.TrimSpace(query))
	type scored struct {
		p     pick
		score int
	}
	var all []scored
	for _, n := range m.st.Networks {
		if n.Name == "" {
			continue
		}
		for _, b := range n.Buffers {
			p := pick{ref: b.Ref, name: sanitize(b.Ref.Name), where: sanitize(n.Name)}
			if b.Kind == state.KindStatus {
				p.name, p.where = sanitize(n.Name), i18n.T("server")
			}
			score := 0
			if q != "" {
				name := strings.ToLower(p.name)
				bare := strings.TrimLeft(name, "#&!+")
				net := strings.ToLower(n.Name)
				switch {
				case strings.HasPrefix(bare, q) || strings.HasPrefix(name, q):
					score = 0
				case strings.Contains(name, q):
					score = 1
				case strings.Contains(net, q):
					score = 2
				default:
					continue
				}
			}
			all = append(all, scored{p, score})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].score < all[j].score })
	out := make([]pick, len(all))
	for i, s := range all {
		out[i] = s.p
	}
	return out
}

func (m *Model) openPicker() {
	m.dash, m.menu, m.overlay = nil, nil, nil
	m.picker = &pickerState{}
}

// goTo handles /go: a number is a sidebar row, anything else the best match.
func (m *Model) goTo(arg string) {
	if arg == "" {
		m.openPicker()
		return
	}
	if n, err := strconv.Atoi(arg); err == nil {
		if !m.goNumber(n) {
			m.errorLine(i18n.T("There is no buffer %d", n))
		}
		return
	}
	if list := m.picks(arg); len(list) > 0 {
		m.switchTo(list[0].ref)
		return
	}
	m.errorLine(i18n.T("No buffer matches %s", arg))
}

func (m *Model) pickerKey(msg tea.KeyPressMsg) tea.Cmd {
	p := m.picker
	list := m.picks(p.query)
	n := len(list)
	switch key := msg.String(); key {
	case "esc", "ctrl+k", "f1":
		m.picker = nil
	case "enter":
		if n > 0 {
			m.picker = nil
			m.switchTo(list[min(p.sel, n-1)].ref)
		}
	case "up", "shift+tab", "ctrl+p":
		if n > 0 {
			p.sel = (p.sel - 1 + n) % n
		}
	case "down", "tab", "ctrl+n":
		if n > 0 {
			p.sel = (p.sel + 1) % n
		}
	case "backspace":
		if r := []rune(p.query); len(r) > 0 {
			p.query, p.sel = string(r[:len(r)-1]), 0
		}
	case "ctrl+u":
		p.query, p.sel = "", 0
	case "ctrl+c":
		return m.quit("")
	default:
		if msg.Text != "" && msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 {
			p.query, p.sel = p.query+msg.Text, 0
		}
	}
	return nil
}

// pickerBox lays the switcher out near the top of the screen: its
// rectangle, the rows inside the border, and the visible picks.
func (m *Model) pickerBox() (r Rect, rows []string, vis []pick) {
	p := m.picker
	list := m.picks(p.query)
	if len(list) > 0 {
		p.sel = min(max(p.sel, 0), len(list)-1)
	}
	w := min(max(m.w/2, 44), m.w-4) // inside the border
	if w < 10 {
		return Rect{}, nil, nil
	}
	room := max(m.h-6, 1) // border, title, query and some margin
	show := min(len(list), maxPicks, room)
	if p.sel < p.off {
		p.off = p.sel
	}
	if p.sel >= p.off+show {
		p.off = p.sel - show + 1
	}
	p.off = min(max(p.off, 0), max(len(list)-show, 0))
	vis = list[p.off : p.off+show]

	pad := func(t string, n int) string { return t + strings.Repeat(" ", max(n-ansi.StringWidth(t), 0)) }
	title := ansi.Truncate(i18n.T("Go to…  (Esc closes)"), w, "…")
	rows = append(rows, adminButton.Render(pad(" "+title, w)))
	rows = append(rows, pad(" › "+ansi.Truncate(p.query, w-5, "…")+"▏", w))
	if len(vis) == 0 {
		rows = append(rows, dimStyle.Render(pad("   "+i18n.T("No matches"), w)))
	}
	nameW := 0
	for _, it := range vis {
		nameW = max(nameW, ansi.StringWidth(it.name))
	}
	nameW = min(nameW, (w-4)*2/3) // a long name is cut rather than hiding the server
	for i, it := range vis {
		name := pad(ansi.Truncate(it.name, nameW, "…"), nameW)
		where := ansi.Truncate(it.where, max(w-4-nameW-2, 0), "…")
		if p.off+i == p.sel {
			rows = append(rows, menuSelected.Render(pad(name+"  "+where, w-2)))
			continue
		}
		rows = append(rows, menuItem.Render(name+dimStyle.Render(pad("  "+where, w-2-ansi.StringWidth(name)))))
	}
	r = Rect{W: w + 2, H: len(rows) + 2}
	r.X = max((m.w-r.W)/2, 0)
	r.Y = max((m.h-r.H)/4, 0)
	return r, rows, vis
}

func (m *Model) renderPicker(out string) string {
	if m.picker == nil {
		return out
	}
	r, rows, _ := m.pickerBox()
	if rows == nil {
		return out
	}
	return Overlay(out, menuBox.Render(strings.Join(rows, "\n")), r.X, r.Y)
}

// pickerClick goes to the buffer under (x, y); a click outside closes it.
func (m *Model) pickerClick(x, y int) {
	r, _, vis := m.pickerBox()
	row := y - r.Y - 3 // border, title, query
	if x > r.X && x < r.X+r.W-1 && row >= 0 && row < len(vis) {
		m.picker = nil
		m.switchTo(vis[row].ref)
		return
	}
	if x < r.X || x >= r.X+r.W || y < r.Y || y >= r.Y+r.H {
		m.picker = nil
	}
}

// keyMenu opens, from the keyboard, the menu a right click would: the nick's
// if one is typed in the input (Tab completes it), else the active buffer's.
func (m *Model) keyMenu() {
	ref := m.st.Active
	b := m.st.Buffer(ref)
	if b == nil {
		return
	}
	l := m.Layout()
	x, y := l.Chat.X, l.Chat.Y
	for i, row := range SidebarRows(m.st) {
		if refKey(row.Ref) == refKey(ref) {
			if sy := i + 1 - m.sideScroll; sy >= 1 && sy < l.Sidebar.H {
				x, y = 2, sy
			}
		}
	}
	typed := strings.TrimSuffix(strings.TrimSpace(m.input.Value()), ":")
	if mem, ok := b.Members[irc.Fold(typed)]; ok && typed != "" && b.Kind == state.KindChannel {
		menu := NickMenu(ref, mem.Nick, x, y)
		m.menu = &menu
		m.input.SetValue("") // the nick was typed only to pick it
		return
	}
	var menu Menu
	switch {
	case ref.Network == "":
		menu = GlobalMenu()
	case b.Kind == state.KindStatus:
		menu = ServerMenu(ref, m.running(ref.Network), m.disabled[ref.Network], x, y)
	default:
		menu = ChannelMenu(ref, x, y)
	}
	m.menu = &menu
}
