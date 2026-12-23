package routing

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Parallel()

	if page, err := Load(""); page != nil || err != nil {
		t.Fatalf("Load(\"\") = %v, %v; want no page and no error", page, err)
	}

	dir := t.TempDir()
	if _, err := Load(dir); err == nil {
		t.Fatal("Load on a directory without the files returned no error")
	}

	fragment, stylesheet := []byte(`<div class="wp-routing">calls</div>`), []byte(".wp-routing{}")

	for name, body := range map[string][]byte{FragmentName: fragment, StylesheetName: stylesheet} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	page, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if string(page.Fragment()) != string(fragment) || string(page.Stylesheet()) != string(stylesheet) {
		t.Fatalf("Load read %q and %q", page.Fragment(), page.Stylesheet())
	}
}
