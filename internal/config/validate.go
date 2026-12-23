package config

import (
	"net"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/larsartmann/go-error-family"

	"github.com/larsartmann/webphone/internal/domain"
)

// The per-section validators: every optional seam adds its section to
// Config and its validator here, so the one-struct loader (config.go)
// stays the shape operators read.

// validateLens checks the optional lens deep-link base: absolute
// http(s), no embedded credentials, and not a loopback host (the
// browser-facing link class — the stack's loopback lensUrl serves the
// textagent, never a History-row anchor).
func validateLens(cfgLens Lens) error {
	if cfgLens.URL == "" {
		return nil
	}
	u, err := url.Parse(cfgLens.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errorfamily.Newf(errorfamily.Rejection, "config.lens.url", "lens.url %q is not an absolute http(s) URL (e.g. https://lens.example)", cfgLens.URL)
	}
	if u.User != nil {
		return errorfamily.Newf(errorfamily.Rejection, "config.lens.url", "lens.url %q carries credentials — the link renders in the operator's browser and cannot carry a secret", cfgLens.URL)
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); host == "localhost" || (ip != nil && ip.IsLoopback()) {
		return errorfamily.Newf(errorfamily.Rejection, "config.lens.url", "lens.url %q is a loopback host — use the browser-facing lens origin, not the stack's loopback lensUrl (a browser link to loopback is dead by construction)", cfgLens.URL)
	}
	return nil
}

// validateCRMCreateURL checks the optional new-contact form template: the
// contact_url rules, one placeholder over — {phone} instead of {id}. A
// template without {phone} would create a form pre-filled with nobody,
// which is worse than no affordance at all.
func validateCRMCreateURL(cfgCRM CRM) error {
	if cfgCRM.CreateURL == "" {
		return nil
	}

	if cfgCRM.URL == "" {
		return errorfamily.NewRejection("config.crm.create_url", "crm.create_url is set without crm.url: a form for a CRM this deployment cannot query is a dead affordance")
	}

	if !strings.Contains(cfgCRM.CreateURL, "{phone}") {
		return errorfamily.NewRejection("config.crm.create_url", "crm.create_url must contain the {phone} placeholder (e.g. https://crm.example/contacts/new?phone={phone}); without it every caller opens the same empty form")
	}

	u, err := url.Parse(strings.Replace(cfgCRM.CreateURL, "{phone}", "+4915112345678", 1))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errorfamily.Newf(errorfamily.Rejection, "config.crm.create_url", "crm.create_url %q is not an absolute http(s) URL template (e.g. https://crm.example/contacts/new?phone={phone})", cfgCRM.CreateURL)
	}

	return nil
}

// validateCRMContactURL checks the optional deep-link template: it needs a
// CRM to point at, an absolute http(s) shape, and the {id} placeholder:
// a template without {id} would send every caller to the same page, which
// is worse than no link at all.
func validateCRMContactURL(cfgCRM CRM) error {
	if cfgCRM.ContactURL == "" {
		return nil
	}

	if cfgCRM.URL == "" {
		return errorfamily.NewRejection("config.crm.contact_url", "crm.contact_url is set without crm.url: a link into a CRM this deployment cannot query is a dead affordance")
	}

	if !strings.Contains(cfgCRM.ContactURL, "{id}") {
		return errorfamily.NewRejection("config.crm.contact_url", "crm.contact_url must contain the {id} placeholder (e.g. https://crm.example/contacts/{id}); without it every caller links to the same page")
	}

	u, err := url.Parse(strings.Replace(cfgCRM.ContactURL, "{id}", "x", 1))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errorfamily.Newf(errorfamily.Rejection, "config.crm.contact_url", "crm.contact_url %q is not an absolute http(s) URL template (e.g. https://crm.example/contacts/{id})", cfgCRM.ContactURL)
	}

	return nil
}

// validateCRMCAFile checks the optional private-CA bundle: a trust anchor
// for a CRM this deployment cannot query would be a credential with
// nowhere to go, the same argument as crm.contact_url. The bundle's
// CONTENT is validated where it is used (crm.NewClient), because a
// readable file that holds no certificate is a runtime fact, not a
// config shape.
func validateCRMCAFile(cfgCRM CRM) error {
	if cfgCRM.CAFile == "" {
		return nil
	}

	if cfgCRM.URL == "" {
		return errorfamily.NewRejection("config.crm.ca_file",
			"crm.ca_file is set without crm.url: a trust anchor for a CRM this deployment cannot query (set crm.url, or clear crm.ca_file)")
	}

	return nil
}

