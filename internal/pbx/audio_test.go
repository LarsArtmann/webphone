package pbx

import (
	"path/filepath"
	"testing"

	"github.com/larsartmann/go-error-family"
	errorfamilytest "github.com/larsartmann/go-error-family/errorfamilytest"
)

func TestResolveAudioPathStaysInsideTheRoot(t *testing.T) {
	const root = "/ro/freeswitch"
	const storage = FreeSWITCHRoot + "/storage/voicemail/default/pbx.test/1000/msg.wav"
	cases := []struct {
		name    string
		stored  string
		fsRoot  string
		want    string
		refused bool
	}{
		{name: "inside the root", stored: storage, fsRoot: root, want: root + "/storage/voicemail/default/pbx.test/1000/msg.wav"},
		{name: "the same tree FreeSWITCH uses", stored: storage, fsRoot: FreeSWITCHRoot, want: storage},
		{name: "a traversal that stays inside", stored: FreeSWITCHRoot + "/storage/../storage/a.wav", fsRoot: root, want: root + "/storage/a.wav"},
		{name: "a sibling that shares the root prefix", stored: FreeSWITCHRoot + "-other/x.wav", fsRoot: root, refused: true},
		{name: "a path outside the FreeSWITCH root", stored: "/etc/passwd", fsRoot: root, refused: true},
		{name: "a traversal that escapes", stored: FreeSWITCHRoot + "/../../etc/passwd", fsRoot: root, refused: true},
		{name: "the root itself passes the boundary check", stored: FreeSWITCHRoot, fsRoot: root, want: root},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveAudioPath(tc.stored, tc.fsRoot)
			if !tc.refused {
				if err != nil || got != filepath.Clean(tc.want) {
					t.Fatalf("got %q, %v; want %q", got, err, tc.want)
				}
				return
			}
			if err == nil || got != "" {
				t.Fatalf("got %q, %v; want a refusal", got, err)
			}
			errorfamilytest.AssertFamily(t, err, errorfamily.Rejection)
			errorfamilytest.AssertCode(t, err, "pbx.audio.path")
		})
	}
}
