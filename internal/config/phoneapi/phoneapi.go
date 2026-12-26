// Package phoneapi holds the config of the webphone's native phone API:
// the block that tells it where FreeSWITCH's event socket, voicemail
// database and CDR file live. It is a types subpackage of internal/config
// so the one-struct loader stays under its size ceiling.
package phoneapi

import (
	"net"
	"strconv"
)

// Config configures the native phone-API seam over FreeSWITCH (voicemail,
// the owner's call history, the login password proof): the event socket
// answers the commands, the stack's voicemail DB answers the mailbox lists
// and the CDR CSV answers the call history. The block is ALL-OR-NOTHING:
// with no phone_api key set anywhere it stays the zero value and every
// phone route answers 503; with any key set, the loader fills the stock
// FreeSWITCH defaults and validation demands every required key in one
// verdict naming each gap. It replaced the phone_api_url proxy (the
// stack's Python phone API) on 2026-12-19; a set phone_api_url fails the
// boot.
type Config struct {
	// ESLHost is the FreeSWITCH event socket host (env
	// WEBPHONE_PHONE_API__ESL_HOST or config phone_api.esl_host).
	ESLHost string `json:"esl_host" koanf:"esl_host"`
	// ESLPort is the event socket port (FreeSWITCH's stock 8021).
	ESLPort int `json:"esl_port" koanf:"esl_port"`
	// ESLPasswordFile is the runtime file holding the event socket
	// password (single line). The socket refuses unauthenticated
	// commands, so the seam cannot boot without it.
	ESLPasswordFile string `json:"esl_password_file" koanf:"esl_password_file"`
	// Domain is the FreeSWITCH directory domain the mailboxes and users
	// live in; every voicemail and history lookup keys on it.
	Domain string `json:"domain" koanf:"domain"`
	// VoicemailDB is the path of FreeSWITCH's voicemail_default.db, bound
	// read-only: the stack keeps owning its own data.
	VoicemailDB string `json:"voicemail_db" koanf:"voicemail_db"`
	// CDRFile is the path of the CDR CSV (FreeSWITCH's Master.csv) the
	// call history rows read.
	CDRFile string `json:"cdr_file" koanf:"cdr_file"`
	// FSRoot is the path prefix the voicemail DB stores in file_path:
	// FreeSWITCH's own view of the filesystem, which the recording
	// resolution translates into served paths. Must be absolute.
	FSRoot string `json:"fs_root" koanf:"fs_root"`
	// RecordingsDir is the OPTIONAL directory of call recordings: set,
	// history rows whose WAV exists in it carry a recording link; empty,
	// no row does.
	RecordingsDir string `json:"recordings_dir,omitempty" koanf:"recordings_dir"`
	// RecordingURLPrefix is the URL prefix recording links carry. Only
	// meaningful with RecordingsDir; must start with /.
	RecordingURLPrefix string `json:"recording_url_prefix" koanf:"recording_url_prefix"`
}

// Configured reports whether the native phone API can boot: every required
// key is non-empty. The loader fills the defaulted keys whenever any
// phone_api key is set, so on a loaded config this equals "the block is
// on"; the zero value (block absent) is never configured.
func (p Config) Configured() bool {
	return p.ESLPasswordFile != "" && p.Domain != "" && p.VoicemailDB != "" && p.CDRFile != ""
}

// ESLAddress renders the event socket host:port the way net.Dial takes it
// (an IPv6 host gets the brackets JoinHostPort adds).
func (p Config) ESLAddress() string {
	return net.JoinHostPort(p.ESLHost, strconv.Itoa(p.ESLPort))
}

// AnySet reports whether the operator touched the block at all: any non-zero
// field counts. It is the all-or-nothing trigger: defaults apply and
// validation fires only when at least one phone_api key arrived from the
// file or the environment, so a fully absent block keeps the zero value
// (the phone API off) byte-for-byte.
func (p Config) AnySet() bool {
	return p.ESLHost != "" || p.ESLPort != 0 || p.ESLPasswordFile != "" || p.Domain != "" ||
		p.VoicemailDB != "" || p.CDRFile != "" || p.FSRoot != "" ||
		p.RecordingsDir != "" || p.RecordingURLPrefix != ""
}

// WithDefaults fills the block's defaulted keys: the operator declares only
// what differs from FreeSWITCH's stock layout. The loader calls it only
// when AnySet is true, so the defaults never leak into an absent block and
// turn the seam on by themselves.
func WithDefaults(p Config) Config {
	if p.ESLHost == "" {
		p.ESLHost = "127.0.0.1"
	}
	if p.ESLPort == 0 {
		p.ESLPort = 8021
	}
	if p.FSRoot == "" {
		p.FSRoot = "/var/lib/freeswitch"
	}
	if p.RecordingURLPrefix == "" {
		p.RecordingURLPrefix = "/recordings/"
	}
	return p
}
