package config

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/webphone/internal/domain"
)

// scrubEnv clears every WEBPHONE_* variable for the duration of the test:
// the env provider reads the whole process environment, so one stray
// WEBPHONE_ADDR on the host would flip assertions.
func scrubEnv(t *testing.T) {
	t.Helper()
	for _, kv := range os.Environ() {
		key, value, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(key, "WEBPHONE_") {
			continue
		}
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Setenv(key, value) })
	}
}

func absentConfigFile(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "missing.json")
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadDefaults(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" {
		t.Errorf("addr: got %q, want :8080", cfg.Addr)
	}
	if cfg.DataDir != "/var/lib/webphone" {
		t.Errorf("data_dir: got %q", cfg.DataDir)
	}
	if cfg.WebsocketPath != "/sip" {
		t.Errorf("websocket_path: got %q", cfg.WebsocketPath)
	}
	if cfg.SessionTTL != 7*24*time.Hour {
		t.Errorf("session_ttl: got %s, want the 7d sliding idle window", cfg.SessionTTL)
	}
	if cfg.SessionMaxTTL != 30*24*time.Hour {
		t.Errorf("session_max_ttl: got %s, want the 30d absolute cap", cfg.SessionMaxTTL)
	}
	if cfg.Gateway.Mode != GatewayLoopback {
		t.Errorf("gateway.mode: got %q", cfg.Gateway.Mode)
	}
	if len(cfg.ICEServers) != 0 {
		t.Errorf("ice_servers: got %d, want none", len(cfg.ICEServers))
	}
	if len(cfg.Contacts) != 0 {
		t.Errorf("contacts: got %d, want none", len(cfg.Contacts))
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
	t.Setenv("WEBPHONE_ADDR", "127.0.0.1:9099")
	t.Setenv("WEBPHONE_DATA_DIR", "/tmp/webphone-data") // single underscore stays literal
	t.Setenv("WEBPHONE_GATEWAY__MODE", "webhook")       // double underscore nests
	t.Setenv("WEBPHONE_GATEWAY__WEBHOOK_URL", "http://provider.example:9000")
	t.Setenv("WEBPHONE_GATEWAY__WEBHOOK_SECRET", "provider-secret")
	t.Setenv("WEBPHONE_SESSION_TTL", "24h")
	t.Setenv("WEBPHONE_SESSION_MAX_TTL", "2160h")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:9099" {
		t.Errorf("addr: got %q", cfg.Addr)
	}
	if cfg.DataDir != "/tmp/webphone-data" {
		t.Errorf("data_dir: got %q (single underscores must stay literal)", cfg.DataDir)
	}
	if cfg.Gateway.Mode != GatewayWebhook {
		t.Errorf("gateway.mode: got %q", cfg.Gateway.Mode)
	}
	if cfg.Gateway.WebhookURL != "http://provider.example:9000" {
		t.Errorf("gateway.webhook_url: got %q (single underscore inside the leaf key)", cfg.Gateway.WebhookURL)
	}
	if cfg.Gateway.WebhookSecret != "provider-secret" {
		t.Errorf("gateway.webhook_secret: got %q", cfg.Gateway.WebhookSecret)
	}
	if cfg.SessionTTL != 24*time.Hour {
		t.Errorf("session_ttl: got %s", cfg.SessionTTL)
	}
	if cfg.SessionMaxTTL != 90*24*time.Hour {
		t.Errorf("session_max_ttl: got %s", cfg.SessionMaxTTL)
	}
}

