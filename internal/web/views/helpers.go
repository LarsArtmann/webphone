package views

import (
	"strconv"
	"strings"
	"time"

	"github.com/larsartmann/webphone/internal/domain"
)

// AccentColor is the brand GREEN's Go-side one source: the favicon
// brand-initial square (loginpage AccentColor) and the shell manifest's
// dark theme-color render this exact value. The CSS design home is the
// `--accent` token in app.css (one stylesheet since 2026-12-01);
// those bytes and this constant are kept in sync by hand — a comment
// beside each token names this constant. Owner ruling 2026-11-11: the
// app is green, never a default-SaaS indigo.
const AccentColor = "#17a467"

// fmtInt renders counts for templ (templ children cannot call strconv
// directly with a plain int conversion).
func fmtInt(n int) string { return strconv.Itoa(n) }

// vmDuration speaks the metadata line in the player's language: short messages stay "45s", minute-long ones read "1:35" via vmClock, whose negative clamp also gives "0:00" here.
func vmDuration(seconds int) string {
	if seconds >= 0 && seconds < 60 {
		return fmtInt(seconds) + "s"
	}
	return vmClock(seconds)
}

// dispositionFilterOptions builds the History verdict filter's rows: the
// empty "any" row plus the five verdicts an operator can confirm.
// DispositionUnknown is deliberately absent — it is a machine observation,
// not a verdict anyone confirms, so it never filters. Labels are resolved
// here so the option component stays free of i18n.
func dispositionFilterOptions(lang Lang, current string) []filterOption {
	options := make([]filterOption, 0, len(dispositionFilterLabels)+1)
	options = append(options, filterOption{Label: T(lang, "history.disposition.any")})
	for _, verdict := range dispositionFilterLabels {
		options = append(options, filterOption{
			Value:    string(verdict.value),
			Label:    T(lang, verdict.labelKey),
			Selected: current == string(verdict.value),
		})
	}
	return options
}

// dirFilterOptions builds the History direction filter's rows: the empty
// "any" row plus the two directions. "Any" stays explicitly selected when
// the current filter is empty so the rendered form keeps its byte shape.
func dirFilterOptions(lang Lang, current string) []filterOption {
	return []filterOption{
		{Label: T(lang, "history.dir.any"), Selected: current == ""},
		{Value: "in", Label: T(lang, "history.dir.in"), Selected: current == "in"},
		{Value: "out", Label: T(lang, "history.dir.out"), Selected: current == "out"},
	}
}

// outcomeFilterOptions builds the History outcome filter's rows.
func outcomeFilterOptions(lang Lang, current string) []filterOption {
	return []filterOption{
		{Label: T(lang, "history.outcome.any"), Selected: current == ""},
		{Value: "answered", Label: T(lang, "history.outcome.answered"), Selected: current == "answered"},
		{Value: "missed", Label: T(lang, "history.outcome.missed"), Selected: current == "missed"},
	}
}

// filterSelectSpec is one History filter select: the field name, the
// aria-label key and the already-built option rows.
type filterSelectSpec struct {
	name     string
	labelKey string
	options  []filterOption
}

// historyFilterSelects builds the History filter form's three selects
// in presentation order (direction, outcome, operator verdict).
func historyFilterSelects(props HistoryPanelProps) []filterSelectSpec {
	return []filterSelectSpec{
		{"dir", "history.dir.label", dirFilterOptions(props.Lang, props.Dir)},
		{"outcome", "history.outcome.label", outcomeFilterOptions(props.Lang, props.Outcome)},
		{"disposition", "history.disposition.label", dispositionFilterOptions(props.Lang, props.Disposition)},
	}
}

// dispositionFilterLabel pairs a verdict with its dictionary key.
type dispositionFilterLabel struct {
	value    domain.Disposition
	labelKey string
}