// callLogDeviceName bounds a phone's name: the first half of every
// settled ref, so it stays plain lower-case ASCII that sorts and greps.
var callLogDeviceName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// validateCallLog checks the optional phone call-log ingest: an unset
// block is off, a set one is all-or-nothing. A device without its
// credential would leave the phone answered with 401 forever, a
// credential without a device has no name to settle rows under, and
// both need a CRM to journal into.
func validateCallLog(cfg Config) error {
	if cfg.CallLog.Device == "" && cfg.CallLog.Token == "" {
		return nil
	}

	switch {
	case cfg.CallLog.Device == "":
		return errorfamily.NewRejection("config.calllog.device", "calllog.token is set without calllog.device: the ingest needs both (or neither)")
	case cfg.CallLog.Token == "":
		return errorfamily.NewRejection("config.calllog.token", "calllog.device is set without calllog.token: the hook answers 401 to the phone without its credential")
	case !callLogDeviceName.MatchString(cfg.CallLog.Device):
		return errorfamily.Newf(errorfamily.Rejection, "config.calllog.device",
			"calllog.device %q is not a device name: use lower-case letters, digits, dashes or underscores, at most 32 characters", cfg.CallLog.Device)
	case cfg.CRM.URL == "":
		return errorfamily.NewRejection("config.calllog.crm", "calllog needs a configured crm: the calls journal into the CRM, nowhere else")
	}

	return nil
}

// validateDial rejects a negative cooldown (a cooldown before the dial
// is meaningless, not a tighter one).
func validateDial(cfg Dial) error {
	if cfg.Cooldown < 0 {
		return errorfamily.NewRejection("config.dial.cooldown", "dial.cooldown is negative — set a positive duration (e.g. \"2m\") or remove the key")
	}
	return nil
}

// Reports configures the Reports tab's feedback (issue #12). It holds
// no data of its own: the tab is a pure projection over the phone API's
// CDR page, so the only thing a deployment can choose is the goal it
// measures against.
type Reports struct {
	// WeeklyTalkBudget is the talk time the current week is allowed to
	// spend, rendered as one bar under the week's headline. Zero (the
	// default) renders no bar at all — a personal phone has no goal
	// unless its owner sets one.
	WeeklyTalkBudget time.Duration `json:"weekly_talk_budget" koanf:"weekly_talk_budget"`
}

// validateReports rejects a negative budget: a goal below zero cannot be
// met by any week, which is a typo, not a tighter goal.
func validateReports(cfg Reports) error {
	if cfg.WeeklyTalkBudget < 0 {
		return errorfamily.NewRejection("config.reports.weekly_talk_budget", "reports.weekly_talk_budget is negative — set a positive duration (e.g. \"10h\") or remove the key")
	}

	return nil
}

// validatePush rejects the push seam's half configurations: an ntfy
// token with no URL is a credential with nowhere to send it; a
// non-absolute ntfy URL cannot carry a publish.
func validatePush(cfg Push) error {
	switch {
	case cfg.Ntfy.URL == "" && cfg.Ntfy.Token != "":
		return errorfamily.NewRejection("config.push.ntfy.url", "push.ntfy.token is set without push.ntfy.url: a credential with nowhere to send it (set the url, or clear the token for an anonymous server)")
	}
	if cfg.Ntfy.URL != "" {
		u, err := url.Parse(cfg.Ntfy.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errorfamily.Newf(errorfamily.Rejection, "config.push.ntfy.url", "push.ntfy.url %q is not an absolute http(s) URL (e.g. https://ntfy.example.org)", cfg.Ntfy.URL)
		}
	}
	return nil
}