func TestLoadJSONFile(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{
		"addr": ":9090",
		"data_dir": "/srv/webphone",
		"sip_domain": "pbx.example.org",
		"websocket_path": "/wss",
		"phone_api": {
			"esl_host": "127.0.0.1",
			"esl_port": 8021,
			"esl_password_file": "/run/secrets/fs-esl",
			"domain": "pbx.example.org",
			"voicemail_db": "/var/lib/freeswitch/db/voicemail_default.db",
			"cdr_file": "/var/log/freeswitch/cdr-csv/Master.csv"
		},
		"session_ttl": "12h30m",
		"ice_servers": [
			{"urls": ["stun:stun.example.org:3478"]},
			{"urls": ["turn:turn.example.org:3478"], "username": "u", "credential": "pw"}
		],
		"contacts": [{"name": "Support", "number": "2000"}],
		"gateway": {"mode": "loopback"}
	}`))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9090" || cfg.DataDir != "/srv/webphone" {
		t.Errorf("scalars: addr %q data_dir %q", cfg.Addr, cfg.DataDir)
	}
	if cfg.SIPDomain != "pbx.example.org" || cfg.WebsocketPath != "/wss" {
		t.Errorf("sip config: domain %q path %q", cfg.SIPDomain, cfg.WebsocketPath)
	}
	if cfg.PhoneAPIURL != "" {
		t.Errorf("phone_api_url is retired and must stay empty: got %q", cfg.PhoneAPIURL)
	}
	if !cfg.PhoneAPI.Configured() || cfg.PhoneAPI.ESLHost != "127.0.0.1" || cfg.PhoneAPI.ESLPort != 8021 {
		t.Errorf("phone_api: got %+v", cfg.PhoneAPI)
	}
	if cfg.SessionTTL != 12*time.Hour+30*time.Minute {
		t.Errorf("session_ttl: got %s", cfg.SessionTTL)
	}
	if len(cfg.ICEServers) != 2 {
		t.Fatalf("ice_servers: got %d, want 2", len(cfg.ICEServers))
	}
	if len(cfg.ICEServers[0].URLs) != 1 || cfg.ICEServers[0].URLs[0] != "stun:stun.example.org:3478" {
		t.Errorf("ice_servers[0]: %+v", cfg.ICEServers[0])
	}
	if cfg.ICEServers[1].Username != "u" || cfg.ICEServers[1].Credential != "pw" {
		t.Errorf("ice_servers[1] credentials: %+v", cfg.ICEServers[1])
	}
	if len(cfg.Contacts) != 1 || cfg.Contacts[0].Name != "Support" {
		t.Errorf("contacts: %+v", cfg.Contacts)
	}
}

func TestLoadFileOverriddenByEnv(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"addr": ":9090"}`))
	t.Setenv("WEBPHONE_ADDR", ":7070")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":7070" {
		t.Errorf("env must win over file: got %q", cfg.Addr)
	}
}

func TestLoadWebhookSecretFile(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
	t.Setenv("WEBPHONE_ADDR", "127.0.0.1:9099")
	t.Setenv("WEBPHONE_DATA_DIR", t.TempDir())
	t.Setenv("WEBPHONE_GATEWAY__MODE", "webhook")
	t.Setenv("WEBPHONE_GATEWAY__WEBHOOK_URL", "http://provider.example:9000")

	secretFile := filepath.Join(t.TempDir(), "gateway-secret")
	if err := os.WriteFile(secretFile, []byte("file-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WEBPHONE_GATEWAY__WEBHOOK_SECRET_FILE", secretFile) // single underscores stay literal

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Gateway.WebhookSecret != "file-secret" {
		t.Errorf("gateway.webhook_secret from file: got %q, want %q (trailing newline trimmed)", cfg.Gateway.WebhookSecret, "file-secret")
	}
	if cfg.Gateway.WebhookSecretFile != secretFile {
		t.Errorf("gateway.webhook_secret_file: got %q", cfg.Gateway.WebhookSecretFile)
	}
}

// TestASRSeam pins the asymmetric enable rule: a URL alone is a complete
// (unauthenticated, loopback) provider, a token/model ride along, and a
// token without a URL fails closed.
func TestASRSeam(t *testing.T) {
	t.Run("disabled by default", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.ASR.Enabled() {
			t.Errorf("asr must be off with zero config")
		}
	})
	t.Run("url alone enables", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_ASR__URL", "http://127.0.0.1:8081")
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.ASR.Enabled() {
			t.Errorf("asr.url alone must enable the seam")
		}
	})
	t.Run("token and model ride along", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_ASR__URL", "https://asr.example.org")
		t.Setenv("WEBPHONE_ASR__TOKEN", "secret")
		t.Setenv("WEBPHONE_ASR__MODEL", "large-v3")
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.ASR.Token != "secret" || cfg.ASR.Model != "large-v3" {
			t.Errorf("asr token/model: %+v", cfg.ASR)
		}
	})
	t.Run("token without url fails closed", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_ASR__TOKEN", "secret")
		if _, err := Load(); err == nil {
			t.Fatal("asr.token without asr.url: want error")
		}
	})
	t.Run("non-absolute url fails", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_ASR__URL", "not-a-url")
		if _, err := Load(); err == nil {
			t.Fatal("asr.url not absolute: want error")
		}
	})
	t.Run("google project alone enables", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_ASR__PROVIDER", "google")
		t.Setenv("WEBPHONE_ASR__PROJECT", "my-proj")
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.ASR.Google() || !cfg.ASR.Enabled() {
			t.Errorf("google provider with project must enable the seam: %+v", cfg.ASR)
		}
	})
	t.Run("google token without url is legitimate", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_ASR__PROVIDER", "google")
		t.Setenv("WEBPHONE_ASR__PROJECT", "my-proj")
		t.Setenv("WEBPHONE_ASR__TOKEN", "gkey")
		if _, err := Load(); err != nil {
			t.Fatalf("google api key without endpoint override is fine: %v", err)
		}
	})
}

