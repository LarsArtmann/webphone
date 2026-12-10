package arch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// AGENTS.md is read by every session before it touches the repo, so its
// size is a correctness property: at 155 KB with one line of 9.6 KB
// sessions skimmed it and repeated the very classes it forbids (the
// 2026-12-07 halving plan's fact F8). Both ceilings are a ratchet: the carve passes
// lower them, and raising one needs its evidence in the same commit.

const (
	agentsMdPath = "AGENTS.md"

	// maxAgentsMdBytes pins the 2026-12-08 measurement (155,019) plus
	// headroom for a few new rules, so the carve passes ratchet it DOWN.
	maxAgentsMdBytes = 160_000

	// maxAgentsMdLineBytes pins the longest line of the same measurement
	// (9,655): a paragraph nobody can scan on one screen is evidence
	// waiting to be moved out.
	maxAgentsMdLineBytes = 9_700
)

func TestAgentsMdStaysReadable(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(moduleRoot(t), agentsMdPath))
	if err != nil {
		t.Fatalf("read %s: %v", agentsMdPath, err)
	}
	if len(data) > maxAgentsMdBytes {
		t.Errorf("%s is %d bytes, the ceiling is %d: move evidence out (docs/evidence/, docs/lessons.md) and prove the move with scripts/agents-md-carve-check.sh",
			agentsMdPath, len(data), maxAgentsMdBytes)
	}
	for number, line := range strings.Split(string(data), "\n") {
		if length := len(line); length > maxAgentsMdLineBytes {
			t.Errorf("%s line %d is %d bytes long, the ceiling is %d: move the evidence out of that paragraph",
				agentsMdPath, number+1, length, maxAgentsMdLineBytes)
		}
	}
}
