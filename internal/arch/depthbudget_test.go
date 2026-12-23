package arch

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The depth budget (SUPERB deepening plan T07): package size is a
// NUMBER, not a narrative. Every internal/ package must fit the default
// ceilings — hand-written non-test LOC and top-level exported
// declarations — or appear in the exemption table below with its
// measured pin and a one-line reason. The table is a ratchet: raising a
// pinned ceiling is a deliberate registry-protocol act (edit the number
// AND the reason in the same commit), never a green-buying move; the
// direction of travel is DOWN (the 2026-11-12 carve train split server
// into auth/platform and the html residual is the named next carve).
//
// Generated code is out of scope by construction: *_templ.go is the
// compiler's output (the formatter excludes it the same way), and
// _test.go files are their packages' own safety nets, not depth.

// depthBudgetNames are the measured exemptions. `loc` and `exports` are
// CEILINGS pinned at (or just above) the 2026-11-12 measurements — a
// package that grows past its pin breaks this test, and the fix is a
// split (the carve precedent), not a bigger number.
var depthBudgetNames = map[string]depthCeiling{
	// The journal world: deciders + projections + machine tables. ONE
	// home by ratified ruling (the single go.mod + ONE journal world);
	// its size is the product of that ruling, not neglect. 6000 -> 6010
	// on 2026-12-02: the journal event schema declarations (30 event
	// types across 11 aggregates, the leverage train's T02+T03) are
	// composition-owned metadata and ride with their aggregates.
	// 6010 -> 6032 on 2026-12-21: the dedup sweep added the two shared
	// bodies decodeThreadFact (the five applyThreadState decode+wraps)
	// and listByArchived (the ListThreads/ListArchivedThreads scan);
	// the helper comments bring the package to 6022, pinned +10.
	"cqrs": {loc: 6032, exports: 100},
	// The domain vocabulary: exported types ARE the product here (every
	// branded id, event and machine table lives in this package).
	"domain": {loc: 2500, exports: 180},
	// The html residual (the hub pages.go/panels.go/actions.go + the
	// non-carved surfaces). The 2026-11-12 carve train already split
	// auth+platform out; the TODO_LIST carve row owns the html question
	// (ruled: only a real architecture change reopens it, never a
	// mechanical move). 5200 -> 5250 on 2026-11-18: the line-ownership
	// unit (Display-rule consumption, active-first ordering, admin
	// chips) grew the identity renderers; 5250 -> 5300 on 2026-11-21:
	// the note-only query join (NotesGate.SearchBodies merge + the
	// shared transcriptReviewFields helper) rides in panels.go with its
	// feature; the number rides WITH the feature, not as silent drift —
	// direction stays DOWN (the T06 runway note owns the next split).
	// 5300 -> 5330 on 2026-12-02: the CQRSMetrics Deps field (the
	// observability seam's exposition door) rides with its feature.
	// 5330 -> 5380 on 2026-12-02: routetable.go (the endpoints Registry
	// wrapper that mounts AND lists every route) rides with its feature.
	// 5380 -> 5390 on 2026-12-04: the ChatLoopsHealth Deps field + the
	// named /healthz check ride with R6 (a dead chat receiver lane pages
	// the stack's health timer). Measured 5389.
	// 5390 -> 5500 on 2026-12-07: the voicemail read-state lanes
	// (the requireVoicemailMessage door, setVoicemailRead,
	// markAllVoicemailRead, mailboxWritten + ackVoicemailWrite) ride with
	// their feature — they are methods on `handlers` by architecture (the
	// session gate and the render seam live only here). Measured 5487.
	// 5500 -> 5530 on 2026-12-17: the routing tab (the Deps.Routing
	// field, three routes and the tab switch arms) rides with its
	// feature — the handlers are methods on `handlers` by architecture
	// (the session gate and the render seam live only here); the page's
	// own bytes and handlers live in internal/routing. Measured 5527.
	// 5530 -> 5553 on 2026-12-17: the dedup-extraction train's three
	// server-package helpers (faxIDScope, requireAdminThread,
	// toastPartial) ride with their feature — every call site shrank but
	// the helpers are methods on `handlers` by architecture (the session
	// gate, the 404 seam and the toast contract live only here), so the
	// directory grew +16 net while the package got leaner per site.
	// Measured 5543.
	// 5553 -> 5575 on 2026-12-18: the call-log ingest hook's Deps field
	// and route mount (the hook itself lives in internal/server/hooks)
	// ride with its feature. Measured 5564.
	"server": {loc: 5575, exports: 60},
	// The carved island JSON surface: fixture-heavy (wire DTOs + fuzz
	// corpora) but the ceiling still pins today's shape.
	"server/api": {loc: 1900, exports: 60},
	// The SQL ladder is FROZEN (store/db.go header): sessions stay SQL,
	// everything else is import-only history the retention sweep
	// empties — the package only shrinks from here.
	"store": {loc: 1900, exports: 60},
	// The composition root: one field per optional seam (the DI
	// surface's documented shape) plus the adapters. Raised 1650 → 1700
	// 2026-11-20 with the projection-DLQ observability decorator
	// (dlq.go, TC): the dead-letter seam is composition-root-owned by
	// doctrine; the store package's messages.go deletion the same day
	// did NOT credit app. 1700 -> 1960 on 2026-12-02 with the library
	// leverage train's composition-root-owned seams (dispatchresilience.go
	// + observability.go, T05-T10): both are adapters over
	// system.UseCommandMiddleware / Bus.Use, which is composition-root
	// doctrine (the same reason dlq.go lives here); the next downward
	// step is folding the one-shot adapters behind a single
	// cqrs-composition file, not a package split. 1960 -> 2010 on
	// 2026-12-02: auditlog.go (the DI audit plugin's injector
	// constructor; the injector lives ONLY here, so the hook cannot
	// live anywhere else) rides with its feature. 2010 -> 1920 on
	// 2026-12-03: the identity config→runtime adapters (passkey, SSO,
	// admin; the ONE auth.users join) moved OUT to the leaf package
	// authwiring — they are pure config translation, need no injector,
	// and cmd/webphone calls them too. Measured 1911. 1920 -> 1945 the
	// same day with R6 (the chat-loops supervisor's composition: its
	// named provider, the eager invoke, Start's resolve+Arm, and the
	// failed-build defer releasing a built flight recorder); the
	// supervisor itself lives in internal/chatloop. Measured 1938.
	// 1945 -> 1925 on 2026-12-04: the push-device registry adapter
	// (journal rows -> the fan-out's prune seam) moved home to
	// readmodels, which already owns the gate, the view AND the push
	// import — a pure translation that never needed the injector.
	// Measured 1915.
	// 1925 -> 1960 on 2026-12-17: the routing page's adapter (the
	// config-gated loader behind Deps.Routing) rides with its feature.
	// Measured 1953.
	// 1960 -> 1980 on 2026-12-18: the call-log ingest adapter (calllog.go:
	// the config-gated claims store + ingest service behind Deps) rides
	// with its feature. Measured 1967.
	"app": {loc: 1980, exports: 40},
	// One struct, one loader, per-section validation: every optional
	// seam adds its section + its validator (asr, push, chat, dial,
	// lens…). Named pin 2026-11-21 at the lens seam (1532 measured),
	// per the depth-pin runway note's ruling: the split candidate is
	// section-seams into internal/config/validate when the pin bites
	// again — NOT a package split (the one-struct loader is the point).
	// 1600 -> 1700 on 2026-12-03: the number-first lines train
	// (numbers.go, the `numbers` ownership shape) was the straw at
	// 1664; the validators now live in validate.go as the table's own
	// seam (the budget counts the DIRECTORY, so a file seam cannot
	// lower it — the next downward step is a types subpackage).
	// 1700 -> 1730 on 2026-12-17: the routing section (the call-routing
	// page's page_dir: one struct and Enabled) rides with its feature.
	// 1730 -> 1800 on 2026-12-18: the calllog section (the device name, the
	// token-or-file rule and the all-or-nothing validator) rides with its
	// feature. Measured 1785.
	// The native phone API block (2026-12-19) took the step: its type
	// and validator live in the types subpackage
	// internal/config/phoneapi (inline it would have measured 1832).
	// 1800 -> 1850 on 2026-12-23 (the merge with main): the block's
	// wiring stayed in config — the retired phone_api_url verdict, the
	// defaults and the validator call. Measured 1805.
	"config": {loc: 1850, exports: 60},
}