// TestTextAgentSeam pins the both-or-neither rule: the review API is
// bearer-authed, so one half of the pair is a Rejection, and a
// non-absolute URL never reaches the client.
func TestTextAgentSeam(t *testing.T) {
	t.Run("disabled by default", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.TextAgent.Enabled() {
			t.Error("textagent must be off with zero config")
		}
	})
	t.Run("the pair enables", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_TEXTAGENT__URL", "http://127.0.0.1:8071")
		t.Setenv("WEBPHONE_TEXTAGENT__SECRET_FILE", "/run/secrets/textagent")
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.TextAgent.Enabled() || cfg.TextAgent.SecretFile != "/run/secrets/textagent" {
			t.Errorf("textagent pair must enable the seam: %+v", cfg.TextAgent)
		}
	})
	t.Run("secret without url fails closed", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_TEXTAGENT__SECRET_FILE", "/run/secrets/textagent")
		if _, err := Load(); err == nil {
			t.Fatal("textagent.secret_file without textagent.url: want error")
		}
	})
	t.Run("url without secret fails closed", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_TEXTAGENT__URL", "http://127.0.0.1:8071")
		if _, err := Load(); err == nil {
			t.Fatal("textagent.url without textagent.secret_file: want error")
		}
	})
	t.Run("non-absolute url fails", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
		t.Setenv("WEBPHONE_TEXTAGENT__URL", "127.0.0.1:8071")
		t.Setenv("WEBPHONE_TEXTAGENT__SECRET_FILE", "/run/secrets/textagent")
		if _, err := Load(); err == nil {
			t.Fatal("textagent.url not absolute http(s): want error")
		}
	})
}

func TestLoadWebhookSecretFileErrors(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
	t.Setenv("WEBPHONE_ADDR", "127.0.0.1:9099")
	t.Setenv("WEBPHONE_DATA_DIR", t.TempDir())
	t.Setenv("WEBPHONE_GATEWAY__MODE", "webhook")
	t.Setenv("WEBPHONE_GATEWAY__WEBHOOK_URL", "http://provider.example:9000")

	emptyFile := filepath.Join(t.TempDir(), "empty")
	if err := os.WriteFile(emptyFile, []byte("   \n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{
			name:    "missing file",
			env:     map[string]string{"WEBPHONE_GATEWAY__WEBHOOK_SECRET_FILE": "/nonexistent/gateway-secret"},
			wantErr: "gateway.webhook_secret_file /nonexistent/gateway-secret",
		},
		{
			name:    "empty file",
			env:     map[string]string{"WEBPHONE_GATEWAY__WEBHOOK_SECRET_FILE": emptyFile},
			wantErr: "is empty",
		},
		{
			name: "both secret and secret file",
			env: map[string]string{
				"WEBPHONE_GATEWAY__WEBHOOK_SECRET":      "inline-secret",
				"WEBPHONE_GATEWAY__WEBHOOK_SECRET_FILE": emptyFile,
			},
			wantErr: "at most one of webhook_secret / webhook_secret_file",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Load() error = %v, want containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestLoadRejectsInvalidConfigs(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{
			name:    "unknown gateway mode",
			env:     map[string]string{"WEBPHONE_GATEWAY__MODE": "carrier-pigeon"},
			wantErr: "not one of loopback|webhook",
		},
		{
			name:    "webhook mode without url",
			env:     map[string]string{"WEBPHONE_GATEWAY__MODE": "webhook"},
			wantErr: "webhook_url is required",
		},
		{
			name: "absolute cap below the idle window",
			env: map[string]string{
				"WEBPHONE_SESSION_TTL":     "48h",
				"WEBPHONE_SESSION_MAX_TTL": "24h",
			},
			wantErr: "session_max_ttl (24h0m0s) must be >= session_ttl (48h0m0s)",
		},
		{
			name:    "malformed json file",
			wantErr: "config file",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scrubEnv(t)
			if tc.name == "malformed json file" {
				t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"addr": `))
			} else {
				t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
				for key, value := range tc.env {
					t.Setenv(key, value)
				}
			}
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %v, want containing %q", err, tc.wantErr)
			}
		})
	}
}

// TestLoadValidatesCSRFConfig pins the fronting-deployment validation: the
// trusted origins must be absolute origins and the trusted proxies valid
// IP/CIDR entries, because a typo would otherwise surface as a library
// panic at handler construction instead of a startup error naming the key.
func TestLoadValidatesCSRFConfig(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		wantErr string
	}{
		{
			name:    "relative origin",
			file:    `{"csrf": {"trusted_origins": ["pbx.example.org"]}}`,
			wantErr: "not an absolute origin",
		},
		{
			name:    "origin without host",
			file:    `{"csrf": {"trusted_origins": ["https://"]}}`,
			wantErr: "not an absolute origin",
		},
		{
			name:    "proxy neither IP nor CIDR",
			file:    `{"csrf": {"trusted_proxies": ["nginx-local"]}}`,
			wantErr: "not an IP address or CIDR network",
		},
		{
			name:    "valid csrf section loads",
			file:    `{"csrf": {"trusted_proxies": ["127.0.0.1", "10.8.0.0/24"], "trusted_origins": ["https://pbx.example.org"]}}`,
			wantErr: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scrubEnv(t)
			t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, tc.file))
			_, err := Load()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("valid config rejected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %v, want containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestEnvKeyToPath(t *testing.T) {
	cases := []struct{ env, want string }{
		{"WEBPHONE_ADDR", "addr"},
		{"WEBPHONE_DATA_DIR", "data_dir"},
		{"WEBPHONE_SIP_DOMAIN", "sip_domain"},
		{"WEBPHONE_GATEWAY__MODE", "gateway.mode"},
		{"WEBPHONE_GATEWAY__WEBHOOK_URL", "gateway.webhook_url"},
		{"webphone_gateway__webhook_secret", "gateway.webhook_secret"},
	}
	for _, tc := range cases {
		if got := envKeyToPath(tc.env); got != tc.want {
			t.Errorf("envKeyToPath(%q) = %q, want %q", tc.env, got, tc.want)
		}
	}
}

// TestLoadValidatesIdentities pins the own-number feed's config contract:
// owner-formatted DIDs are allowed (the value renders verbatim), but a
// non-normalized extension key would make the signed-in extension's
// lookup silently miss, and a DID without dialable characters is a typo.
func TestLoadValidatesIdentities(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"identities":{"1001":"+49 30 12345678"}}`))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Identities[domain.MustParseExtension("1001")] != "+49 30 12345678" {
		t.Fatalf("identities: got %v", cfg.Identities)
	}

	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"identities":{"10 01":"+493012345678"}}`))
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "normalized extension") {
		t.Fatalf("non-normalized key: err %v, want normalized-extension rejection", err)
	}

	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"identities":{"1001":"!!!"}}`))
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "dialable") {
		t.Fatalf("dialable-less DID: err %v, want dialable rejection", err)
	}
}

