package pbx

import (
	"path/filepath"
	"strings"

	"github.com/larsartmann/go-error-family"
)

// FreeSWITCHRoot is the root under which FreeSWITCH itself stores its
// files: the prefix the voicemail database writes into every file_path.
// phone_api.fs_root names the same tree as this process reads it.
const FreeSWITCHRoot = "/var/lib/freeswitch"

// resolveAudioPath maps FreeSWITCH's own view of a recording path to the
// path this process reads. The root prefix is replaced once and the
// result must stay inside the root, behind a path-separator boundary
// (a sibling such as /root-other fails): a stored path that leads
// anywhere else is refused.
func resolveAudioPath(stored, fsRoot string) (string, error) {
	root := filepath.Clean(fsRoot)
	local := filepath.Clean(strings.Replace(stored, FreeSWITCHRoot, root, 1))
	separator := string(filepath.Separator)
	if local != root && !strings.HasPrefix(local, root+separator) {
		return "", errorfamily.NewRejection("pbx.audio.path", "the voicemail recording path escapes the FreeSWITCH root")
	}
	return local, nil
}
