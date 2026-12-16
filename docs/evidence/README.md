# docs/evidence

Verbatim evidence moved out of `AGENTS.md` by carve passes. `AGENTS.md`
keeps the rule; the paragraph's history lands here unchanged, and each
file names the place it came from and the paragraph's one home.

Prove a carve before committing it (every token of the old file must
survive in `AGENTS.md` plus these files):

```console
scripts/agents-md-carve-check.sh <old-revision> --evidence docs/evidence
```

The ceiling that forces a carve is `TestAgentsMdStaysReadable`
(`internal/arch/agentsmd_size_test.go`).
