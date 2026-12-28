package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/eddyv73/wisirc/internal/commands"
)

// maxSuggestions is how many commands the list shows at once.
const maxSuggestions = 8

// maxArgsW caps the argument-hint column.
const maxArgsW = 18

// suggState is the command list shown while typing "/name". It belongs to
// the input text in forText: typing anything else starts it over.
type suggState struct {
	forText string
	sel     int
	off     int  // first visible row
	hidden  bool // closed with Esc
}

// suggestions returns the commands to offer for the current input, or nil.
func (m *Model) suggestions() []commands.Spec {
	if m.menu != nil || m.picker != nil || m.overlay != nil || m.admin != nil || m.dash != nil || m.setup != nil {
		return nil
	}
	v := m.input.Value()
	if v != m.sugg.forText {
		m.sugg = suggState{forText: v}
	}
	if m.sugg.hidden {
		return nil
	}
	list := commands.Suggest(v)
	if len(list) > 0 {
		m.sugg.sel = min(max(m.sugg.sel, 0), len(list)-1)
	}
	return list
}

// suggestKey handles a key while the list is open; false means the key is
// not for the list.
func (m *Model) suggestKey(key string) (handled bool, submit bool) {
	list := m.suggestions()
	if len(list) == 0 {
		return false, false
	}
	n := len(list)
	switch key {
	case "up":
		m.sugg.sel = (m.sugg.sel - 1 + n) % n
	case "down":
		m.sugg.sel = (m.sugg.sel + 1) % n
	case "tab":
		m.pickSuggestion(list[m.sugg.sel])
	case "esc":
		m.sugg.hidden = true
	case "enter":
		if commands.Known(strings.TrimPrefix(m.input.Value(), "/")) {
			return false, false // a full name runs as typed
		}
		s := list[m.sugg.sel]
		m.pickSuggestion(s)
		return true, s.Args == "" // nothing to add: run it now
	default:
		return false, false
	}
	return true, false
}

func (m *Model) pickSuggestion(s commands.Spec) {
	v := "/" + s.Name
	if s.Args != "" {
		v += " "
	}
	m.input.SetValue(v)
	m.input.CursorEnd()
	m.sugg = suggState{forText: v}
}

// suggBox places the list right above the input line: its rectangle and
// the index of its first row, or ok false when there is no room.
func (m *Model) suggBox(l Layout, list []commands.Spec) (r Rect, rows []string, ok bool) {
	if len(list) == 0 || l.Input.H == 0 {
		return Rect{}, nil, false
	}
	room := l.Input.Y - 2 // rows above the input, minus the border
	vis := min(len(list), maxSuggestions, room)
	if vis < 1 {
		return Rect{}, nil, false
	}
	s := &m.sugg
	if s.sel < s.off {
		s.off = s.sel
	}
	if s.sel >= s.off+vis {
		s.off = s.sel - vis + 1
	}
	s.off = min(max(s.off, 0), len(list)-vis)

	label := func(c commands.Spec) string {
		typed := strings.ToLower(strings.TrimPrefix(m.input.Value(), "/"))
		out := "/" + c.Name
		if !strings.HasPrefix(c.Name, typed) {
			for _, a := range c.Aliases {
				if strings.HasPrefix(a, typed) {
					out += " (" + a + ")"
					break
				}
			}
		}
		return out
	}
	nameW, argsW := 0, 0
	for _, c := range list {
		nameW = max(nameW, ansi.StringWidth(label(c)))
		argsW = max(argsW, ansi.StringWidth(c.Args))
	}
	argsW = min(argsW, maxArgsW) // a long hint is cut rather than pushing every description away
	maxW := m.w - l.Input.X - 4  // border and padding
	if maxW < 10 {
		return Rect{}, nil, false
	}
	w := 0
	type row struct{ name, args, desc string }
	var parts []row
	for _, c := range list[s.off : s.off+vis] {
		p := row{label(c), c.Args, c.Desc}
		w = max(w, nameW+2+argsW+2+ansi.StringWidth(p.desc))
		parts = append(parts, p)
	}
	w = min(w, maxW)
	for i, p := range parts {
		pad := func(t string, n int) string { return t + strings.Repeat(" ", max(n-ansi.StringWidth(t), 0)) }
		plain := pad(p.name, nameW) + "  " + pad(ansi.Truncate(p.args, argsW, "…"), argsW) + "  " + p.desc
		plain = pad(ansi.Truncate(plain, w, "…"), w)
		if s.off+i == s.sel {
			rows = append(rows, menuSelected.Render(plain))
			continue
		}
		// name stands out, the hint and description are dimmed
		name := ansi.Truncate(pad(p.name, nameW), w, "…")
		rest := ""
		if nw := ansi.StringWidth(name); nw < w {
			rest = ansi.Truncate(plain[len(pad(p.name, nameW)):], w-nw, "…")
			rest = pad(rest, w-nw)
		}
		rows = append(rows, menuItem.Render(adminButton.Render(name)+dimStyle.Render(rest)))
	}
	r = Rect{X: l.Input.X, Y: l.Input.Y - vis - 2, W: w + 4, H: vis + 2}
	return r, rows, true
}

func (m *Model) renderSuggestions(out string, l Layout) string {
	list := m.suggestions()
	r, rows, ok := m.suggBox(l, list)
	if !ok {
		return out
	}
	return Overlay(out, menuBox.Render(strings.Join(rows, "\n")), r.X, r.Y)
}

// clickSuggestion completes the command under (x, y); false if the click
// is not on the list.
func (m *Model) clickSuggestion(x, y int) bool {
	list := m.suggestions()
	r, _, ok := m.suggBox(m.Layout(), list)
	if !ok || x <= r.X || x >= r.X+r.W-1 || y <= r.Y || y >= r.Y+r.H-1 {
		return false
	}
	m.pickSuggestion(list[m.sugg.off+y-r.Y-1])
	return true
}
