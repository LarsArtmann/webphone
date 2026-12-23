# AGENTS.md carve evidence: the 2026-12-17 dedup-extraction train's additions

**What this is.** Text moved VERBATIM out of `AGENTS.md` on 2026-12-17,
when the file crossed its 160 000-byte readability ceiling
(`TestAgentsMdStaysReadable`) for the second time the same day: the
audio-quality train's carve (the sibling evidence file) had left 46
bytes of headroom at `9caf7585`, and the extraction train's two
AGENTS edits — the erraudit product-list correction and the nine
one-homes the extraction train added to the helpers list — crossed it.
Nothing below was reworded; each moved passage stands in a fenced code
block, because the moved text is dense with adjacent inline code spans
and dprint's paragraph reflow eats the spaces around them (the rule-F
damage class — the sibling file's moved text carries no code spans and
so needed no such fence). The no-loss proof is
`scripts/agents-md-carve-check.sh 2cdb2511 --evidence docs/evidence`
(2cdb2511 is the pre-carve revision). Each section names the rule that
stayed behind and the paragraph's one home.

## The errwrap.Join retirement details (the erraudit bullet)

Rule that stayed: the boot/app AGGREGATES ride `errwrap.Join`, the
family-neutral join's one home (`ShutdownError`/`bootJoinError`
retired 2026-12-17).

Moved verbatim (the retired parenthetical's tail):

```
(`ShutdownError`/`bootJoinError` retired 2026-12-17: the boot side at `448cb328`, the app side's `App.Shutdown` returns the Join product)
```

One home of the fact: the CHANGELOG's 2026-12-17 entry plus
`docs/lessons.md`'s erraudit family-adoption train section.

## The NOLINT DECAY measurement (the erraudit bullet)

Rule that stayed: NOLINT DECAY — typed constructors suppress NOTHING
once the helper returns a specific type; run `erraudit nolint-audit`
after any error-path refactor.

Moved verbatim (the measurement the rule was earned with):

```
(same day, 41 of 109 directives stale within hours)
```

One home of the fact: `docs/lessons.md` (the story the AGENTS line
already pointed at).

## The same-package typed-constructor worked example (the erraudit bullet)

Rule that stayed: same-package typed constructors keep flagged
functions clean.

Moved verbatim (the worked example and its cost rationale):

```
(`authwiring.wrapf` is the moved `app.wrapf`: same-package, family-neutral, same accepted class); changing signatures instead would have forced fax.Store/FaxGateway/fax.Archiver rewrites + fakes.
```

One home of the fact: the 2026-10-27 error-surface train's own record
(the `authwiring.wrapf` move is in `git show` history and the lessons
file).

## The helpers-list addition's parenthetical (the one-home-helpers bullet)

The rule that stayed: the helpers list itself — its preamble already
carries the contract ("each with its own micro-test"), so the
addition's parenthetical was redundant framing and compacted to the
train date.

Moved verbatim (the addition, as it stood at 2cdb2511):

```
, and the 2026-12-17 extraction train's one-homes (each with its contract test):
```