// dispositionFilterLabels is the ONE home of the filterable verdicts, in
// presentation order.
var dispositionFilterLabels = []dispositionFilterLabel{
	{domain.DispositionAnswered, "history.disposition.answered"},
	{domain.DispositionVoicemail, "history.disposition.voicemail"},
	{domain.DispositionIVR, "history.disposition.ivr"},
	{domain.DispositionMissed, "history.disposition.missed"},
	{domain.DispositionFailed, "history.disposition.failed"},
}

// avatarFor derives the two-glyph avatar label for a contact name or
// phone number: the LAST TWO DIGITS of a number ("61"), the first
// letters of a name's words ("AK"), or "?" for blanks. The tail — not
// the country signum the label once showed — because every peer on a
// single-country deployment shared one meaningless "+4"; the digits
// differ per peer at a glance. Deterministic, so the same peer renders
// the same mark everywhere.
func avatarFor(nameOrNumber string) string {
	trimmed := strings.TrimSpace(nameOrNumber)
	runes := []rune(trimmed)
	if len(runes) == 0 {
		return "?"
	}
	if runes[0] == '+' || (runes[0] >= '0' && runes[0] <= '9') {
		digits := domain.DigitsOf(trimmed)
		switch len(digits) {
		case 0:
			return "+"
		case 1:
			return digits
		default:
			return digits[len(digits)-2:]
		}
	}
	letters := make([]rune, 0, 2)
	wantLetter := true
	for _, r := range runes {
		if r == ' ' {
			wantLetter = true
			continue
		}
		if wantLetter {
			letters = append(letters, r)
			wantLetter = false
			if len(letters) == 2 {
				break
			}
		}
	}
	return string(letters)
}

// avatarHue maps a name or number onto a stable hue (0-359) so each peer
// keeps a consistent avatar tint across every surface.
func avatarHue(nameOrNumber string) int {
	sum := 0
	for _, r := range nameOrNumber {
		sum = (sum*31 + int(r)) % 360
	}
	return sum
}

// avatarHueClass buckets the stable hue into a 10° CSS class. The page
// CSP is style-src 'self' without unsafe-inline, so a per-avatar style
// ATTRIBUTE is blocked by the browser (the hue never applies); the hue
// rides a wp-av-h<deg> class instead. 10° buckets are visually
// indistinguishable from the exact hue.
func avatarHueClass(nameOrNumber string) string {
	return "wp-av-h" + fmtInt(avatarHue(nameOrNumber)/10*10)
}

// displayName prefers the CRM-resolved contact name and falls back to the
// raw number, so no surface ever renders blank when the integration is off
// or the number is unknown. The number itself stays on the functional
// attributes (data-dial, hidden inputs, avatar seed) — only the visible
// label switches to the name.
//
// Plain text on purpose: this same helper feeds attributes (data-name,
// aria-label, avatar seeds), so it must never emit markup. Linked names ride
// crmNameLink, the ONE place a CRM link is built.
func displayName(number string, contacts CRMContacts) string {
	if contact, ok := contacts[number]; ok && contact.Name != "" {
		return contact.Name
	}
	return number
}

// isSelfThread reports whether the thread's remote address is the
// extension's own presented DID (config identities): providers refuse
// self-addressed sends (Telnyx 40310), so the thread view warns at
// intent time instead of letting the user discover it by failing. Both
// sides run through the phone parse because config DIDs may carry
// spacing the sanitized thread remote never has; an unparseable or
// absent identity simply never warns. Chat-network threads can never
// be self-threads — the DID is a telephony identity.
func isSelfThread(identity string, remote domain.Address) bool {
	if identity == "" || remote.Network() != domain.NetworkSMS {
		return false
	}
	own, err := domain.ParsePhone(identity)
	if err != nil {
		return false
	}
	return own.String() == remote.String()
}

// networkLabel is the chat-network prefix beside a thread identity:
// the proper noun for chat networks, "" for telephony — the default
// lane wears no badge (most conversations are SMS; a badge everywhere
// is noise). Proper nouns stay untranslated in both languages.
func networkLabel(n domain.Network) string {
	switch n {
	case domain.NetworkSignal:
		return "Signal · "
	case domain.NetworkMatrix:
		return "Matrix · "
	case domain.NetworkSession:
		return "Session · "
	default:
		return ""
	}
}