// validatePasskey fails closed on half a passkey configuration: a login
// mode that is half-wired would either brick passkey logins at runtime or
// silently fall back to extension logins — both worse than a failed boot.
// The password-file existence is deliberately NOT checked here (files
// rotate at runtime); it is enforced at login time, fail-closed.
// validateMatrix fails closed on half configurations: the homeserver,
// the account, its token, and the owning extension are one unit — any
// gap would mint a client that cannot authenticate (or conversations
// with no home), and boot is the honest place to say so.
func validateMatrix(m Matrix) error {
	if !m.Enabled() {
		return nil
	}
	switch {
	case m.UserID == "":
		return errorfamily.NewRejection("config.matrix.user_id", "matrix.homeserver is set without matrix.user_id: the lane needs all of homeserver, user_id, access_token, owner")
	case m.AccessToken == "":
		return errorfamily.NewRejection("config.matrix.access_token", "matrix.homeserver is set without matrix.access_token: the homeserver rejects anonymous clients (deliver the token via environmentFile)")
	case m.Owner.IsZero():
		return errorfamily.NewRejection("config.matrix.owner", "matrix.homeserver is set without matrix.owner: matrix conversations need the extension whose Messages tab owns them")
	}
	if u, err := url.Parse(m.Homeserver); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errorfamily.Newf(errorfamily.Rejection, "config.matrix.homeserver", "matrix.homeserver %q is not an absolute http(s) URL (e.g. https://matrix.example.org)", m.Homeserver)
	}
	if _, err := domain.ParseAddress(domain.NetworkMatrix, m.UserID); err != nil {
		return errorfamily.Newf(errorfamily.Rejection, "config.matrix.user_id", "matrix.user_id %q is not a Matrix user id (@localpart:server)", m.UserID)
	}
	return nil
}

// validateSignal mirrors validateMatrix for the signal-cli lane: the
// socket, the sending account, and the owning extension are one unit.
func validateSignal(s Signal) error {
	if !s.Enabled() {
		return nil
	}
	switch {
	case s.Account == "":
		return errorfamily.NewRejection("config.signal.account", "signal.socket_path is set without signal.account: the multi-account daemon needs the number to send from")
	case s.Owner.IsZero():
		return errorfamily.NewRejection("config.signal.owner", "signal.socket_path is set without signal.owner: signal conversations need the extension whose Messages tab owns them")
	}
	if !strings.HasPrefix(s.SocketPath, "/") {
		return errorfamily.Newf(errorfamily.Rejection, "config.signal.socket_path", "signal.socket_path %q is not an absolute path (e.g. /run/signal-cli/socket)", s.SocketPath)
	}
	if s.AttachmentsDir != "" && !strings.HasPrefix(s.AttachmentsDir, "/") {
		return errorfamily.Newf(errorfamily.Rejection, "config.signal.attachments_dir", "signal.attachments_dir %q is not an absolute path (e.g. /var/lib/signal-cli/attachments)", s.AttachmentsDir)
	}
	return nil
}

func validatePasskey(p Passkey) error {
	if !p.Enabled() {
		return nil
	}
	if p.RPID == "" {
		return errorfamily.NewRejection("config.auth.passkey.rp_id", "auth.passkey: rp_id is required when the passkey mode is configured (the registrable domain the passkeys bind to, e.g. pbx.example.org)")
	}
	if len(p.RPOrigins) == 0 {
		return errorfamily.NewRejection("config.auth.passkey.rp_origins", "auth.passkey: rp_origins is required (at least one absolute origin, e.g. https://pbx.example.org)")
	}
	for _, origin := range p.RPOrigins {
		u, err := url.Parse(origin)
		if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" {
			return errorfamily.Newf(errorfamily.Rejection, "config.auth.passkey.rp_origins", "auth.passkey.rp_origins: %q is not an absolute origin (want scheme://host, e.g. https://pbx.example.org)", origin)
		}
		// WebAuthn binds the RP ID to the origin's DOMAIN — ports are
		// irrelevant (a loopback dev origin carries one), so the honest
		// mismatch test compares hostnames, not host:port.
		if u.Hostname() != p.RPID {
			return errorfamily.Newf(errorfamily.Rejection, "config.auth.passkey.rp_id", "auth.passkey: rp_id %q must equal the host of every rp_origins entry (got %q): a mismatch binds passkeys the browser then refuses to use", p.RPID, u.Hostname())
		}
	}
	if len(p.Users) == 0 {
		return errorfamily.NewRejection("config.auth.passkey.users", "auth.passkey: users is required — without an email→line mapping no passkey login can mint a session")
	}
	for email, user := range p.Users {
		if !strings.Contains(email, "@") || strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@") {
			return errorfamily.Newf(errorfamily.Rejection, "config.auth.passkey.users", "auth.passkey.users: key %q is not an email address", email)
		}
		if len(user.Extensions) == 0 {
			return errorfamily.Newf(errorfamily.Rejection, "config.auth.passkey.users", "auth.passkey.users: %q has no extensions — a passkey login needs at least one extension to bind its session to", email)
		}
		for _, raw := range user.Extensions {
			parsed, err := domain.ParseExtension(raw)
			if err != nil || parsed.String() != raw {
				return errorfamily.Newf(errorfamily.Rejection, "config.auth.passkey.users", "auth.passkey.users: extension %q of %q is not a normalized extension (sanitize it exactly as it appears in the directory)", raw, email)
			}
			file, ok := p.ExtensionPasswordFiles[raw]
			if !ok || file == "" {
				return errorfamily.Newf(errorfamily.Rejection, "config.auth.passkey.extension_password_files", "auth.passkey.extension_password_files: no password file for extension %q (mapped by %q) — passkey login must source the SIP directory password server-side", raw, email)
			}
		}
	}
	return nil
}

