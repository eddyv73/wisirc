package commands

import (
	"sort"
	"strings"

	"github.com/eddyv73/wisirc/internal/i18n"
)

// Spec describes one command for the suggestions shown while typing "/".
type Spec struct {
	Name    string   // what is completed, without the slash
	Aliases []string // other names Parse accepts
	Args    string   // argument hint; "" when the command takes none
	Desc    string   // one line, in the active language
}

// Catalog lists every command Parse understands. It is built on each call
// so the descriptions follow the active language.
func Catalog() []Spec {
	return []Spec{
		{"ban", nil, i18n.T("<nick>"), i18n.T("Ban a nick from this channel")},
		{"close", []string{"wc"}, "", i18n.T("Close this window (leaves the channel)")},
		{"connect", []string{"conectar", "server"}, i18n.T("<name|host> [port] [options]"), i18n.T("Connect to a saved server or a new one")},
		{"dashboard", []string{"panel"}, "", i18n.T("Show the servers dashboard")},
		{"export", []string{"exportar"}, i18n.T("halloy [file]"), i18n.T("Save your servers as a Halloy config")},
		{"go", []string{"ir", "buffer"}, i18n.T("[number|name]"), i18n.T("Go to a channel or private chat")},
		{"help", nil, "", i18n.T("Keys, mouse and commands")},
		{"join", []string{"j"}, i18n.T("#channel[,#other] [key]"), i18n.T("Join a channel")},
		{"kick", []string{"k"}, i18n.T("<nick> [reason]"), i18n.T("Kick a nick from this channel")},
		{"lang", []string{"idioma", "language"}, "[en|es]", i18n.T("Change the language")},
		{"me", nil, i18n.T("<action>"), i18n.T("Send an action (* you waves)")},
		{"mode", nil, i18n.T("[target] <modes> [args]"), i18n.T("Change channel or user modes")},
		{"msg", nil, i18n.T("<nick|#channel> <text>"), i18n.T("Send a message without opening a window")},
		{"nick", nil, i18n.T("<new>"), i18n.T("Change your nick")},
		{"part", []string{"leave"}, i18n.T("[#channel] [message]"), i18n.T("Leave a channel")},
		{"query", []string{"q"}, i18n.T("<nick> [text]"), i18n.T("Open a private conversation")},
		{"quit", []string{"exit"}, i18n.T("[message]"), i18n.T("Disconnect everything and close wisirc")},
		{"quote", []string{"raw"}, i18n.T("<IRC line>"), i18n.T("Send a raw IRC line")},
		{"theme", []string{"tema"}, i18n.T("[name]"), i18n.T("Change the colors")},
		{"topic", nil, i18n.T("[#channel] [text]"), i18n.T("Show or change the topic")},
		{"update", []string{"actualizar"}, "", i18n.T("Install the newest wisirc")},
		{"whois", []string{"wi"}, i18n.T("<nick>"), i18n.T("Who is this nick")},
	}
}

// Suggest returns the commands that match what is being typed: input is
// "/" plus the start of a name, with no space yet. Commands whose own name
// matches come first, then those matched by an alias; each group sorted.
func Suggest(input string) []Spec {
	if !strings.HasPrefix(input, "/") || strings.HasPrefix(input, "//") || strings.ContainsRune(input, ' ') {
		return nil
	}
	typed := strings.ToLower(input[1:])
	var byName, byAlias []Spec
	for _, s := range Catalog() {
		if strings.HasPrefix(s.Name, typed) {
			byName = append(byName, s)
			continue
		}
		for _, a := range s.Aliases {
			if strings.HasPrefix(a, typed) {
				byAlias = append(byAlias, s)
				break
			}
		}
	}
	sort.SliceStable(byName, func(i, j int) bool { return byName[i].Name < byName[j].Name })
	sort.SliceStable(byAlias, func(i, j int) bool { return byAlias[i].Name < byAlias[j].Name })
	return append(byName, byAlias...)
}

// Known reports whether name (without the slash) is a command or an alias.
func Known(name string) bool {
	name = strings.ToLower(name)
	for _, s := range Catalog() {
		if s.Name == name {
			return true
		}
		for _, a := range s.Aliases {
			if a == name {
				return true
			}
		}
	}
	return false
}