// TestLoadValidatesSharedContacts pins the directory feed's fail-closed
// posture (2026-09-30 data-model review, the contacts half of the
// identities rule): a shared contact whose number has no dialable
// characters boots LOUD instead of silently missing at dial time.
func TestLoadValidatesSharedContacts(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"contacts":[{"name":"Alice","number":"+49 30 12345678"}]}`))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Contacts) != 1 || cfg.Contacts[0].Name != "Alice" {
		t.Fatalf("contacts: got %v", cfg.Contacts)
	}

	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"contacts":[{"name":"Bob","number":"???"}]}`))
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "dialable") {
		t.Fatalf("dialable-less contact: err %v, want dialable rejection", err)
	}
}

// TestLoadValidatesCRMConfig pins the integration's fail-closed posture:
// half a configuration (URL without token, token without URL) is a startup
// error, not a silently broken enrichment, and the URL must be absolute
// http(s) — the client would otherwise build requests against garbage.
func TestLoadValidatesCRMConfig(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{
			name:    "url without token",
			env:     map[string]string{"WEBPHONE_CRM__URL": "http://127.0.0.1:8080"},
			wantErr: "crm.url is set without crm.token",
		},
		{
			name:    "token without url",
			env:     map[string]string{"WEBPHONE_CRM__TOKEN": "sekrit"},
			wantErr: "crm.token is set without crm.url",
		},
		{
			name: "relative url",
			env: map[string]string{
				"WEBPHONE_CRM__URL":   "crm.example.org",
				"WEBPHONE_CRM__TOKEN": "sekrit",
			},
			wantErr: "not an absolute http(s) URL",
		},
		{
			// A deep link into a CRM this deployment cannot query would be a
			// dead affordance: names would link into someone else's system.
			name: "contact url without a crm",
			env: map[string]string{
				"WEBPHONE_CRM__CONTACT_URL": "https://crm.example.org/contacts/{id}",
			},
			wantErr: "crm.contact_url is set without crm.url",
		},
		{
			// A template without {id} sends every caller to the same page,
			// which is worse than no link at all.
			name: "contact url without the id placeholder",
			env: map[string]string{
				"WEBPHONE_CRM__URL":         "https://crm.example.org",
				"WEBPHONE_CRM__TOKEN":       "sekrit",
				"WEBPHONE_CRM__CONTACT_URL": "https://crm.example.org/contacts",
			},
			wantErr: "must contain the {id} placeholder",
		},
		{
			name: "contact url that is not absolute",
			env: map[string]string{
				"WEBPHONE_CRM__URL":         "https://crm.example.org",
				"WEBPHONE_CRM__TOKEN":       "sekrit",
				"WEBPHONE_CRM__CONTACT_URL": "/contacts/{id}",
			},
			wantErr: "not an absolute http(s) URL template",
		},
		{
			// A trust anchor for a CRM this deployment cannot query is a
			// credential with nowhere to go (issue #9's CA lane).
			name: "ca file without a crm",
			env: map[string]string{
				"WEBPHONE_CRM__CA_FILE": "/etc/webphone/crm-ca.pem",
			},
			wantErr: "crm.ca_file is set without crm.url",
		},
		{
			name: "valid crm section loads",
			env: map[string]string{
				"WEBPHONE_CRM__URL":   "https://crm.example.org",
				"WEBPHONE_CRM__TOKEN": "sekrit",
			},
		},
		{
			// The CA's CONTENT is validated where it is used (a readable
			// file with no certificate is a runtime fact, not a shape), so
			// a configured path alone loads.
			name: "valid crm section with a private ca bundle",
			env: map[string]string{
				"WEBPHONE_CRM__URL":     "https://crm.example.org",
				"WEBPHONE_CRM__TOKEN":   "sekrit",
				"WEBPHONE_CRM__CA_FILE": "/etc/webphone/crm-ca.pem",
			},
		},
		{
			name: "valid crm section with deep links",
			env: map[string]string{
				"WEBPHONE_CRM__URL":         "https://crm.example.org",
				"WEBPHONE_CRM__TOKEN":       "sekrit",
				"WEBPHONE_CRM__CONTACT_URL": "https://crm.example.org/contacts/{id}",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scrubEnv(t)
			t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
			for key, value := range tc.env {
				t.Setenv(key, value)
			}
			cfg, err := Load()
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("Load() = error %v, want nil", err)
				}
				if cfg.CRM.URL != tc.env["WEBPHONE_CRM__URL"] || cfg.CRM.Token != "sekrit" {
					t.Errorf("crm block: %+v", cfg.CRM)
				}
				if cfg.CRM.ContactURL != tc.env["WEBPHONE_CRM__CONTACT_URL"] {
					t.Errorf("crm.contact_url = %q, want %q", cfg.CRM.ContactURL, tc.env["WEBPHONE_CRM__CONTACT_URL"])
				}
				if cfg.CRM.CAFile != tc.env["WEBPHONE_CRM__CA_FILE"] {
					t.Errorf("crm.ca_file = %q, want %q", cfg.CRM.CAFile, tc.env["WEBPHONE_CRM__CA_FILE"])
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %v, want containing %q", err, tc.wantErr)
			}
		})
	}
}

