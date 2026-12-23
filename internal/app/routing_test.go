package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/routing"
)

// TestNewRoutingPage pins the failure posture: no page without
// routing.page_dir, and an unreadable directory is no failed boot — the
// tab simply stays off.
func TestNewRoutingPage(t *testing.T) {
	t.Parallel()

	if page := newRoutingPage(config.Config{}); page != nil {
		t.Fatal("an unset routing.page_dir mounted a page")
	}

	missing := filepath.Join(t.TempDir(), "missing")
	if page := newRoutingPage(config.Config{Routing: config.Routing{PageDir: missing}}); page != nil {
		t.Fatal("an unreadable routing.page_dir mounted a page instead of failing open")
	}

	dir := t.TempDir()

	for name, body := range map[string]string{
		routing.FragmentName:   `<div class="wp-routing"></div>`,
		routing.StylesheetName: ".wp-routing{}",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	page := newRoutingPage(config.Config{Routing: config.Routing{PageDir: dir}})
	if page == nil || len(page.Fragment()) == 0 || len(page.Stylesheet()) == 0 {
		t.Fatal("a readable routing.page_dir mounted no page")
	}
}
