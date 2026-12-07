package views

import (
	"strings"
	"testing"
	"time"

	"github.com/dustin/go-humanize"
)

// TestCRMContextStripRendersNothingWithoutContext is the degradation
// contract: absence means NO markup at all, never an empty shell. A bordered
// band with no facts would be worse than no band.
func TestCRMContextStripRendersNothingWithoutContext(t *testing.T) {
	t.Parallel()

	if got := renderComponent(t, crmContextStrip(nil, LangEN)); got != "" {
		t.Fatalf("nil context must render nothing, got %q", got)
	}
}

// TestCRMContextStripRendersThePhonesSecondFactClass: the strip is the whole
// reason the train exists, so every fact it can carry is pinned here.
func TestCRMContextStripRendersThePhonesSecondFactClass(t *testing.T) {
	t.Parallel()

	ctx := &CRMContext{
		Company: "Analytical Engines Ltd",
		Deals: []CRMDeal{
			{Title: "Retainer 2027", Stage: "proposal", ValueCents: 1200000, Currency: "EUR"},
		},
		MoreDeals:    3,
		OpenTasks:    2,
		NextTask:     "Send the revised offer",
		NextTaskDue:  time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC),
		LastActivity: time.Now().Add(-5 * time.Minute),
	}

	page := renderComponent(t, crmContextStrip(ctx, LangEN))
	for _, want := range []string{
		`id="wp-crm-context"`,
		`aria-label="CRM context"`,
		"Analytical Engines Ltd",
		"Retainer 2027",
		"proposal",
		"EUR 12,000",
		"+3",
		"Send the revised offer",
		"due 2 Nov",
		"5m",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("strip missing %q; got:\n%s", want, page)
		}
	}

	if strings.Contains(page, "overdue") {
		t.Errorf("a future task must not read overdue:\n%s", page)
	}
}

// TestCRMContextStripMarksOverdueTasks: the CRM computes the verdict against
// its own clock; the strip only renders it. Rendering "due 2 Nov" for a task
// that is already late would be the exact silence the honesty contract bans.
func TestCRMContextStripMarksOverdueTasks(t *testing.T) {
	t.Parallel()

	ctx := &CRMContext{
		OpenTasks:   1,
		NextTask:    "Send the revised offer",
		NextTaskDue: time.Date(2020, 1, 2, 9, 0, 0, 0, time.UTC),
		Overdue:     true,
	}

	page := renderComponent(t, crmContextStrip(ctx, LangEN))
	if !strings.Contains(page, "overdue") {
		t.Fatalf("overdue task not marked: %s", page)
	}
	if strings.Contains(page, "due 2 Jan") {
		t.Fatalf("an overdue task must not claim a plain due date: %s", page)
	}
}

// TestCRMContextStripEscapesOperatorData: CRM text is operator data and must
// never become markup (the CSP forbids inline handlers, but escaping is the
// real boundary).
func TestCRMContextStripEscapesOperatorData(t *testing.T) {
	t.Parallel()

	ctx := &CRMContext{Company: `Acme <script>alert(1)</script>`}
	page := renderComponent(t, crmContextStrip(ctx, LangEN))

	if strings.Contains(page, "<script>") {
		t.Fatalf("CRM text reached the markup unescaped: %s", page)
	}
	if !strings.Contains(page, "&lt;script&gt;") {
		t.Fatalf("escaped company text lost: %s", page)
	}
}

