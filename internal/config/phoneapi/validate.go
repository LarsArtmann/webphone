package phoneapi

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/larsartmann/go-error-family"
)

// Validate fails closed on half a phone_api block: the native
// FreeSWITCH sources (event socket, voicemail DB, CDR CSV) are one unit,
// and a missing path would boot a seam whose first request is a runtime
// error. Every missing or invalid key lands in ONE verdict: collecting
// them spares the operator a fix-one-reboot-see-next round trip. Load
// has already filled the defaulted keys, so those keys can only fail on
// an explicitly invalid value.
func Validate(p Config) error {
	if !p.AnySet() {
		return nil
	}

	var problems []string

	for _, required := range []struct {
		key   string
		value string
	}{
		{"esl_password_file", p.ESLPasswordFile},
		{"domain", p.Domain},
		{"voicemail_db", p.VoicemailDB},
		{"cdr_file", p.CDRFile},
	} {
		if required.value == "" {
			problems = append(problems, "phone_api."+required.key+" is empty")
		}
	}
	if p.ESLPort < 1 || p.ESLPort > 65535 {
		problems = append(problems, fmt.Sprintf("phone_api.esl_port %d is outside 1..65535", p.ESLPort))
	}
	if !filepath.IsAbs(p.FSRoot) {
		problems = append(problems, fmt.Sprintf("phone_api.fs_root %q is not an absolute path (e.g. /var/lib/freeswitch)", p.FSRoot))
	}
	if !strings.HasPrefix(p.RecordingURLPrefix, "/") {
		problems = append(problems, fmt.Sprintf("phone_api.recording_url_prefix %q does not start with /", p.RecordingURLPrefix))
	}
	if len(problems) == 0 {
		return nil
	}

	return errorfamily.Newf(errorfamily.Rejection, "config.phone_api",
		"phone_api is half-configured (%s): set every phone_api key or remove the whole block (env form WEBPHONE_PHONE_API__ESL_PASSWORD_FILE, double underscore nests the section, single underscores inside a key stay literal)",
		strings.Join(problems, "; "))
}