// validateAdminUsers checks the admin flag on the SHARED user map
// (auth.users, with the historical passkey.users fallback — the same
// shape SSOConfig reads). The flag is meaningful in every login mode
// that resolves the shared map, so the check lives OUTSIDE
// validatePasskey's enabled gate.
func validateAdminUsers(a Auth) error {
	users := a.Users
	if len(users) == 0 {
		users = a.Passkey.Users
	}
	for email, user := range users {
		if user.Admin && len(user.Extensions) == 0 {
			return errorfamily.Newf(errorfamily.Rejection, "config.auth.users",
				"auth.users: %q is admin without extensions — an admin still signs in through a mapped line; map at least one extension or drop the admin flag", email)
		}
	}
	return nil
}

// validateOAuth2 fails closed on half an OIDC configuration: a login mode
// that is half-wired would either brick SSO logins at runtime or silently
// fall back to extension logins — both worse than a failed boot. The
// client-secret FILE is deliberately not read here (it rotates at
// runtime); it is enforced at login time, fail-closed.
func validateOAuth2(o OAuth2) error {
	if !o.Enabled() {
		return nil
	}
	if o.Issuer == "" {
		return errorfamily.NewRejection("config.auth.oauth2.issuer", "auth.oauth2: issuer is required when the OIDC mode is configured (the IdP discovery base URL, e.g. https://auth.example.org)")
	}
	u, err := url.Parse(o.Issuer)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		return errorfamily.Newf(errorfamily.Rejection, "config.auth.oauth2.issuer", "auth.oauth2.issuer %q is not a bare https URL (no query/fragment: the issuer claim must match verbatim)", o.Issuer)
	}
	if o.ClientID == "" {
		return errorfamily.NewRejection("config.auth.oauth2.client_id", "auth.oauth2: client_id is required (the registered OIDC client id)")
	}
	if o.ClientSecretFile == "" {
		return errorfamily.NewRejection("config.auth.oauth2.client_secret_file", "auth.oauth2: client_secret_file is required — the client is confidential and the secret must never live in the config file")
	}
	if o.RedirectURL == "" {
		return errorfamily.NewRejection("config.auth.oauth2.redirect_url", "auth.oauth2: redirect_url is required (the registered callback, e.g. https://pbx.example.org/api/auth/oauth2/callback)")
	}
	ru, err := url.Parse(o.RedirectURL)
	if err != nil || ru.Scheme != "https" || ru.Host == "" {
		return errorfamily.Newf(errorfamily.Rejection, "config.auth.oauth2.redirect_url", "auth.oauth2.redirect_url %q is not an absolute https URL", o.RedirectURL)
	}
	hasOpenID := false
	for _, scope := range o.Scopes {
		if scope == "openid" {
			hasOpenID = true
		}
	}
	if !hasOpenID {
		return errorfamily.NewRejection("config.auth.oauth2.scopes", "auth.oauth2.scopes must include \"openid\" (without it the IdP returns no id_token and no login can complete)")
	}
	return nil
}