// threadRemoteName is the one home of a thread's remote display line:
// the network prefix plus the CRM-or-number label. The conversation
// list row and the rail row both render it.
func threadRemoteName(thread domain.Thread, contacts CRMContacts) string {
	return networkLabel(thread.Remote.Network()) + displayName(thread.Remote.String(), contacts)
}

// formatFor is the one home of the language switch behind the timestamp
// helpers: German renders its de convention, English keeps its en form
// byte-stable so existing pins and the stack E2E never churn.
func formatFor(lang Lang, t time.Time, de, en string) string {
	if lang == LangDE {
		return t.Local().Format(de)
	}
	return t.Local().Format(en)
}

// monthLabel renders a month abbreviation for the UI language — the
// same posture as the transcripts' weekdayLabel (Go's Format spells
// English in both UI languages): the CRM due phrase ("2 Jan") would
// name the English month on a German desk.
func monthLabel(lang Lang, t time.Time) string {
	if lang != LangDE {
		return t.Format("Jan")
	}
	return [...]string{"Jan.", "Feb.", "Mär", "Apr", "Mai", "Jun", "Jul", "Aug", "Sep", "Okt", "Nov", "Dez"}[int(t.Month())-1]
}

// formatClock renders a wall-clock time for bubble meta: German gets
// the 24h convention ("16:09"), English the meridiem form
// ("4:09PM") it has always shown.
func formatClock(lang Lang, t time.Time) string {
	return formatFor(lang, t, "15:04", time.Kitchen)
}

// formatStamp renders a beyond-24h timestamp for row meta: German gets
// the numeric date convention ("22.09. 16:09"), English its meridiem
// form ("Sep 22, 4:09PM") — the same clock formatClock speaks, so an
// English page never mixes 24h row meta with 12h bubble meta.
func formatStamp(lang Lang, t time.Time) string {
	return formatFor(lang, t, "02.01. 15:04", "Jan 2, 3:04PM")
}

// fullStamp renders the unambiguous absolute moment (date, year, time)
// for hover titles: relative labels ("3h") and clock-only meta ("4:09PM")
// gain the exact instant on hover instead of hiding it. German uses the
// ISO-shaped numeric convention, English its meridiem form.
func fullStamp(lang Lang, t time.Time) string {
	return formatFor(lang, t, "02.01.2006 15:04", "Jan 2, 2006, 3:04PM")
}

// draftAge renders a pending draft's age as a language-neutral relative
// label ("now", "7m", "3h", "2d") — the review-urgency signal the
// supervised-agent panel needs (a draft pending for hours reads very
// differently than one pending for seconds, and a future veto-window
// mode will surface exactly this number). created is the agent's
// RFC3339 string; unparseable or empty answers "" (the meta line simply
// omits the age — a foreign wire shape never breaks the panel).
func draftAge(created string, now time.Time) string {
	parsed, err := time.Parse(time.RFC3339, created)
	if err != nil {
		return ""
	}
	age := now.Sub(parsed)
	switch {
	case age < 0:
		return ""
	case age < time.Minute:
		return "now"
	case age < time.Hour:
		return strconv.Itoa(int(age.Minutes())) + "m"
	case age < 24*time.Hour:
		return strconv.Itoa(int(age.Hours())) + "h"
	default:
		return strconv.Itoa(int(age.Hours()/24)) + "d"
	}
}

// draftMeta composes the drafts-panel meta line: language and
// confidence always, the pending age appended when the agent's
// timestamp parses. Composing in Go keeps the templ fragment flat (the
// conditional separator was a detector clone of the mode-runtime line)
// and gives the shape one tested home.
func draftMeta(draft AgentDraft, now time.Time) string {
	meta := draft.Language + " · " + fmtInt(draft.Confidence) + "%"
	if age := draftAge(draft.CreatedAt, now); age != "" {
		meta += " · " + age
	}
	return meta
}