func TestFormatThousands(t *testing.T) {
	t.Parallel()
	cases := map[int64]string{
		0:          "0",
		7:          "7",
		999:        "999",
		1000:       "1,000",
		12000:      "12,000",
		1234567:    "1,234,567",
		-12000:     "-12,000",
		-999:       "-999",
		1000000000: "1,000,000,000",
	}

	for in, want := range cases {
		if got := humanize.Comma(in); got != want {
			t.Errorf("humanize.Comma(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestDealValue(t *testing.T) {
	t.Parallel()

	cases := []struct {
		deal CRMDeal
		want string
	}{
		{CRMDeal{ValueCents: 1200000, Currency: "EUR"}, "EUR 12,000"},
		{CRMDeal{ValueCents: 1200050, Currency: "EUR"}, "EUR 12,000.50"},
		{CRMDeal{ValueCents: 99}, "EUR 0.99"}, // empty currency falls back
		{CRMDeal{ValueCents: 0, Currency: "GBP"}, "GBP 0"},
		{CRMDeal{ValueCents: 123456789, Currency: "USD"}, "USD 1,234,567.89"},
	}

	for _, tc := range cases {
		if got := dealValue(tc.deal); got != tc.want {
			t.Errorf("dealValue(%+v) = %q, want %q", tc.deal, got, tc.want)
		}
	}
}

func TestCRMTaskDue(t *testing.T) {
	t.Parallel()

	none := CRMContext{}
	if got := crmTaskDue(none, LangEN); got != "" {
		t.Errorf("no task must render no due phrase, got %q", got)
	}

	overdue := CRMContext{NextTask: "x", Overdue: true}
	if got := crmTaskDue(overdue, LangEN); got != "overdue" {
		t.Errorf("overdue phrase = %q", got)
	}
	if got := crmTaskDue(overdue, LangDE); got != "überfällig" {
		t.Errorf("German overdue phrase = %q", got)
	}

	dated := CRMContext{NextTask: "x", NextTaskDue: time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)}
	if got := crmTaskDue(dated, LangEN); got != "due 2 Nov" {
		t.Errorf("due phrase = %q", got)
	}

	undated := CRMContext{NextTask: "x"}
	if got := crmTaskDue(undated, LangEN); got != "" {
		t.Errorf("an undated task must render no due phrase, got %q", got)
	}
}

// TestCrmDueLabelLocalizesTheMonth pins the DE-locale fix: the due
// phrase names the month in the PANEL language ("2 Jan" spells the
// English month in Go regardless of the desk).
func TestCrmDueLabelLocalizesTheMonth(t *testing.T) {
	due := CRMContext{NextTask: "Follow up", NextTaskDue: time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)}
	if got := crmTaskDue(due, LangDE); got != "fällig 4. Nov" {
		t.Fatalf("DE due = %q, want %q", got, "fällig 4. Nov")
	}
	if got := crmTaskDue(due, LangEN); got != "due 4 Nov" {
		t.Fatalf("EN due = %q, want %q", got, "due 4 Nov")
	}
}

// TestCRMContextStripNamesCachedFreshness pins the served-from marker
// (T11.4, the contacts mesh review): a TTL-cache answer renders the
// muted freshness chip, a live answer renders none — freshness needs
// naming only when it is bounded.
func TestCRMContextStripNamesCachedFreshness(t *testing.T) {
	t.Parallel()

	cached := &CRMContext{Company: "Analytical Engines Ltd", ServedFromCache: true}
	page := renderComponent(t, crmContextStrip(cached, LangEN))
	if !strings.Contains(page, "cached") {
		t.Errorf("cache-served strip must name its freshness; got:\n%s", page)
	}

	live := &CRMContext{Company: "Analytical Engines Ltd"}
	page = renderComponent(t, crmContextStrip(live, LangEN))
	if strings.Contains(page, ">cached<") {
		t.Errorf("live strip must not carry the freshness chip; got:\n%s", page)
	}

	de := renderComponent(t, crmContextStrip(cached, LangDE))
	if !strings.Contains(de, "aus dem Cache") {
		t.Errorf("german freshness wording missing; got:\n%s", de)
	}
}

// TestCRMContextStripRendersWonDealsAfterTheOpenOnes pins the won half of
// the strip: won deals render after the open deals under their own label,
// the overflow reads "+N won" (never confusable with the open "+N" tail),
// and the value line is the same dealValue shape the open deals use.
func TestCRMContextStripRendersWonDealsAfterTheOpenOnes(t *testing.T) {
	t.Parallel()

	ctx := &CRMContext{
		Deals:        []CRMDeal{{Title: "Retainer 2027", Stage: "proposal", ValueCents: 1200000, Currency: "EUR"}},
		MoreDeals:    2,
		WonDeals:     []CRMDeal{{Title: "Migration 2026", Stage: "won", ValueCents: 4500000, Currency: "EUR"}},
		MoreWonDeals: 1,
	}

	page := renderComponent(t, crmContextStrip(ctx, LangEN))
	for _, want := range []string{
		`id="wp-crm-context"`,
		"Won deal",
		"Migration 2026",
		"EUR 45,000",
		"+2", // the open overflow keeps its bare "+N" shape
		"+1 won",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("strip missing %q; got:\n%s", want, page)
		}
	}

	if open, won := strings.Index(page, "Retainer 2027"), strings.Index(page, "Migration 2026"); open < 0 || won < open {
		t.Errorf("won deals must render after the open ones; got:\n%s", page)
	}
}

// TestCRMContextStripRendersAWonOnlyContext: a contact whose only CRM fact
// is a won deal must still get a strip (the server's nothing-to-say gate
// counts the won side), never an empty shell or a vanished band.
func TestCRMContextStripRendersAWonOnlyContext(t *testing.T) {
	t.Parallel()

	ctx := &CRMContext{
		WonDeals: []CRMDeal{{Title: "Migration 2026", Stage: "won", ValueCents: 4500000, Currency: "EUR"}},
	}

	page := renderComponent(t, crmContextStrip(ctx, LangEN))
	if !strings.Contains(page, `id="wp-crm-context"`) {
		t.Fatalf("a won-only context must render a strip; got:\n%s", page)
	}
	if !strings.Contains(page, "Won deal") || !strings.Contains(page, "Migration 2026") {
		t.Fatalf("the won deal chip is missing; got:\n%s", page)
	}
}
