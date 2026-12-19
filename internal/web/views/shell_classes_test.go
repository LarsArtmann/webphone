package views

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/web/assets"
)

// tailwindEscape renders a class name the way Tailwind writes its selector
// (every CSS-special character gets a backslash).
func tailwindEscape(class string) string {
	return regexp.MustCompile(`[!"#$%&'()*+,./:;<=>?@\[\\\]^` + "`" + `{|}~]`).ReplaceAllStringFunc(class, func(c string) string {
		return `\` + c
	})
}

// TestShellClassConstantsCompile pins the silent-failure class of the
// utility-first shell: Tailwind finds classes by reading sources as plain
// text, so a utility that does not exist (a renamed utility, a misspelled
// variant) renders NOTHING — no error, no gate, an unstyled surface found
// only by an eye. (2026-12-19: `inset-inline-0` was such a token — the
// phone-width bottom bar lost both of its insets and ran off the screen.)
// Every non-hook token the shell writes must therefore appear as a selector
// in the committed artifact.
func TestShellClassConstantsCompile(t *testing.T) {
	tw, err := fs.ReadFile(assets.FS(), "tw.css")
	if err != nil {
		t.Fatalf("read tw.css: %v", err)
	}
	artifact := string(tw)

	sources := map[string]string{"shell_classes.go": "shell_classes.go", "layout.templ": "layout.templ"}
	constLine := regexp.MustCompile(`^\s*[A-Za-z]+\s*=\s*"([^"]*)"`)
	iconClass := regexp.MustCompile(`"(wp-icon[^"]*)"`)
	for name, path := range sources {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		var classLists []string
		for _, line := range strings.Split(string(raw), "\n") {
			if m := constLine.FindStringSubmatch(line); m != nil && name == "shell_classes.go" {
				classLists = append(classLists, m[1])
			}
			for _, m := range iconClass.FindAllStringSubmatch(line, -1) {
				classLists = append(classLists, m[1])
			}
		}
		for _, list := range classLists {
			for _, token := range strings.Fields(list) {
				// The hook names (wp-*) carry no style: they are the JS and
				// test contract, not utilities.
				if strings.HasPrefix(token, "wp-") {
					continue
				}
				if !strings.Contains(artifact, "."+tailwindEscape(token)) {
					t.Errorf("%s writes %q, which the committed tw.css does not contain — a utility that never compiled styles nothing (rebuild: scripts/build-tw-css.sh)", name, token)
				}
			}
		}
	}
}
