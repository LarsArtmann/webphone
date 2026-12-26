package config

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-error-family"
	errorfamilytest "github.com/larsartmann/go-error-family/errorfamilytest"
	"github.com/larsartmann/webphone/internal/config/phoneapi"
)

// The phone_api block's pins: it is all-or-nothing (absent = the zero
// value, the phone API then answers 503; any key set = every required
// key must hold), the stock FreeSWITCH defaults land only on a touched
// block, a half configuration fails the boot with ONE verdict naming
// every gap, and the retired proxy upstream (phone_api_url) fails the
// boot naming its replacement instead of being ignored.

// completePhoneAPIEnv returns the four required phone_api keys as env
// vars (the __ nesting form), leaving every defaulted key unset so the
// defaults observable in the assertions are the ones Load fills.
func completePhoneAPIEnv() map[string]string {
	return map[string]string{
		"WEBPHONE_PHONE_API__ESL_PASSWORD_FILE": "/run/secrets/fs-esl",
		"WEBPHONE_PHONE_API__DOMAIN":            "pbx.example.org",
		"WEBPHONE_PHONE_API__VOICEMAIL_DB":      "/var/lib/freeswitch/db/voicemail_default.db",
		"WEBPHONE_PHONE_API__CDR_FILE":          "/var/log/freeswitch/cdr-csv/Master.csv",
	}
}

func setPhoneAPIEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestPhoneAPIAbsentStaysOff(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PhoneAPI != (phoneapi.Config{}) {
		t.Errorf("absent phone_api block must stay the zero value, got %+v", cfg.PhoneAPI)
	}
	if cfg.PhoneAPI.Configured() {
		t.Error("absent phone_api block must not count as configured")
	}
}

func TestPhoneAPICompleteFromJSONFile(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{
		"phone_api": {
			"esl_host": "10.0.0.7",
			"esl_port": 8022,
			"esl_password_file": "/run/secrets/fs-esl",
			"domain": "pbx.example.org",
			"voicemail_db": "/var/lib/freeswitch/db/voicemail_default.db",
			"cdr_file": "/var/log/freeswitch/cdr-csv/Master.csv",
			"fs_root": "/var/lib/freeswitch",
			"recordings_dir": "/var/lib/freeswitch/recordings/archive",
			"recording_url_prefix": "/recordings/archive/"
		}
	}`))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	phone := cfg.PhoneAPI
	if phone.ESLHost != "10.0.0.7" {
		t.Errorf("esl_host: got %q", phone.ESLHost)
	}
	if phone.ESLPort != 8022 {
		t.Errorf("esl_port: got %d", phone.ESLPort)
	}
	if phone.ESLPasswordFile != "/run/secrets/fs-esl" {
		t.Errorf("esl_password_file: got %q", phone.ESLPasswordFile)
	}
	if phone.Domain != "pbx.example.org" {
		t.Errorf("domain: got %q", phone.Domain)
	}
	if phone.VoicemailDB != "/var/lib/freeswitch/db/voicemail_default.db" {
		t.Errorf("voicemail_db: got %q", phone.VoicemailDB)
	}
	if phone.CDRFile != "/var/log/freeswitch/cdr-csv/Master.csv" {
		t.Errorf("cdr_file: got %q", phone.CDRFile)
	}
	if phone.FSRoot != "/var/lib/freeswitch" {
		t.Errorf("fs_root: got %q", phone.FSRoot)
	}
	if phone.RecordingsDir != "/var/lib/freeswitch/recordings/archive" {
		t.Errorf("recordings_dir: got %q", phone.RecordingsDir)
	}
	if phone.RecordingURLPrefix != "/recordings/archive/" {
		t.Errorf("recording_url_prefix: got %q", phone.RecordingURLPrefix)
	}
	if !phone.Configured() {
		t.Error("the complete block must count as configured")
	}
	if phone.ESLAddress() != "10.0.0.7:8022" {
		t.Errorf("ESLAddress: got %q, want 10.0.0.7:8022", phone.ESLAddress())
	}
}

func TestPhoneAPIDefaultsFillTheStockLayout(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{
		"phone_api": {
			"esl_password_file": "/run/secrets/fs-esl",
			"domain": "pbx.example.org",
			"voicemail_db": "/var/lib/freeswitch/db/voicemail_default.db",
			"cdr_file": "/var/log/freeswitch/cdr-csv/Master.csv"
		}
	}`))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	phone := cfg.PhoneAPI
	if phone.ESLHost != "127.0.0.1" {
		t.Errorf("esl_host default: got %q", phone.ESLHost)
	}
	if phone.ESLPort != 8021 {
		t.Errorf("esl_port default: got %d", phone.ESLPort)
	}
	if phone.FSRoot != "/var/lib/freeswitch" {
		t.Errorf("fs_root default: got %q", phone.FSRoot)
	}
	if phone.RecordingURLPrefix != "/recordings/" {
		t.Errorf("recording_url_prefix default: got %q", phone.RecordingURLPrefix)
	}
	if phone.RecordingsDir != "" {
		t.Errorf("recordings_dir has no default, got %q", phone.RecordingsDir)
	}
	if got, want := phone.ESLAddress(), "127.0.0.1:8021"; got != want {
		t.Errorf("ESLAddress: got %q, want %q", got, want)
	}
	if !phone.Configured() {
		t.Error("required keys plus defaults must count as configured")
	}
}