// TestLoadResolvesCRMTokenFile pins the credential form (the NixOS
// module's LoadCredential lane): the file resolves into Token
// (whitespace trimmed), both sources together are the one-fact drift
// rejection, and an empty or missing file fails the boot loudly —
// never a client that authenticates with garbage.
func TestLoadResolvesCRMTokenFile(t *testing.T) {
	scrubEnv(t)
	tokenFile := filepath.Join(t.TempDir(), "crm-token")
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))

	// Missing file: loud boot failure naming the setting.
	t.Setenv("WEBPHONE_CRM__URL", "https://crm.example.org")
	t.Setenv("WEBPHONE_CRM__TOKEN_FILE", tokenFile)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "crm.token_file") {
		t.Fatalf("missing token file: %v, want a crm.token_file rejection", err)
	}

	// Empty file: same loud failure.
	if err := os.WriteFile(tokenFile, []byte("   \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "is empty") {
		t.Fatalf("empty token file: %v, want the empty rejection", err)
	}

	// Valid file: resolves into Token (trimmed).
	if err := os.WriteFile(tokenFile, []byte("  sekrit-from-credential \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load with token file: %v", err)
	}
	if cfg.CRM.Token != "sekrit-from-credential" {
		t.Fatalf("resolved token: %q", cfg.CRM.Token)
	}

	// Both sources: the drift rejection fires BEFORE the read.
	t.Setenv("WEBPHONE_CRM__TOKEN", "inline")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "at most one of token / token_file") {
		t.Fatalf("both sources: %v, want the token_sources rejection", err)
	}
}