const (
	defaultMaxLOC     = 1500
	defaultMaxExports = 60
)

type depthCeiling struct {
	loc     int
	exports int
}

// TestPackageDepthBudget walks every internal/ package and asserts the
// ceilings. Generated and test files are excluded; testdata is not a
// package.
func TestPackageDepthBudget(t *testing.T) {
	roots, err := os.ReadDir("..")
	if err != nil {
		t.Fatalf("read internal/: %v", err)
	}
	for _, root := range roots {
		if !root.IsDir() || root.Name() == "arch" || root.Name() == "testdata" {
			continue
		}
		base := filepath.Join("..", root.Name())
		pkgs, err := os.ReadDir(base)
		if err != nil {
			t.Fatalf("read %s: %v", base, err)
		}
		for _, pkg := range pkgs {
			if !pkg.IsDir() || pkg.Name() == "testdata" {
				continue
			}
			// Nested packages (internal/server/{api,auth,platform,...})
			// are measured at their own depth.
			dir := filepath.Join(base, pkg.Name())
			measureDepth(t, dir)
		}
		measureDepth(t, base)
	}
}

// measureDepth sums one directory's hand-written non-test sources and
// checks the applicable ceiling.
func measureDepth(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	var (
		loc     int
		exports int
		files   int
	)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") ||
			strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_templ.go") {
			continue
		}
		files++
		raw, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("open %s/%s: %v", dir, name, err)
		}
		scanner := bufio.NewScanner(raw)
		for scanner.Scan() {
			loc++
			line := strings.TrimSpace(scanner.Text())
			for _, kw := range []string{"func ", "type ", "var ", "const "} {
				if strings.HasPrefix(line, kw) && len(line) > len(kw) {
					if c := line[len(kw)]; c >= 'A' && c <= 'Z' {
						exports++
					}
					break
				}
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatalf("scan %s/%s: %v", dir, name, err)
		}
		_ = raw.Close()
	}
	if files == 0 {
		return // a grouping directory (internal/ itself), not a package
	}

	key := strings.TrimPrefix(dir, "../")
	ceiling, exempt := depthBudgetNames[key]
	if !exempt {
		ceiling = depthCeiling{loc: defaultMaxLOC, exports: defaultMaxExports}
	}
	rel := key
	if loc > ceiling.loc {
		t.Errorf("%s: %d hand-written LOC exceeds the %d ceiling%s — split the package (the carve precedent: api/hooks/auth/platform) or lower its depth; raising the pin needs a reason in the exemption table's same commit",
			rel, loc, ceiling.loc, exemptionNote(exempt))
	}
	if exports > ceiling.exports {
		t.Errorf("%s: %d top-level exported declarations exceed the %d ceiling%s — the seam surface is growing; narrow it or pin a bigger budget with a reason",
			rel, exports, ceiling.exports, exemptionNote(exempt))
	}
}