func TestPhoneAPICompleteFromEnv(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
	setPhoneAPIEnv(t, completePhoneAPIEnv())

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	phone := cfg.PhoneAPI
	if phone.ESLPasswordFile != "/run/secrets/fs-esl" || phone.Domain != "pbx.example.org" {
		t.Errorf("env-decoded required keys: %+v", phone)
	}
	if phone.VoicemailDB != "/var/lib/freeswitch/db/voicemail_default.db" || phone.CDRFile != "/var/log/freeswitch/cdr-csv/Master.csv" {
		t.Errorf("env-decoded paths: %+v", phone)
	}
	if got, want := phone.ESLAddress(), "127.0.0.1:8021"; got != want {
		t.Errorf("ESLAddress: got %q, want %q (defaults must land on an env-only block too)", got, want)
	}
	if !phone.Configured() {
		t.Error("the env-complete block must count as configured")
	}
}

func TestPhoneAPIPartialBlockFailsClosedNamingEveryGap(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
	// One lone key turns the block on; everything else must then be
	// demanded in the same verdict, not on later boots.
	t.Setenv("WEBPHONE_PHONE_API__ESL_HOST", "127.0.0.1")

	_, err := Load()
	if err == nil {
		t.Fatal("half a phone_api block: want error")
	}
	for _, missing := range []string{"esl_password_file", "domain", "voicemail_db", "cdr_file"} {
		if !strings.Contains(err.Error(), "phone_api."+missing) {
			t.Errorf("the verdict must name phone_api.%s: %v", missing, err)
		}
	}
	if strings.Contains(err.Error(), "phone_api.esl_port") {
		t.Errorf("the defaulted esl_port must not be reported missing: %v", err)
	}

	// ONE verdict, not a chain: the wrapped cause is a single
	// family-classified error whose own message carries every gap.
	verdict, ok := errors.AsType[*errorfamily.Error](err)
	if !ok {
		t.Fatalf("want one family-classified verdict, got %T", err)
	}
	if verdict.Cause() != nil {
		t.Errorf("the verdict must be a single error, not a wrap chain: %v", verdict)
	}
	for _, missing := range []string{"esl_password_file", "domain", "voicemail_db", "cdr_file"} {
		if !strings.Contains(verdict.Message(), "phone_api."+missing) {
			t.Errorf("the verdict message must name phone_api.%s: %v", missing, verdict.Message())
		}
	}
	errorfamilytest.AssertFamily(t, err, errorfamily.Rejection)
	errorfamilytest.AssertCode(t, err, "config.phone_api")
}

func TestPhoneAPIRejectsInvalidValues(t *testing.T) {
	// Every case rides the complete block so the named keys are the only
	// problems left in the verdict.
	cases := []struct {
		name     string
		env      map[string]string
		wantKeys []string
	}{
		{
			name:     "port above 65535",
			env:      map[string]string{"WEBPHONE_PHONE_API__ESL_PORT": "70000"},
			wantKeys: []string{"phone_api.esl_port"},
		},
		{
			name:     "negative port",
			env:      map[string]string{"WEBPHONE_PHONE_API__ESL_PORT": "-5"},
			wantKeys: []string{"phone_api.esl_port"},
		},
		{
			name:     "relative fs_root",
			env:      map[string]string{"WEBPHONE_PHONE_API__FS_ROOT": "var/lib/freeswitch"},
			wantKeys: []string{"phone_api.fs_root"},
		},
		{
			name:     "recording prefix without the leading slash",
			env:      map[string]string{"WEBPHONE_PHONE_API__RECORDING_URL_PREFIX": "recordings/"},
			wantKeys: []string{"phone_api.recording_url_prefix"},
		},
		{
			name: "several invalid values in one verdict",
			env: map[string]string{
				"WEBPHONE_PHONE_API__FS_ROOT":              "freeswitch",
				"WEBPHONE_PHONE_API__RECORDING_URL_PREFIX": "recordings/",
			},
			wantKeys: []string{"phone_api.fs_root", "phone_api.recording_url_prefix"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scrubEnv(t)
			t.Setenv("WEBPHONE_CONFIG", absentConfigFile(t))
			setPhoneAPIEnv(t, completePhoneAPIEnv())
			setPhoneAPIEnv(t, tc.env)

			_, err := Load()
			if err == nil {
				t.Fatal("invalid phone_api value: want error")
			}
			for _, wantKey := range tc.wantKeys {
				if !strings.Contains(err.Error(), wantKey) {
					t.Errorf("the verdict must name %s: %v", wantKey, err)
				}
			}
			errorfamilytest.AssertCode(t, err, "config.phone_api")
		})
	}
}

func TestPhoneAPIURLIsRetiredAtBoot(t *testing.T) {
	for name, set := range map[string]func(t *testing.T){
		"config file": func(t *testing.T) {
			t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"phone_api_url": "https://pbx.example.com"}`))
		},
		"environment": func(t *testing.T) {
			t.Setenv("WEBPHONE_PHONE_API_URL", "https://pbx.example.com")
		},
	} {
		t.Run(name, func(t *testing.T) {
			scrubEnv(t)
			set(t)

			_, err := Load()
			if err == nil {
				t.Fatal("the retired phone_api_url must fail the boot, not be ignored")
			}
			errorfamilytest.AssertCode(t, err, "config.phone_api_url")
			verdict := err.Error()
			for _, needle := range []string{"phone_api_url is retired", "WEBPHONE_PHONE_API_URL", "esl_password_file"} {
				if !strings.Contains(verdict, needle) {
					t.Errorf("the verdict must name %q: %v", needle, err)
				}
			}
		})
	}
}
