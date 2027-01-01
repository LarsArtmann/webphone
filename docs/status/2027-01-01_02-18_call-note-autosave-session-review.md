# Call-note autosave on page exit — session status and self-review

> **Scope, as of 2027-01-01 02:18 CET (UTC+01:00):** Session work only. Verified two failing-then-passing autosave regressions, the 482-test JS suite, strict JS type checking, targeted Go note and asset checks, and native `pagehide` delivery with a headless Chromium navigation probe. Did not run a real WebPhone persistence journey, the full Go suite, or a fresh full BuildFlow run after the fix. CI, deployment, other browsers, and unrelated work were not inspected. Snapshot HEAD: `72d201bd`.

**Bottom line:** Both editors now initiate a keepalive save for pending edits when the browser fires `pagehide` and no save is in flight. That closes the specific regression. It does not guarantee persistence through a network failure, browser termination, or navigation during an older write. The original baseline quality run was red; this report does not certify the repository as green.

## a) Fully done

| Work                                                            | Evidence                                                                                                                                                                                                                                                                      |
| --------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Reproduced the broken History and post-call save-on-exit paths. | Switched the test harness from document dispatch to `dispatchWindow`. Before the listener fix, History sent zero of one expected writes, and the post-call test saw only the prior write instead of both.                                                                     |
| Corrected the event subscription in both production paths.      | `shell.js` and `island/app/postcall.js` now listen on `window`; the corresponding specs assert that the pending write uses `keepalive`. The daemon recorded the four changed files in `6f5aefd1`.                                                                             |
| Independently established where browsers deliver the event.     | A real iframe navigation in headless Chromium reported `pending:window`; there was no notification from the document listener. This isolated probe tested browser semantics, not WebPhone persistence.                                                                        |
| Passed focused verification after the fix.                      | `node --test --test-force-exit internal/web/assets/island-tests/*.test.mjs`: 482 passed, zero failed. `nix develop -c tsc -p . --noEmit`: exit 0. Targeted Go note/API, served-page and asset tests: exit 0. JS formatting reported no changes; diff whitespace check passed. |
| Recorded the user-visible fix and the test-harness lesson.      | Changelog recorded in `7815e96b`; project guidance in snapshot HEAD `72d201bd`. `TestAgentsMdStaysReadable` passed after shortening the guidance. No manual commit or push was performed.                                                                                     |

## b) Partially done

| Workstream                 | Proven                                                                                                                     | Gap and effort                                                                                                                                                                                                                             |
| -------------------------- | -------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Browser verification       | Chromium fires on `window`; Node specs exercise the application handlers.                                                  | The two proofs are separate. A real WebPhone browser journey that edits, navigates, then reads the saved note has not been run. **M**                                                                                                      |
| Rapid-exit reliability     | An idle editor can initiate a keepalive PUT before debounce.                                                               | Both flush paths skip an in-flight save. I did not establish whether an edit newer than an in-flight PUT survives navigation; completion callbacks alone are not evidence of delivery after teardown. **M** to reproduce and characterize. |
| Repository quality posture | Baseline BuildFlow returned exit 69 on four error-level findings: two docs-gates, one frame-gate, one go-structure-linter. | I did not capture the individual findings in durable evidence or compare a fresh post-fix run. History did not recover the current finding details. **S–M** to recapture and attribute; remediation effort unknown.                        |

## c) Not started

- A checked-in workflow test that uses actual navigation and reads the persisted body back from WebPhone. The session stopped at an isolated Chromium probe and handler-level regressions. High priority.
- Real-browser tests for slow writes, rapid successive edits, failed writes at exit, and back/forward restoration. No fix is claimed for any of those scenarios. High priority for the in-flight case; use the other cases to define scope.
- Durable draft recovery or replay. It would change the retention and privacy contract for call notes and was not needed for this fix. Decision-gated.
- Remote CI or deployment verification and cross-browser certification. Out of scope; no claim that users are running the fix.

## d) Totally fucked up