// TestLoadValidatesCallLogConfig pins the phone call-log ingest's block:
// unset is off; a set block is all-or-nothing (device, token and a
// configured CRM); and the device name stays a plain lower-case word,
// because it is the first half of every ref the CRM journals.
func TestLoadValidatesCallLogConfig(t *testing.T) {
	crmEnv := map[string]string{"WEBPHONE_CRM__URL": "https://crm.example.org", "WEBPHONE_CRM__TOKEN": "sekrit"}
	both := func(device string) map[string]string {
		return map[string]string{
			"WEBPHONE_CALLLOG__DEVICE": device,
			"WEBPHONE_CALLLOG__TOKEN":  "phone-secret",
		}
	}
	withCRM := func(device string) map[string]string {
		env := make(map[string]string, len(crmEnv)+len(both(device)))
		maps.Copy(env, crmEnv)
		maps.Copy(env, both(device))
		return env
	}

	cases := []struct {
		name       string
		env        map[string]string
		wantErr    string
		wantDevice string
	}{
		{name: "token without device", env: both(""), wantErr: "calllog.token is set without calllog.device"},
		{name: "device without token", env: map[string]string{"WEBPHONE_CALLLOG__DEVICE": "edge60"}, wantErr: "calllog.device is set without calllog.token"},
		{name: "device and token without a crm", env: both("edge60"), wantErr: "calllog needs a configured crm"},
		{name: "an upper-case device name", env: withCRM("Edge60"), wantErr: "is not a device name"},
		{name: "a device name with a space", env: withCRM("my phone"), wantErr: "is not a device name"},
		{name: "a device name starting with a dash", env: withCRM("-edge"), wantErr: "is not a device name"},
		{name: "a device name carrying the ref separator", env: withCRM("edge:60"), wantErr: "is not a device name"},
		{name: "a device name past 32 characters", env: withCRM(strings.Repeat("a", 33)), wantErr: "is not a device name"},
		{name: "a valid block loads", env: withCRM("edge60"), wantDevice: "edge60"},
		{name: "digits, dashes and underscores load", env: withCRM("edge_60-pro"), wantDevice: "edge_60-pro"},
		{name: "32 characters load", env: withCRM(strings.Repeat("a", 32)), wantDevice: strings.Repeat("a", 32)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scrubEnv(t)
			t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
			for key, value := range tc.env {
				t.Setenv(key, value)
			}
			cfg, err := Load()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("error %v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() = error %v, want nil", err)
			}
			if cfg.CallLog.Device != tc.wantDevice || cfg.CallLog.Token != "phone-secret" {
				t.Errorf("calllog block: %+v", cfg.CallLog)
			}
		})
	}
}

// TestLoadCallLogUnsetIsOff pins the zero-config product: no calllog
// block means the ingest is off, and nothing about it is required.
func TestLoadCallLogUnsetIsOff(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() = error %v, want nil", err)
	}
	if cfg.CallLog != (CallLog{}) {
		t.Fatalf("calllog block must be the zero value, got %+v", cfg.CallLog)
	}
}

// TestLoadResolvesCallLogTokenFile pins the ingest's credential form at
// the bar of the CRM pin above: the file resolves into Token (whitespace
// trimmed), both sources together are the one-fact drift rejection, and
// an empty or missing file fails the boot loudly.
func TestLoadResolvesCallLogTokenFile(t *testing.T) {
	scrubEnv(t)
	tokenFile := filepath.Join(t.TempDir(), "calllog-token")
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
	t.Setenv("WEBPHONE_CRM__URL", "https://crm.example.org")
	t.Setenv("WEBPHONE_CRM__TOKEN", "sekrit")
	t.Setenv("WEBPHONE_CALLLOG__DEVICE", "edge60")
	t.Setenv("WEBPHONE_CALLLOG__TOKEN_FILE", tokenFile)

	// Missing file: loud boot failure naming the setting.
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "calllog.token_file") {
		t.Fatalf("missing token file: %v, want a calllog.token_file rejection", err)
	}

	// Empty file: same loud failure.
	if err := os.WriteFile(tokenFile, []byte("   \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "is empty") {
		t.Fatalf("empty token file: %v, want the empty rejection", err)
	}

	// Valid file: resolves into Token (trimmed).
	if err := os.WriteFile(tokenFile, []byte("  phone-secret-from-credential \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load with token file: %v", err)
	}
	if cfg.CallLog.Token != "phone-secret-from-credential" {
		t.Fatalf("resolved token: %q", cfg.CallLog.Token)
	}

	// Both sources: the drift rejection fires BEFORE the read.
	t.Setenv("WEBPHONE_CALLLOG__TOKEN", "inline")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "calllog: set at most one of token / token_file") {
		t.Fatalf("both sources: %v, want the token_sources rejection", err)
	}
}