func exemptionNote(exempt bool) string {
	if exempt {
		return " (a named exemption — the table comment owns its story)"
	}
	return ""
}

// templBudgetPins are the .templ-tree ceilings, in non-blank
// non-comment templ lines. The views tree is the repo's largest
// hand-written presentation artifact (3136 lines measured 2026-11-19,
// 3150 at the 2026-11-21 note-join train, 3303 at the 2026-12-09
// nav-label one-home + voicemail/sidebar panel growth) while its Go
// side measures ~1200 — the Go-only budget above saw none of it. One
// pin for the one tree; a second templ home (a new surface package)
// gets its own row with a reason. Ratchet rules identical to the
// package budget.
var templBudgetPins = map[string]int{
	// 3313 -> 3320 on 2026-12-17: routing.templ (the one panel that hosts
	// the deployment's call-routing fragment) rides with its feature.
	// 3320 -> 3335 on 2026-12-17: the shortcuts dl extraction moved the
	// 12 literal dt/dd rows (24 markup lines) into the data table that
	// renders them (6 loop lines + the table/builder) — the net +5 IS the
	// extraction: duplication moved from markup into data, which is the
	// point. Measured 3325.
	// 3335 -> 3350 on 2026-12-17: the rows-or-seam scaffold extraction —
	// the two sections' shared head/subtitle/seam became one SettingsSection
	// component with divergent body components (audit rows, credential rows
	// + revoke); the net +5 is the scaffold's own lines. Measured 3340.
	// 3350 -> 3375 on 2026-12-19: the rail train's layout growth (the new
	// popover, the icon-rail nav) landed at 3346, and its art-dupl clone
	// groups (the new-item buttons, the nav icon slot, the nav entry's
	// glyph + label) became a data-driven loop + navIconSpan +
	// navIconLabel; the net +17 IS the extraction. Measured 3363.
	// 3375 -> 3400 on 2026-12-20: the dedup sweep's one-homes —
	// keypadKeys (12 literal buttons → table + loop), sectionHead (+
	// adminSectionHead: the h3 wp-settings-head literal → one home for
	// Admin ×7, Settings ×3, SettingsSection and the three error-degradable
	// Admin inventories), tableHead + historyHeadCells/fsHeadCells (the two
	// tables' header rows → one component + data), composerFooter (the two
	// composers' segcount + AI-draft + submit tail → component) — the net
	// +23 IS the extraction: duplication moved from markup into data and
	// one helper. Measured 3386.
	"web/views": 3400,
}

// TestTemplDepthBudget walks every internal/ .templ tree and asserts
// its pinned ceiling — the depth ratchet's templ column (registry act
// 2026-11-21: the row asked for a column or a views-only pin; the pin
// is the honest shape, because .templ files have no package boundary
// to hang a per-package number on).
func TestTemplDepthBudget(t *testing.T) {
	counts := map[string]int{}
	err := filepath.WalkDir("..", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == "vendor" || name == "testdata" || name == "arch" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".templ") {
			return nil
		}
		rel, err := filepath.Rel("..", path)
		if err != nil {
			return err
		}
		// Group by the internal/<tree> root (views has no subpackages
		// today; a nested surface joins its tree's count).
		parts := strings.Split(rel, string(filepath.Separator))
		key := strings.Join(parts[:2], "/")
		raw, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = raw.Close() }()
		scanner := bufio.NewScanner(raw)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" && !strings.HasPrefix(line, "//") {
				counts[key]++
			}
		}
		return scanner.Err()
	})
	if err != nil {
		t.Fatalf("walk .templ trees: %v", err)
	}
	for key, n := range counts {
		ceiling, pinned := templBudgetPins[key]
		if !pinned {
			ceiling = 1000
		}
		if n > ceiling {
			t.Errorf("%s: %d templ lines exceed the %d ceiling%s — split the surface (a new views subpackage gets its own pin) or lower its depth; raising the pin needs a reason in this table's same commit",
				key, n, ceiling, exemptionNote(pinned))
		}
	}
}