1. **The green tests were certifying an event browsers do not deliver that way.** Both editor implementations and both tests agreed on the wrong target. That is a false positive, not missing coverage in the abstract. A user leaving before debounce could lose the last edit without feedback. Fixed for normal page exit with no in-flight write.
2. **The session’s broad quality run created avoidable working-tree churn.** Seventeen generated templ files changed during the baseline run. Regenerating with the pinned compiler cleared the drift, and no generated files were included in the fix. I should have isolated the run or checked its write behavior first; the exact substep responsible was not established.
3. **I lost the detailed BuildFlow evidence.** The log went under `/tmp`. The job report retained counts and categories, but the file was no longer available when I tried to extract the individual findings. That prevented precise attribution; the final handoff was right to say the gate was not green, but it should also have said the finding details were missing.
4. **I initially broke the project guidance size gate.** The first addition took `AGENTS.md` to 160,088 bytes against a 160,000-byte ceiling. I fixed it by tightening the existing entry and reran the actual test. Checking remaining headroom before editing would have avoided the red intermediate state.
5. **My first summary overstated the reach of the fix.** “Fixed silent note loss when leaving” should have been qualified: the fix restores the missing flush; it does not ensure the server commits the newest edit under every exit condition. I also cannot establish which previous agent saw or missed the bug; the code and tests establish that it escaped coverage.

## e) What we should improve

- **Test the user's outcome, not just the callback.** Keep the two fast regression tests. Add one real-navigation check that reads the exact new note body after leaving; a listener registration, a fetch invocation, and persistence are three different claims.
- **Expose pending work explicitly before considering an abstraction.** The important states are the acknowledged body, the body currently in flight, and the latest draft. Exercise the transitions in both editors first. The two paths repeated the same lifecycle assumption, but this session did not establish that sharing an implementation is worth crossing the shell/island boundary. Their save controls and lifecycle differ. A contract test is the cheaper common seam.
- **Keep the fix small.** No new service, library, schema, or public API was needed; nothing useful was removed. The ghost capability was the unreachable exit handler, not a missing feature. Preserve serialized writes and never send a parallel final PUT as a shortcut without proving old writes cannot overwrite it.
- **Make audit evidence survive the session.** Save the invocation, snapshot SHA, complete findings, and exit status under a durable cache path. Check which tracked files a gate changes. Report baseline results separately from post-change results and distinguish tooling diagnostics from product failures.

## f) Ranked next actions

These are follow-up candidates, not assignments or an authorization to change scope. Do the first three before committing to a reliability redesign.

| Rank | Action                                                                | Done when                                                                                                                                                     | Effort |
| ---- | --------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| 1    | Add a real History note exit journey to the existing browser harness. | Type a unique body, navigate before debounce using controlled timing, then read the exact body from the server. An old document listener makes the test fail. | M      |
| 2    | Cover the post-call editor in a real navigation journey.              | Drive the existing call-card fixture path, edit the card, leave, and verify persisted text for the same call.                                                 | M      |
| 3    | Reproduce an exit while an older note write is in flight.             | Hold the first PUT, type a newer body, navigate, and record which body the server eventually stores on each surface.                                          | M      |
| 4    | Recapture the four baseline findings in a durable log.                | Each has a rule, target, message, and verdict against a pinned revision; rerun the same gate on the exit fix before assigning blame.                          | S–M    |
| 5    | Verify tab navigation separately from page exit.                      | A real in-document tab swap does not discard a note pending debounce, or the test documents the exact failure. `pagehide` is not a substitute for this case.  | M      |
| 6    | Check navigation with back/forward restoration.                       | Returning to the document does not leave a stale saved indicator or misreport an outstanding edit.                                                            | S–M    |
| 7    | Prove stale writes cannot win before changing the in-flight path.     | With the deliberately delayed first write and newer input, the proposed behavior leaves the newest intended body persisted without uncontrolled retry.        | M      |
| 8    | Test the chosen failure policy for abrupt exit.                       | The team can distinguish best-effort sending from recovery; status and UI do not imply durability the browser cannot provide.                                 | M      |
| 9    | Reuse a behavioral contract across editors.                           | Tests pin draft coalescing, in-flight ordering, confirmation and failure on both surfaces without requiring a shared runtime module.                          | M      |
| 10   | Verify the shipped change once it is in authorized CI.                | Record the actual CI workflow verdict on the exact revision containing the fix. Do not infer it from local tests or deploy anything as part of this report.   | S      |

## g) Owner decision

**Should WebPhone keep call notes strictly best-effort on page exit, or may it retain unsaved drafts on the device so they can be recovered after abrupt close or offline navigation?** Local recovery changes where potentially sensitive call notes persist; that trade-off needs your decision. The browser regression tests and the in-flight reproduction do not depend on it.