// TestLoadResolvesPaperlessTokenFile pins the archive seam's credential
// form at the same bar as the CRM pin above: the file resolves into
// Token (whitespace trimmed), both sources together are the one-fact
// drift rejection, and an empty or missing file fails the boot loudly.
// (The field shipped unresolved — a token_file-only deployment used to
// fail the both-or-neither validation with a misleading "token is set
// without paperless.url" message.)
func TestLoadResolvesPaperlessTokenFile(t *testing.T) {
	scrubEnv(t)
	tokenFile := filepath.Join(t.TempDir(), "paperless-token")
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))

	// Missing file: loud boot failure naming the setting.
	t.Setenv("WEBPHONE_PAPERLESS__URL", "http://127.0.0.1:2280")
	t.Setenv("WEBPHONE_PAPERLESS__TOKEN_FILE", tokenFile)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "paperless.token_file") {
		t.Fatalf("missing token file: %v, want a paperless.token_file rejection", err)
	}

	// Empty file: same loud failure.
	if err := os.WriteFile(tokenFile, []byte("   \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "is empty") {
		t.Fatalf("empty token file: %v, want the empty rejection", err)
	}

	// Valid file: resolves into Token (trimmed), and the both-or-neither
	// validation passes because the seam now reads as fully configured.
	if err := os.WriteFile(tokenFile, []byte("  sekrit-from-credential \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load with token file: %v", err)
	}
	if cfg.Paperless.Token != "sekrit-from-credential" {
		t.Fatalf("resolved token: %q", cfg.Paperless.Token)
	}

	// Both sources: the drift rejection fires BEFORE the read.
	t.Setenv("WEBPHONE_PAPERLESS__TOKEN", "inline")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "at most one of token / token_file") {
		t.Fatalf("both sources: %v, want the token_sources rejection", err)
	}
}

// TestLoadValidatesPaperlessConfig pins the archive seam's fail-closed
// posture, copied from the CRM seam: half a configuration is a startup
// error, never a silently disabled (or broken) archive, and the URL must
// be absolute http(s) — the SDK constructor would reject it at boot
// anyway, but the config error names the offending key.
func TestLoadValidatesPaperlessConfig(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{
			name:    "url without token",
			env:     map[string]string{"WEBPHONE_PAPERLESS__URL": "http://127.0.0.1:2280"},
			wantErr: "paperless.url is set without paperless.token",
		},
		{
			name:    "token without url",
			env:     map[string]string{"WEBPHONE_PAPERLESS__TOKEN": "sekrit"},
			wantErr: "paperless.token is set without paperless.url",
		},
		{
			name: "relative url",
			env: map[string]string{
				"WEBPHONE_PAPERLESS__URL":   "paperless.example.org",
				"WEBPHONE_PAPERLESS__TOKEN": "sekrit",
			},
			wantErr: "not an absolute http(s) URL",
		},
		{
			name: "valid paperless section loads",
			env: map[string]string{
				"WEBPHONE_PAPERLESS__URL":   "https://paperless.example.org",
				"WEBPHONE_PAPERLESS__TOKEN": "sekrit",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scrubEnv(t)
			t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
			for key, value := range tc.env {
				t.Setenv(key, value)
			}
			cfg, err := Load()
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("Load() = error %v, want nil", err)
				}
				if cfg.Paperless.URL != tc.env["WEBPHONE_PAPERLESS__URL"] || cfg.Paperless.Token != "sekrit" {
					t.Errorf("paperless block: %+v", cfg.Paperless)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %v, want containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestValidateRejectsUnknownTimezone(t *testing.T) {
	cfg := defaults()
	cfg.Timezone = "Europe/Berlin"
	if err := validate(cfg); err != nil {
		t.Errorf("valid IANA zone must pass: %v", err)
	}
	cfg.Timezone = "Mars/Olympus_Mons"
	if err := validate(cfg); err == nil {
		t.Error("a typo'd zone name must fail validation, not silently render UTC")
	}
}

func TestValidateRejectsNegativeRetentionDays(t *testing.T) {
	cfg := defaults()
	cfg.RetentionDays = -1
	err := validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "config.retention_days") {
		t.Errorf("negative retention_days: error %v, want a rejection carrying code config.retention_days", err)
	}
	for _, days := range []int{0, 30} {
		cfg := defaults()
		cfg.RetentionDays = days
		if err := validate(cfg); err != nil {
			t.Errorf("retention_days=%d must validate: %v", days, err)
		}
	}
}

func TestTurnRESTConfig(t *testing.T) {
	t.Run("default ttl is the 48h credential window", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.TURN.Secret != "" {
			t.Errorf("turn_rest.secret: got %q, want empty default", cfg.TURN.Secret)
		}
		if cfg.TURN.TTL != 48*time.Hour {
			t.Errorf("turn_rest.ttl: got %s, want the 48h default", cfg.TURN.TTL)
		}
	})

	t.Run("secret without a turn url is dead config", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{
			"ice_servers": [{"urls": ["stun:stun.example.org:3478"]}],
			"turn_rest": {"secret": "coturn-shared-secret"}
		}`))

		_, err := Load()
		if err == nil || !strings.Contains(err.Error(), "dead config") {
			t.Fatalf("error %v, want the dead-config rejection (a secret no TURN server ever sees)", err)
		}
	})

	t.Run("secret with a turn url loads and keeps the ttl default", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{
			"ice_servers": [{"urls": ["turn:turn.example.org:3478?transport=udp"]}],
			"turn_rest": {"secret": "coturn-shared-secret"}
		}`))

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.TURN.Secret != "coturn-shared-secret" {
			t.Errorf("turn_rest.secret: got %q", cfg.TURN.Secret)
		}
		if cfg.TURN.TTL != 48*time.Hour {
			t.Errorf("turn_rest.ttl: got %s, want the 48h default", cfg.TURN.TTL)
		}
	})

	t.Run("non-positive ttl with a secret is rejected", func(t *testing.T) {
		scrubEnv(t)
		t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{
			"ice_servers": [{"urls": ["turn:turn.example.org:3478"]}],
			"turn_rest": {"secret": "s", "ttl": "0s"}
		}`))

		_, err := Load()
		if err == nil || !strings.Contains(err.Error(), "turn_rest.ttl must be positive") {
			t.Fatalf("error %v, want the ttl rejection", err)
		}
	})
}

// TestLoadDashboardConfig pins the dashboard surface's config round
// trip: disabled by default (the zero value), enabled + titled via
// WEBPHONE_DASHBOARD__* nesting.
func TestLoadDashboardConfig(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dashboard.Enable {
		t.Error("dashboard.enable must default to false (opt-in operator surface)")
	}

	t.Setenv("WEBPHONE_DASHBOARD__ENABLE", "true")
	t.Setenv("WEBPHONE_DASHBOARD__TITLE", "pbx webphone")

	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Dashboard.Enable {
		t.Error("dashboard.enable: got false, want true")
	}
	if cfg.Dashboard.Title != "pbx webphone" {
		t.Errorf("dashboard.title: got %q", cfg.Dashboard.Title)
	}
}

// TestLoadFaxCapability pins the deployment's fax declaration: UNSET
// keeps both directions on (the zero-config product must stay complete),
// an env switch turns one direction off without touching the other, and
// the config file can declare both off. This is the seam the Fax tab
// reads; a regression here silently re-offers a send form that cannot
// work.
func TestLoadFaxCapability(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Fax.SendEnabled() || !cfg.Fax.ReceiveEnabled() {
		t.Fatalf("unset fax flags must default to both directions on, got send=%v receive=%v", cfg.Fax.SendEnabled(), cfg.Fax.ReceiveEnabled())
	}
	if !cfg.Fax.AnyEnabled() {
		t.Error("any-enabled must report true when both directions are on")
	}

	t.Setenv("WEBPHONE_FAX__SEND", "false")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Fax.SendEnabled() {
		t.Error("fax.send=false must disable outbound fax")
	}
	if !cfg.Fax.ReceiveEnabled() {
		t.Error("fax.send=false must not disable inbound fax")
	}

	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"fax":{"send":false,"receive":false}}`))
	_ = os.Unsetenv("WEBPHONE_FAX__SEND")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Fax.AnyEnabled() {
		t.Errorf("a file declaring both directions off must disable every lane, got send=%v receive=%v", cfg.Fax.SendEnabled(), cfg.Fax.ReceiveEnabled())
	}
}

