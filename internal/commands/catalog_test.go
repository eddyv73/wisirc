package commands

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func names(specs []Spec) []string {
	var out []string
	for _, s := range specs {
		out = append(out, s.Name)
	}
	return out
}

// Every name in Parse's switch is in the catalog and the other way round,
// so a new command cannot be added without showing up in the suggestions.
func TestCatalogMatchesParse(t *testing.T) {
	src, err := os.ReadFile("commands.go")
	if err != nil {
		t.Fatal(err)
	}
	inSwitch := map[string]bool{}
	for _, c := range regexp.MustCompile(`(?m)^\tcase ("[^:]*):`).FindAllStringSubmatch(string(src), -1) {
		for _, q := range regexp.MustCompile(`"([a-z]+)"`).FindAllStringSubmatch(c[1], -1) {
			inSwitch[q[1]] = true
		}
	}
	if len(inSwitch) < 20 {
		t.Fatalf("parsed only %d names from the switch: %v", len(inSwitch), inSwitch)
	}
	inCatalog := map[string]bool{}
	for _, s := range Catalog() {
		if s.Desc == "" {
			t.Errorf("/%s has no description", s.Name)
		}
		for _, n := range append([]string{s.Name}, s.Aliases...) {
			if inCatalog[n] {
				t.Errorf("%q listed twice", n)
			}
			inCatalog[n] = true
		}
	}
	for n := range inSwitch {
		if !inCatalog[n] {
			t.Errorf("/%s is handled by Parse but missing from Catalog", n)
		}
	}
	for n := range inCatalog {
		if !inSwitch[n] {
			t.Errorf("/%s is in Catalog but Parse does not handle it", n)
		}
	}
}

func TestSuggest(t *testing.T) {
	cases := map[string][]string{
		"/":      nil,                // everything; checked below
		"/w":     {"whois", "close"}, // close by its alias wc
		"/WH":    {"whois"},
		"/j":     {"join"},
		"/q":     {"query", "quit", "quote"},
		"/e":     {"export", "quit"}, // quit by its alias exit
		"/tema":  {"theme"},
		"/zz":    {},
		"/join ": nil, // past the name: no suggestions
		"//w":    nil, // a message starting with /
		"hola":   nil,
	}
	for in, want := range cases {
		got := names(Suggest(in))
		if in == "/" {
			if len(got) != len(Catalog()) {
				t.Errorf("Suggest(/) = %d commands, want all %d", len(got), len(Catalog()))
			}
			continue
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("Suggest(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestKnown(t *testing.T) {
	for _, n := range []string{"join", "J", "conectar", "exit"} {
		if !Known(n) {
			t.Errorf("%s not known", n)
		}
	}
	if Known("jo") || Known("") {
		t.Error("partial name known")
	}
}
