package assets

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	commentRe  = regexp.MustCompile(`(?s)/\*.*?\*/`)
	selectorRe = regexp.MustCompile(`([^{};]+)\{`)
)

// TestStylesUseLogicalProperties keeps the two owned stylesheets
// RTL-ready (M24.5, idea L4): reading-flow spacing, borders and
// alignment use LOGICAL properties (margin-inline-*, padding-inline-*,
// border-inline-*, text-align: start) so a future RTL locale mirrors
// correctly. Position offsets for fixed chrome (left:/right: anchors)
// are exempt — they are deliberately physical placements, and the two
// snippet/lightbox offsets already use inset-inline-*.
func TestStylesUseLogicalProperties(t *testing.T) {
	banned := []string{
		"margin-left", "margin-right",
		"padding-left", "padding-right",
		"border-left", "border-right",
		"text-align: left", "text-align: right",
	}
	for _, name := range []string{"app.css", filepath.Join("island", "style.css")} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			for _, physical := range banned {
				if strings.HasPrefix(trimmed, physical) {
					t.Errorf("%s:%d uses physical %q — use the logical property (RTL readiness, M24.5)", name, i+1, physical)
				}
			}
		}
	}
}

// TestIslandGenericSelectorsAreScoped pins the cascade-layer contract
// (island/style.css header): every island-owned selector that carries a
// class must either sit under .island or use the wp- namespace. An
// unscoped generic class (.card, .badge, .hint, .status ...) leaks into
// the tab region, where unlayered rules beat every layered Tailwind
// utility and a library component shipping the same class name would
// silently inherit the island's look.
func TestIslandGenericSelectorsAreScoped(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("island", "style.css"))
	if err != nil {
		t.Fatalf("read island/style.css: %v", err)
	}
	css := commentRe.ReplaceAllString(string(raw), "")
	classRe := regexp.MustCompile(`\.([a-zA-Z_][\w-]*)`)
	for _, m := range selectorRe.FindAllStringSubmatch(css, -1) {
		prelude := strings.TrimSpace(m[1])
		if strings.HasPrefix(prelude, "@") || strings.HasPrefix(prelude, ":root") {
			continue
		}
		for part := range strings.SplitSeq(prelude, ",") {
			classes := classRe.FindAllStringSubmatch(part, -1)
			if len(classes) == 0 || strings.Contains(part, ".island") {
				continue
			}
			namespaced := false
			for _, c := range classes {
				if strings.HasPrefix(c[1], "wp-") {
					namespaced = true
				}
			}
			if !namespaced {
				t.Errorf("island/style.css selector %q is a generic class outside .island — scope it or give it the wp- namespace", strings.TrimSpace(part))
			}
		}
	}
}