func TestASRProviderVocabularyIsClosed(t *testing.T) {
	for _, valid := range []ASRProvider{"", ASRProviderOpenAI, ASRProviderGoogle, ASRProviderWhisperCPP} {
		if !valid.Valid() {
			t.Errorf("ASRProvider %q must be valid (the zero value IS the openai default)", string(valid))
		}
	}
	for _, raw := range []string{"openai-compatible", "whisper", "OpenAI", "google-v2"} {
		p := ASRProvider(raw)
		if p.Valid() {
			t.Errorf("ASRProvider %q must be rejected — the vocabulary is closed", raw)
		}
	}
}

// TestLensURLValidation pins the lens deep-link base's fail-closed
// shapes: the browser-facing origin must be absolute http(s) without
// credentials, and a loopback host refuses the boot (the link opens in
// the operator's browser — the stack's loopback lensUrl is dead by
// construction here).
func TestLensURLValidation(t *testing.T) {
	valid := []string{
		"",
		"https://lens.example",
		"http://lens.internal.example:8080/",
	}
	for _, raw := range valid {
		var cfg Config
		cfg.Lens.URL = raw
		if err := validateLens(cfg.Lens); err != nil {
			t.Errorf("lens.url %q must validate: %v", raw, err)
		}
	}
	invalid := map[string]string{
		"lens.example":             "not an absolute URL",
		"ftp://lens.example":       "non-http scheme",
		"https://u:p@lens.example": "credentials",
		"http://localhost":         "loopback host",
		"http://127.0.0.1":         "loopback IP",
	}
	for raw, why := range invalid {
		var cfg Config
		cfg.Lens.URL = raw
		err := validateLens(cfg.Lens)
		if err == nil {
			t.Errorf("lens.url %q must be rejected (%s)", raw, why)
		}
	}
}
