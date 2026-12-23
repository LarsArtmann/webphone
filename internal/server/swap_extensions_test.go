package server

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// TestEveryPrefixedSwapStyleHasItsExtensionEnabled pins the htmx rule
// that a prefixed swap style such as "morph:innerHTML" takes effect
// only when the extension named by the prefix is enabled via hx-ext on
// the element or an ancestor; htmx otherwise silently swaps plain
// innerHTML, which once stopped a voicemail from playing at its first
// re-render. The same silent fallback exists for a prefixed trigger such
// as "sse:voicemail": with the extension disabled it never fires. Every
// prefix must be named at both enable sites.
func TestEveryPrefixedSwapStyleHasItsExtensionEnabled(t *testing.T) {
	c := newClient(t)
	// The shell renders only for a session (anonymous / redirects to
	// the login page).
	c.login("1001", "pw")
	resp, body := c.do(http.MethodGet, "/", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("page status %d", resp.StatusCode)
	}
	page := string(body)

	var (
		pageSwapStyleRe  = regexp.MustCompile(`hx-swap=["']([A-Za-z]+):`)
		jsSwapStyleRe    = regexp.MustCompile(`swap:\s*["']([A-Za-z]+):`)
		wpRootElementRe  = regexp.MustCompile(`<([a-zA-Z][^>]*\bclass="[^"]*\bwp-root\b[^"]*")[^>]*>`)
		hxExtAttributeRe = regexp.MustCompile(`hx-ext=["']([^"']*)["']`)
		setHxExtRe       = regexp.MustCompile(`setAttribute\(\s*["']hx-ext["']\s*,\s*["']([^"']*)["']\s*\)`)
	)

	has := func(list []string, want string) bool {
		return slices.Contains(list, want)
	}
	splitExtList := func(list string) []string {
		var out []string
		for _, part := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
			if p := strings.TrimSpace(part); p != "" {
				out = append(out, p)
			}
		}
		return out
	}

	// uses maps each prefix to the sites that use it, so a failure can
	// name both the missing extension and where it is needed.
	uses := map[string][]string{}
	addUses := func(site string, matches [][]string) {
		for _, m := range matches {
			if !has(uses[m[1]], site) {
				uses[m[1]] = append(uses[m[1]], site)
			}
		}
	}
	prefixesInOrder := func() []string {
		var prefixes []string
		for prefix := range uses {
			prefixes = append(prefixes, prefix)
		}
		sort.Strings(prefixes)
		return prefixes
	}
	// consequence names what htmx does with a disabled prefix: a swap
	// falls back, a trigger never fires.
	consequence := func(prefix string) string {
		for _, site := range uses[prefix] {
			if !strings.HasSuffix(site, "hx-trigger") {
				return "fall back to a plain innerHTML swap"
			}
		}
		return "never fire that trigger"
	}

	addUses("page markup hx-swap", pageSwapStyleRe.FindAllStringSubmatch(page, -1))
	for _, script := range []string{"/assets/shell.js", "/assets/island/app/main.js"} {
		sresp, sbody := c.do(http.MethodGet, script, nil, "")
		if sresp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", script, sresp.StatusCode)
		}
		addUses(script, jsSwapStyleRe.FindAllStringSubmatch(string(sbody), -1))
	}

	// A prefixed trigger token is fired by the extension named by its
	// prefix, and htmx's own modifiers (delay, throttle, from, ...) are
	// not extensions. The view sources are the complete set: most panels
	// are partials the shell page never holds.
	triggerAttrRe := regexp.MustCompile(`hx-trigger="([^"]*)"`)
	triggerTokenRe := regexp.MustCompile(`(?:^|[\s,]+)([A-Za-z]+):`)
	htmxModifiers := map[string]bool{
		"delay": true, "throttle": true, "from": true,
		"target": true, "consume": true, "queue": true,
	}
	views, err := filepath.Glob(filepath.Join("..", "web", "views", "*.templ"))
	if err != nil || len(views) == 0 {
		t.Fatalf("view templates not found: %v", err)
	}
	for _, view := range views {
		src, err := os.ReadFile(view)
		if err != nil {
			t.Fatalf("%s: %v", view, err)
		}
		for _, attr := range triggerAttrRe.FindAllStringSubmatch(string(src), -1) {
			for _, token := range triggerTokenRe.FindAllStringSubmatch(attr[1], -1) {
				if !htmxModifiers[token[1]] {
					addUses(filepath.Base(view)+" hx-trigger", [][]string{token})
				}
			}
		}
	}
	if len(uses) == 0 {
		t.Fatal("no prefixed swap style or trigger found in the served page, its scripts or the views; the guard has nothing to check")
	}

	// Enable site 1: the served page's root element. htmx walks up from
	// the swapping element, so an hx-ext list here covers every swap.
	rootEl := wpRootElementRe.FindString(page)
	if rootEl == "" {
		t.Fatal(`served page has no element with class "wp-root"`)
	}
	rootMatch := hxExtAttributeRe.FindStringSubmatch(rootEl)
	if rootMatch == nil {
		t.Fatalf("wp-root element %s carries no hx-ext attribute; every prefixed swap style would fall back to a plain innerHTML swap", rootEl)
	}
	rootExts := splitExtList(rootMatch[1])
	for _, prefix := range prefixesInOrder() {
		if !has(rootExts, prefix) {
			t.Errorf("wp-root hx-ext=%q does not enable the %q extension needed by %s; htmx would silently %s",
				rootMatch[1], prefix, strings.Join(uses[prefix], ", "), consequence(prefix))
		}
	}

	// Enable site 2: the island replaces the whole hx-ext attribute at
	// runtime for client-side sessions, so a missing extension there
	// strips one the served page had enabled.
	iresp, ibody := c.do(http.MethodGet, "/assets/island/app/session.js", nil, "")
	if iresp.StatusCode != http.StatusOK {
		t.Fatalf("/assets/island/app/session.js: status %d", iresp.StatusCode)
	}
	setMatch := setHxExtRe.FindStringSubmatch(string(ibody))
	if setMatch == nil {
		t.Fatal(`/assets/island/app/session.js has no setAttribute("hx-ext", ...) call; client-side sessions would run without the enabled extensions`)
	}
	sessionExts := splitExtList(setMatch[1])
	for _, prefix := range prefixesInOrder() {
		if !has(sessionExts, prefix) {
			t.Errorf(`session.js setAttribute("hx-ext", %q) does not enable the %q extension needed by %s; the attribute is replaced wholesale, so client-side sessions would %s`,
				setMatch[1], prefix, strings.Join(uses[prefix], ", "), consequence(prefix))
		}
	}
}
