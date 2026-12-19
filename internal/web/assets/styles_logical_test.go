package assets

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var (
	commentRe  = regexp.MustCompile(`(?s)/\*.*?\*/`)
	selectorRe = regexp.MustCompile(`([^{};]+)\{`)
)

// TestAppStylesUseLogicalProperties keeps the one owned stylesheet
// RTL-ready (M24.5, idea L4): reading-flow spacing, borders and
// alignment use LOGICAL properties (margin-inline-*, padding-inline-*,
// border-inline-*, text-align: start) so a future RTL locale mirrors
// correctly. Position offsets for fixed chrome (left:/right: anchors)
// are exempt — they are deliberately physical placements, and the two
// snippet/lightbox offsets already use inset-inline-*.
func TestAppStylesUseLogicalProperties(t *testing.T) {
	banned := []string{
		"margin-left", "margin-right",
		"padding-left", "padding-right",
		"border-left", "border-right",
		"text-align: left", "text-align: right",
	}
	for _, name := range []string{"app.css"} {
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

// islandSectionMarker opens the PHONE ISLAND section of app.css (the
// rules that moved in from the island's own stylesheet).
const islandSectionMarker = " * PHONE ISLAND ("

// TestIslandGenericSelectorsAreScoped pins the PHONE ISLAND section's
// contract (app.css): every class-bearing selector in that section sits
// under .island. An unscoped class (.card, .badge, .hint, .status, and
// the wp- namespaced island classes alike) leaks into the tab region,
// where unlayered rules beat every layered Tailwind utility and a
// library component shipping the same class name would silently
// inherit the island's look. Only id-keyed selectors are exempt.
//
// The section physically ends at @layer components' closing brace: the
// island rules live inside that layer. What follows is the file's
// post-layer tail — the unlayered rules that must beat the utilities a
// JS-created slot copies, and the component overrides block (an
// `@layer utilities` block holding the restyles of adopted
// templ-components, which a components-layer rule can no longer win) —
// and it carries its own, weaker guard: wp-namespaced classes only, so
// a generic name can never leak out of or into the island's vocabulary.
func TestIslandGenericSelectorsAreScoped(t *testing.T) {
	raw, err := os.ReadFile("app.css")
	if err != nil {
		t.Fatalf("read app.css: %v", err)
	}
	lines := strings.Split(string(raw), "\n")
	marker := -1
	for idx, line := range lines {
		if strings.Contains(line, islandSectionMarker) {
			marker = idx
			break
		}
	}
	if marker < 0 {
		t.Fatal("app.css lost its PHONE ISLAND section marker")
	}
	layerClose := -1
	for idx := marker + 1; idx < len(lines); idx++ {
		if lines[idx] == "}" {
			layerClose = idx
			break
		}
	}
	if layerClose < 0 {
		t.Fatal("app.css lost the @layer components closing brace")
	}
	classRe := regexp.MustCompile(`\.([a-zA-Z_][\w-]*)`)
	section := commentRe.ReplaceAllString(strings.Join(lines[marker:layerClose], "\n"), "")
	for _, m := range selectorRe.FindAllStringSubmatch(section, -1) {
		prelude := strings.TrimSpace(m[1])
		if strings.HasPrefix(prelude, "@") || strings.HasPrefix(prelude, ":root") {
			continue
		}
		for part := range strings.SplitSeq(prelude, ",") {
			part = strings.TrimSpace(part)
			if len(classRe.FindAllString(part, -1)) == 0 || strings.Contains(part, ".island") {
				continue
			}
			t.Errorf("PHONE ISLAND selector %q carries a class outside .island — every class-bearing island rule sits under .island", part)
		}
	}
	tail := commentRe.ReplaceAllString(strings.Join(lines[layerClose:], "\n"), "")
	for _, m := range selectorRe.FindAllStringSubmatch(tail, -1) {
		prelude := strings.TrimSpace(m[1])
		if strings.HasPrefix(prelude, "@") || strings.HasPrefix(prelude, ":root") {
			continue
		}
		for part := range strings.SplitSeq(prelude, ",") {
			part = strings.TrimSpace(part)
			classes := classRe.FindAllString(part, -1)
			if len(classes) == 0 || strings.Contains(part, ".island") {
				continue
			}
			namespaced := true
			for _, cls := range classes {
				if !strings.HasPrefix(cls, ".wp-") {
					namespaced = false
				}
			}
			if !namespaced {
				t.Errorf("unlayered tail selector %q carries a non-wp class — post-layer rules are shell surface and may only name wp- classes (a generic name would collide with the island's)", part)
			}
		}
	}
}

// TestCallIconSheetCoversEveryRequestedIcon pins the one icon source of
// the call surface: callui.js clones glyphs out of the served
// #wp-call-icons sheet (phone.templ) and renders a BLANK span for a
// name the sheet lacks, so an icon requested in JS without its sheet
// span is a silently faceless key.
func TestCallIconSheetCoversEveryRequestedIcon(t *testing.T) {
	templ, err := os.ReadFile("../views/phone.templ")
	if err != nil {
		t.Fatalf("read phone.templ: %v", err)
	}
	sheet := map[string]bool{}
	// The sheet is two templ loops over Go slices (phone.templ): the
	// library icons and the hand-drawn ones.
	sheetRe := regexp.MustCompile(`\{"([a-z-]+)", (?:icons\.|")`)
	for _, m := range sheetRe.FindAllStringSubmatch(string(templ), -1) {
		sheet[m[1]] = true
	}
	if len(sheet) < 2 {
		t.Fatalf("the #wp-call-icons slice scan found %d names — it rotted", len(sheet))
	}
	files, err := filepath.Glob("island/app/*.js")
	if err != nil {
		t.Fatalf("glob island modules: %v", err)
	}
	requested := map[string]bool{}
	request := regexp.MustCompile(`(?:icon: |callIcon\()"([a-z-]+)"`)
	ternary := regexp.MustCompile(`"([a-z-]+)" : "([a-z-]+)"`)
	for _, file := range files {
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		for line := range strings.SplitSeq(string(body), "\n") {
			if !strings.Contains(line, "callIcon(") && !strings.Contains(line, "icon: ") && !strings.Contains(line, `? "play" : "pause"`) && !strings.Contains(line, `? "pause" : "play"`) {
				continue
			}
			names := request.FindAllStringSubmatch(line, -1)
			for _, m := range ternary.FindAllStringSubmatch(line, -1) {
				names = append(names, []string{m[1]}, []string{m[2]})
			}
			for _, m := range names {
				requested[m[len(m)-1]] = true
			}
		}
	}
	names := make([]string, 0, len(requested))
	for name := range requested {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if !sheet[name] {
			t.Errorf("the island requests icon %q that the #wp-call-icons sheet does not carry", name)
		}
	}
	if len(requested) == 0 {
		t.Fatal("no icon requests found — the scan rotted")
	}
}
