// seam_toggles_test.go inventories every seam toggle the config surface
// exposes: reflection over the TYPE config.Config collects each exported
// bool / *bool field (dotted field path from the root) and each exported
// zero-argument bool-returning method on config.Config and on every
// struct type the field walk reaches, value and pointer receivers alike.
// Slices, arrays, maps, interfaces, funcs and unexported fields are not
// walked, so the output depends only on the type shape and is
// deterministic.
//
// The golden file testdata/seam_toggles.golden pins that inventory so a
// new toggle cannot ship configured-but-never-started (the failure that
// motivated the inventory): adding one changes the type shape, the
// golden drifts, and this test names the line. Regenerate after a
// deliberate config change:
//
//	go test ./internal/app -run TestConfigToggleGolden -update
//
// Every golden line must also have a row in the seam matrix
// (seam_matrix_test.go, to be written next): this file proves a toggle
// EXISTS in config, the matrix proves it STARTS something.
package app

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/config"
)

var updateSeamToggles = flag.Bool("update", false, "rewrite testdata/seam_toggles.golden with the current config toggle inventory")

const seamTogglesGoldenPath = "testdata/seam_toggles.golden"

// configTogglePaths returns the sorted, de-duplicated inventory lines:
// one "field <path> <type>" line per exported bool or *bool field, one
// "method <pkg>.<Type>.<Name>()" line per exported zero-argument
// bool-returning method.
func configTogglePaths() []string {
	lines := map[string]bool{}
	collectStructToggles(reflect.TypeOf(config.Config{}), "", map[reflect.Type]bool{}, lines)
	inventory := make([]string, 0, len(lines))
	for line := range lines {
		inventory = append(inventory, line)
	}
	sort.Strings(inventory)
	return inventory
}

// collectStructToggles records the toggles of one reached struct type and
// recurses into exported struct / pointer-to-struct fields. Every other
// kind stays unwalked (see the file comment for why), and the stack
// guards the recursion against self-referential types.
func collectStructToggles(t reflect.Type, prefix string, stack map[reflect.Type]bool, lines map[string]bool) {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || stack[t] {
		return
	}
	stack[t] = true
	defer delete(stack, t)
	collectMethodToggles(t, lines)
	for i := range t.NumField() {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		path := field.Name
		if prefix != "" {
			path = prefix + "." + field.Name
		}
		recordFieldToggle(field.Type, path, lines)
		collectStructToggles(field.Type, path, stack, lines)
	}
}

// recordFieldToggle logs exactly the field shapes the inventory speaks
// (bool, *bool); every other shape is silently not a toggle line.
func recordFieldToggle(t reflect.Type, path string, lines map[string]bool) {
	switch {
	case t.Kind() == reflect.Bool:
		lines["field "+path+" bool"] = true
	case t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Bool:
		lines["field "+path+" *bool"] = true
	}
}

// collectMethodToggles checks both the value and the pointer method set,
// because a value-receiver method lives in both; the map de-duplicates.
func collectMethodToggles(t reflect.Type, lines map[string]bool) {
	for _, receiver := range []reflect.Type{t, reflect.PointerTo(t)} {
		for i := range receiver.NumMethod() {
			method := receiver.Method(i)
			if method.PkgPath != "" || !isToggleSignature(method.Type) {
				continue
			}
			lines["method "+typeName(t)+"."+method.Name+"()"] = true
		}
	}
}

// isToggleSignature reports the toggle shape: zero parameters and exactly
// one bool result. Method.Type carries the receiver as In(0), so zero
// parameters means NumIn() == 1.
func isToggleSignature(sig reflect.Type) bool {
	return sig.NumIn() == 1 && sig.NumOut() == 1 && sig.Out(0) == reflect.TypeFor[bool]()
}

// typeName renders the package-qualified Go type name the golden and the
// seam matrix refer to (config.ASR, domain.Extension).
func typeName(t reflect.Type) string {
	pkgPath := t.PkgPath()
	if pkgPath == "" {
		return t.Name()
	}
	return pkgPath[strings.LastIndex(pkgPath, "/")+1:] + "." + t.Name()
}

// TestConfigToggleGolden compares the live inventory with the golden. A
// mismatch names every missing and every extra line; the fix is always
// regeneration, never a hand edit of the golden.
func TestConfigToggleGolden(t *testing.T) {
	inventory := configTogglePaths()
	if *updateSeamToggles {
		// os.WriteFile does not create parents: a fresh checkout has no
		// testdata dir yet, and -update must work from exactly that state.
		if err := os.MkdirAll(filepath.Dir(seamTogglesGoldenPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(seamTogglesGoldenPath, []byte(strings.Join(inventory, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s (%d lines)", seamTogglesGoldenPath, len(inventory))
		return
	}
	raw, err := os.ReadFile(seamTogglesGoldenPath)
	if err != nil {
		t.Fatal(err)
	}
	missing, extra := diffToggleLines(inventory, goldenLines(string(raw)))
	if len(missing) > 0 || len(extra) > 0 {
		t.Fatalf("golden out of date; regenerate with: go test ./internal/app -run TestConfigToggleGolden -update\nmissing:\n  %s\nextra:\n  %s",
			strings.Join(missing, "\n  "), strings.Join(extra, "\n  "))
	}
}

// goldenLines reads the golden back: one inventory line per non-empty
// line, verbatim (the trailing newline splits into one empty tail).
func goldenLines(content string) []string {
	var lines []string
	for line := range strings.SplitSeq(content, "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// diffToggleLines splits a mismatch into the two failure directions:
// inventory lines the golden lacks, and golden lines the config surface
// no longer has.
func diffToggleLines(inventory, golden []string) (missing, extra []string) {
	inventorySet := make(map[string]bool, len(inventory))
	for _, line := range inventory {
		inventorySet[line] = true
	}
	goldenSet := make(map[string]bool, len(golden))
	for _, line := range golden {
		goldenSet[line] = true
	}
	for _, line := range inventory {
		if !goldenSet[line] {
			missing = append(missing, line)
		}
	}
	for _, line := range golden {
		if !inventorySet[line] {
			extra = append(extra, line)
		}
	}
	return missing, extra
}
