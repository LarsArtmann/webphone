package assets

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// tokenBlock extracts the {…} body following the first occurrence of
// marker (brace-matched, so nested blocks would survive too).
func tokenBlock(t *testing.T, css, marker string) string {
	t.Helper()
	i := strings.Index(css, marker)
	if i < 0 {
		t.Fatalf("marker %q not found in stylesheet", marker)
	}
	open := strings.Index(css[i:], "{")
	if open < 0 {
		t.Fatalf("marker %q has no opening brace", marker)
	}
	depth := 0
	for j := i + open; j < len(css); j++ {
		switch css[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[i+open+1 : j]
			}
		}
	}
	t.Fatalf("marker %q block is unterminated", marker)
	return ""
}

var tokenRe = regexp.MustCompile(`--[a-zA-Z0-9-]+\s*:\s*[^;]+;`)

func parseTokens(body string) map[string]string {
	out := map[string]string{}
	for _, m := range tokenRe.FindAllString(body, -1) {
		parts := strings.SplitN(m, ":", 2)
		name := strings.TrimSpace(parts[0])
		out[name] = strings.TrimSpace(strings.TrimSuffix(parts[1], ";"))
	}
	return out
}

// themeDependent must be defined by EVERY theme block of the one
// stylesheet: the island's surfaces read the same tokens as the shell
// since the 2026-12-01 merge, and a block missing one would leave a
// phone surface un-themed while the tabs around it switch.
var themeDependent = []string{
	"--bg", "--surface", "--surface-2", "--surface-3",
	"--border", "--border-strong", "--text", "--muted",
	"--accent", "--accent-strong", "--accent-soft",
	"--danger", "--danger-strong", "--warn", "--ok",
	"--on-accent", "--shadow",
	"--led", "--key", "--key-down",
}

// themeStable must exist in the dark :root block (values identical in
// every theme, so the light blocks inherit them by design).
var themeStable = []string{
	"--scrim", "--radius-sm", "--radius", "--radius-lg",
	"--text-xs", "--text-sm", "--text-md", "--text-lg",
	"--focus-ring", "--focus-ring-offset", "--ease",
}

func assertPresent(t *testing.T, label string, tokens map[string]string, names []string) {
	t.Helper()
	for _, name := range names {
		if _, ok := tokens[name]; !ok {
			t.Errorf("%s: token %s is missing (a surface reads it in this theme)", label, name)
		}
	}
}

// TestCSSThemeBlocksCarryTheFullSet pins the ONE-stylesheet token system
// (2026-12-01: the island stylesheet's mirrored block was merged into
// app.css): app.css's two light blocks (OS-following and manual
// data-theme) are one fact in two places and must stay identical, and
// every theme block defines the whole theme-dependent set — including
// the island's hardware tokens (LED, keycap).
func TestCSSThemeBlocksCarryTheFullSet(t *testing.T) {
	raw, err := fs.ReadFile(embedded, "app.css")
	if err != nil {
		t.Fatalf("read app.css: %v", err)
	}
	css := string(raw)

	dark := parseTokens(tokenBlock(t, css, ":root,\n:root[data-theme=\"dark\"]"))
	lightAuto := parseTokens(tokenBlock(t, css, ":root:not([data-theme])"))
	lightManual := parseTokens(tokenBlock(t, css, ":root[data-theme=\"light\"]"))

	if len(lightAuto) != len(lightManual) {
		t.Errorf("app.css light blocks diverge in size: auto %d vs manual %d tokens", len(lightAuto), len(lightManual))
	}
	for name, auto := range lightAuto {
		if _, ok := lightManual[name]; !ok || lightManual[name] != auto {
			t.Errorf("app.css light blocks diverge on %s: auto %q vs manual %q", name, auto, lightManual[name])
		}
	}
	for name := range lightManual {
		if _, ok := lightAuto[name]; !ok {
			t.Errorf("app.css manual light block defines %s, the OS-following block does not", name)
		}
	}

	all := append(append([]string{}, themeDependent...), themeStable...)
	assertPresent(t, "app.css dark", dark, all)
	assertPresent(t, "app.css light-auto", lightAuto, themeDependent)
	assertPresent(t, "app.css light-manual", lightManual, themeDependent)
}
