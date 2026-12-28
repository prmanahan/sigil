---
test_plan: lead-session-gh-token
status: active
author: Glitch
task: "#4741 in the maintainer's tracker"
supersedes: docs/plans/2026-11-25-lead-session-gh-token-test-plan.md
amended_by: docs/plans/2026-12-28-lead-session-gh-token-reuse-test-plan.md
plan: docs/plans/2026-12-24-lead-session-gh-token-plan.md (T16; read by T17, T19 and T21)
derived_from:
  - docs/specs/lead-session-gh-token.md (locked, blob 382c87ad35d522352b7ddbeab706991dd6c59ee5)
  - docs/intent/lead-session-gh-token-frame.md (blob c4f171a5bf313391396c46f80e3bb8c44af2dfff, as the spec pins it)
code_read: "the landed tests, shim/gh and shim/check-gh-shim, for the coverage map (section 4) and findings OB-2 and OB-11"
---

# Test plan: narrowed GitHub token for lead sessions' `gh` work, re-cut

## 1. Scope

- **Supersedes** `docs/plans/2026-11-25-lead-session-gh-token-test-plan.md`. That file stays in place, because landed tests cite it.
- **Writes no new edge test** (plan D25). The landed `TP-L`, `TP-S` and `TP-C` tests drive the three ways in.
- **Adds live scenarios** for the hook wiring, S7's command, the reading of the real binary, the login's removal and the run with nobody present.
- **Maps** every gate criterion of R-9, R-22, R-23 and R-28 to a landed test or to T17 (section 4).
- **Amended for the stored token** (R-16) by `docs/plans/2026-12-28-lead-session-gh-token-reuse-test-plan.md`: this plan stands except where its section 4 supersedes it.
- **Nothing was run** to write this plan. A "covered by" claim rests on reading the test body, not on a green run.

## 2. Identifiers

`R-n` is the spec's requirement. `FD-n`, `LT-n`, `KG-n`, `MC-1` keep the Frame's meaning. `T-n`, `D-n`, `MG-n` keep the build plan's.

A test's name or header comment carries its `TP-` id. No id changes meaning.

| Prefix | Area | State |
|---|---|---|
| `TP-L` | `sigil token --landing` | landed, L0 to L10 |
| `TP-S` | the `gh` shim | landed, S0 to S33 (`TP-S13` superseded) |
| `TP-C` | S7's command, gate | landed, C0 to C8 |
| `TP-W` | hook wiring, live (R-25, R-26) | new |
| `TP-K` | S7's command, live (R-28) | new |
| `TP-R` | reading of the real binary, live (R-45) | new |
| `TP-X` | removal of the login, live (R-49) | new |
| `TP-U` | run with nobody present, live (R-36) | new |

### 2.1 Landed ids and their meanings

| Id | Meaning |
|---|---|
| `TP-L0` | the built `sigil` exists and is executable, or the test fails |
| `TP-L1` | `token --landing o/r` reaches config load (control for L2 to L4) |
| `TP-L2`, `TP-L3`, `TP-L4` | `--landing=o/r`, `--landing a/b/c`, `-x` refused with usage |
| `TP-L5` | unknown owner refused before any key read |
| `TP-L6` | scheme check runs before routing |
| `TP-L7` | no terminal check on the landing form |
| `TP-L8`, `TP-L9` | skip-gated: matching grant prints the token only; widened grant is revoked |
| `TP-L10` | a single argument not beginning `-` still reaches the owner form |
| `TP-S0` | the tracked shim exists and is executable |
| `TP-S1` to `TP-S6` | classes `home`, `real-gh`, `real-gh` (itself), `no-repo`, `refused`, `mint-failed` |
| `TP-S7` to `TP-S9` | step order: real-gh before no-repo, no-repo before refused, home before real-gh |
| `TP-S10` to `TP-S14` | environment; argv and exit status; token leaves only by environment and into the stored file (`TP-S12`, amended); `TP-S13`, each call mints, **superseded** by `TP-S27`; repository never read from the call (`TP-S14`, amended) |
| `TP-S15` to `TP-S18` | record line for `minted`, `mint-failed`, `no-repo`, `refused` |
| `TP-S19`, `TP-S20` | record modes re-applied; unwritable record warns and continues |
| `TP-S21` to `TP-S24` | warning at the line; once a day; none below; uncreatable marker |
| `TP-S25`, `TP-S26` | class line precedes record line, on `refused` and on `mint-failed` (added by the build) |
| `TP-S27` to `TP-S33` | a second call reuses the stored token; an expired one is replaced; no fallback to it; one file per repository; a failed store; the `auth` refusal names the file; ten concurrent minting calls warn once (reuse plan, section 2) |
| `TP-C0` | the command exists and is executable |
| `TP-C1` to `TP-C5` | pass; `byte-compare`; `pin-canary`; `login-check`; `preconditions` |
| `TP-C6` | seeded leaking command makes the no-token scan fail (added by the build) |
| `TP-C7`, `TP-C8` | a stored token does not let the canary pass when nothing can mint; the command deletes it and the canary mints (reuse plan, section 2) |

## 3. Findings: what cannot be observed, or not as written

The lead accepted the handling of all fourteen rows. The "lead's answer" column binds T17, T19 and T21, and the scenarios below follow it. "What would fix it" records the underlying gap; the spec is unchanged.

| Id | Requirement | Why it gives no usable observation | What would fix it | Lead's answer |
|---|---|---|---|---|
| `OB-1` | R-28 cross-call record; also `LT-10`(1) under R-30 | The harness resets a Bash call's directory when a `cd` ends outside the session's working directories, and a dispatched agent's never carries [from the harness's Bash tool description; not measured on this work]. The `cd` into another clone is then lost. `check-gh-shim` exits 2. `LT-10`(1)'s separate-call form passes vacuously, since the call never left the throwaway clone | The runbook adds the other clone as a working directory of the session before the first call, and each later call prints its repository top level | The runbook adds the other clone as a session working directory before the first call, and each later call prints its repository top level (`TP-K3`). Without the printout the cross-call half is not recorded as passed. The reset is unmeasured in a lead session, so T21 records what it sees |
| `OB-2` | R-28, R-30 "first pin-canary output" | `shim/check-gh-shim` never prints the canary's output; on success it prints `check-gh-shim: pass` only | A record of the output: exit 0 (reachable only when the output was exactly the expected repository and one newline), a separate call, or both | Both count (`TP-K2`): exit 0 is the pass, and the separate, labelled call is R-30's recorded first output |
| `OB-3` | R-25 first-step probe; R-36 S4 "with no prompt" | A transcript does not show a prompt that a person approved. The counts 1 and 0 show "first Bash call, not denied", not "no prompt" | Count the result only for a session left untouched, attested by the maintainer with its time | The maintainer's timed statement that he left the session untouched is required (`TP-W8`, `TP-U3`) |
| `OB-4` | R-36 S4 and R-45 "exit status" | A successful Bash result carries no numeric status in the transcript [inferred, not checked]. Appending `; echo` to the merge changes the covered command form | Spec or runbook says a result not marked as an error is status 0 | `TP-U3`, `TP-R1` record "0 (no error marker)" and confirm the marker's behaviour on one known failing call |
| `OB-5` | R-25 non-zero-exit and unparseable-settings probes | By `LT-6` time the deployed user-level hook already writes the prepend. A scratch copy that writes the same line, run beside it, cannot be told apart, so the exit-0 control shows nothing | The scratch copy writes a distinct marker line, not the prepend | `TP-W3b`, `TP-W3d` use a marker |
| `OB-6` | R-25 harness-write probe | A permission grant may go to a project-local file [inferred]. The hook entry then survives vacuously | Count the probe only when the user-level file itself changed | `TP-W3e` |
| `OB-7` | R-25 env-file numbering base | With one deployed writer, one file name cannot separate the base from the position | A scratch source with two hooks, each writing a distinct marker | `TP-W3a` |
| `OB-8` | R-25, `LT-6` "that session's env file" | Neither spec nor Frame names where a session's env file is | The runbook records the location and how a file is tied to a session | `TP-W2` is inconclusive until the file is tied to the session |
| `OB-9` | R-49 web evidence | "No longer listed" is an absence with no control: nothing requires the entry to have been listed before | Read the page before the removal too | `TP-X1` adds that read. It is an addition to the spec, and it stays |
| `OB-10` | R-49 full pass, "a line beginning `Revoked GitHub CLI OAuth token for`" | `gh` often prefixes status lines with an icon [inferred, not checked for this line]. A prefixed line fails the predicate. It fails closed, into branch (b) | Check the real line's first characters at the first removal, as R-49 already says for its text | `TP-X5` quotes the line byte for byte |
| `OB-11` | R-9 reconciliation (T17) | The shim runs `command export`. `export` is in the excluded list, and "a name run through `command` counts". Read as counting, the tracked shim fails | The spec saying that the closed exclusion list wins over "run through `command`" | The closed exclusion list wins for the five built-ins; only that reading lets R-9's check "pass on the tracked shim". A shim function run through `command` is a violation, because `command` skips functions. T17 builds it so |
| `OB-12` | R-36 S4 shim `gh api user` "not printing `User`" | A call that never reached GitHub also prints no `User` | Require the call's own evidence | `TP-U5` requires a `narrowed` line and a non-shim error or output |
| `OB-13` | R-28 sub-bullets "What exit 0 shows", cross-call record, commit passed at, inconclusive | Untagged, so "Where each criterion runs" places them in `just check`, where no test can hold them | Tag them lead-run or *live* | Treated as live (`TP-K`) |
| `OB-14` | R-26 new-session read | No inconclusive outcome. A session that fails to start for an unrelated reason reads as a failed edit, and as R-25's failure | Say how an unrelated start failure is triaged | Remove the entry, record inconclusive, and raise it before stopping on R-25 (`TP-W7`) |

## 4. Gate criteria to landed tests

**Range:** every sub-bullet of R-9 (7), R-22 (2), R-23 (10) and R-28 (15, plus 2 nested) in the spec. **Result:** no gate criterion lacks a landed test.

### R-9

| Criterion | Covered by | What the body asserts |
|---|---|---|
| outside a clone and `gh auth` gives `no-repo` | `TestShim_R9_FailureClassPrefixesAndStepOrder` (first subtest); `TestShimEdge_S8_RepoCheckRunsBeforeTheSubcommandRefusal` | class line begins stderr; record `no-repo` |
| empty `HOME` gives `home`; no path gives `real-gh` | `TestShim_R9_FailureClassPrefixesAndStepOrder` | both calls |
| no path, outside a clone, gives `real-gh`; swapped copy gives `no-repo` | `TestShim_R9_FailureClassPrefixesAndStepOrder` | call and control copy |
| a failure in steps 1 to 5 never starts `gh` | `TestShim_R17_HomeValuesRefused`, `TestShim_R10_RealGHPathRejected`, `TestShim_R39_RealGHPathIsTheShimItself`, `TestShim_R18_SessionRepositoryRefuses`, `TestShim_R11_AuthAndExtensionSubcommandsRefused`, `TestShim_R12_MintOutputValidation` | each refusal goes through `expectRefused`, which asserts zero `gh` runs |
| exported function does not read the token | `TestShim_L1_ExportedFunctionCannotReplaceACommandWhileTheTokenIsInScope` (macOS only) | every listed name: exit 0 and no token in the function's file, each with a control copy whose function reads the token |
| the list is reconciled | `TestShim_R9_PostCaptureList_CoversTheTrackedShim`, `TestShim_R9_PostCaptureList_RejectsEachSeededCopy` | the tracked shim passes; each seeded copy fails |
| clock `08` or non-digits gives `mint-failed`; count `08` gives a volume line | `TestShim_L1_LeadingZeroIsRefusedWithItsClassLine`, `TestShim_L1_ClockOutputThatIsNotDigitsIsRefusedBeforeArithmetic` | both readings and the count, with controls for `08` |

### R-22

| Criterion | Covered by | What the body asserts |
|---|---|---|
| state directory occupied: `gh` runs, one `record:` line, no token, seeded control | `TestShim_R22_UnwritableRecordWarnsAndContinues`; `TestShimEdge_S20_UnwritableRecordWarnsOnceAndContinues` | all four |
| record path a FIFO or a symlink: line, no block, target unchanged, `gh` runs | `TestShim_R21_RecordPathThatIsNotAPlainFileIsRefused`; control `TestShim_R21_R23_NonRegularControls_WithoutTheCheckTheShimOpensIt` | 10 s bound, one line, empty target |

Also landed for the requirement's "skip the check": `TestShim_R22_UnwritableRecord_SkipsTheVolumeCheck`.

### R-23

| Criterion | Covered by |
|---|---|
| constants and integer arithmetic | `TestShim_R23_FiresExactlyWhenTheInequalityHolds` |
| once a day | `TestShim_R23_TenConcurrentCallsPrintOneWarning`, `TestShim_R23_WarnsAtN182AndOnceADay`, all on minting calls; `TestShimEdge_S22_NoSecondWarningTheSameDay`, `TestShimEdge_S33_TenConcurrentMintingCallsPrintOneWarning` |
| what N counts: `minted` only; a reusing call never checks | `TestShim_R23_ReusedLinesAreNotCounted` |
| failures: count unreadable, or marker not creatable | `TestShim_R23_CountFailure_PrintsVolumeLine`, `TestShim_R23_MarkerPathThatIsNotAPlainFileIsRefused` |
| reader of the marker (parked, not a gate criterion) | R-50 item 3, on `MC-1`'s standing task |
| fires at 182, not 181 | `TestShim_R23_WarnsAtN182AndOnceADay`, `TestShim_R23_SilentAtN181` |
| 3.4 copy fires at 154, not 153 | `TestShim_R23_CopyAtThreePointFour_FiresAt154NotAt153` |
| later minting call silent; ten concurrent minting calls print one | the "once a day" tests |
| marker a directory or a FIFO: volume line, no block | `TestShim_R23_MarkerPathIsADirectory_PrintsVolumeLine`, `TestShim_R23_MarkerPathThatIsNotAPlainFileIsRefused` |

### R-28

| Criterion | Covered by |
|---|---|
| preconditions (both) | `TestCheck_R28_PreconditionBroken_ExitsTwoBeforeAnyShimCall`; `TP-C5` also asserts the stored file survives |
| byte comparison | `TestCheck_R28_OneByteDifference_ExitsOneByteCompare`, `TestCheck_R28_NoGhOnPath_ExitsOneByteCompare`, `TestCheck_R28_ReferenceNotTheCommittedText_ExitsOneByteCompare` |
| pin canary: exit 0, exact line, record corroboration | `TestCheck_R28_CanaryWrong_ExitsOnePinCanary`, `TestCheck_R28_CorroboratingLineMustNotBeOlderThanTheStart`, `TestCheck_R28_CorroborationNeedsMintedLineForTheExpectedRepository` |
| login check | `TestCheck_R28_LoginPrintsUser_ExitsOneLoginCheck`, `TestCheck_R28_LoginDoesNotPrintUser_Passes` |
| what exit 0 shows, cross-call record, commit, inconclusive | not gate-testable (`OB-13`): `TP-K1` to `TP-K4` |
| acceptance: correct fakes exit 0 | `TestCheck_R28_FakesThatBehave_ExitZero` (`TP-C1`) |
| acceptance: one byte differs | as byte comparison (`TP-C2`) |
| acceptance: expected clone, or directory outside | `TestCheck_R28_PreconditionBroken_ExitsTwoBeforeAnyShimCall` (`TP-C5`) |
| acceptance: other repository; failing helper with seeded line; record path a directory | `TestCheck_R28_CanaryWrong_ExitsOnePinCanary`, `TestCheck_R28_FailingHelperWithSeededMintedLine_ExitsOnePinCanary`, `TestCheck_R28_RecordPathSymlinkOrNonRegular_ExitsOnePinCanary` |
| acceptance: usable stored token with a failing and with a working helper | `TestCheck_R28_TheStoredTokenIsDeletedBeforeTheCanary`; `TestEdgeCheckGHShim_StoredTokenAndFailingHelper_FailsPinCanary_TPC7`, `TestEdgeCheckGHShim_StoredTokenAndWorkingHelper_MintsAndExitsZero_TPC8` |
| acceptance: `User` | `TestCheck_R28_LoginPrintsUser_ExitsOneLoginCheck` (`TP-C4`) |
| acceptance: no token, seeded control | `TestCheck_R28_OutputHoldsNoToken_AndTheSeededControlTrips` |

## 5. Live scenarios

**Common rules.**
- **Inconclusive is never a pass.** Triage and re-run; one that stays inconclusive is raised to the maintainer (R-31).
- **Zero needs a control.** A search or comparison that returns nothing counts only after it has found a known hit.
- **No secret in the record.** Names, statuses, times and counts; never a token or a variable's value.
- **Newly started** means started after the step under test, with no `PATH` or marker set by hand.
- **Repository B** is named only in the run record on the task.

### 5.1 `TP-W`: the hook wiring (R-25, R-26; T20, T21)

| Id | Given / when / then: observable | Positive control | Inconclusive when | Miss or fail |
|---|---|---|---|---|
| `TP-W1` | The deployed entry, read after placement: one `SessionStart` entry, last, no matcher; one command appending with `>>` one line `export PATH="<shim directory>:$PATH"`, `$PATH` literal; no test on directory, repository or shim; no `gh`, `sigil` or `sigil-helper` outside the directory path; no shell start-up file names the shim directory | T18's scratch run: an env file already holding a line keeps it, and the new line has `$PATH` unexpanded | the text read is not the file the harness reads | remove by `TP-W7`'s edit |
| `TP-W2` | Given the entry placed, when a newly started session's first Bash command is `command -v gh`, then it prints the shim path, and that session's env file holds the prepend (`LT-6`) | a newly started session **before** the entry is placed prints the real path and has no prepend; the maintainer's terminal prints the real path | not newly started; command not first; env file not tied to this session (`OB-8`) | listed path or terminal: build stops on R-25 |
| `TP-W3a` | Numbering base and hook position, from env-file names | two scratch hooks writing distinct markers | only one file exists | recorded |
| `TP-W3b` | A scratch copy that exits 1: what the new session does | the same copy exiting 0 first, its **distinct marker** seen in the session | the exit-0 marker is not seen: the source was not read | recorded |
| `TP-W3c` | In a throwaway clone with `disableAllHooks: true` committed locally, never pushed: `command -v gh` and env-file grep | a session in the same clone without the file prints the shim path | folder trust declined, or the project settings not shown to load | hook stopped, or not run: put to him before the unattended run |
| `TP-W3d` | A scratch source with a trailing comma: whether its deny rule and hook still apply | the same source parsing: deny rule seen applied (a marker command no other source denies) and marker hook seen | the session does not start: that is a result for the source kind used, not for the user-level file | recorded; put to him |
| `TP-W3e` | After a harness-made write to the user-level file, the entry is still there | a structural comparison shows the file did change (`OB-6`) | the file did not change | entry lost: recorded |
| `TP-W3f` | `claude -p`: whether `SessionStart` runs, by `command -v gh` | interactive session prints the shim path | the headless call is refused a Bash tool | recorded |
| `TP-W3g`, `h`, `i` | Status line, MCP stdio server, slash-command shell block: a probe in a scratch source writes `command -v gh` and a nonce to a file | the file holds this run's nonce | no file or no nonce | real path on a path in routine use: R-31 item 5 |
| `TP-W4` | Each path `FD-6` lists (lead, plain agent, worktree agent, `!`, after `/clear`, `/compact`, `--resume`, `claude -w`, `claude --bg`, outside a clone, another clone) and each other spawn path from `KG-1`: `TP-W2`'s observable, one record each. `--bare` and `--no-session-persistence`: result read from the session | as `TP-W2` | as `TP-W2`; a path not run is "not run" with its reason | R-25's three miss routes |
| `TP-W5` | Permission-list entries containing `sigil`, before and after, in the user-level settings and the throwaway clone's `.claude` settings, are equal | a rule seeded into a copy is found | a file unreadable or not parsing; an absent file is recorded as absent, not as empty | a difference: fail |
| `TP-W6` | At addition and at removal: parsed settings differ by exactly one `SessionStart` entry | a copy with one other key changed too reports it | pre-edit copy missing | edit again by one-entry edits |
| `TP-W7` | The guarded edit: copy, candidate parses and compares, re-read byte-identical to the copy, rename; then parse, comparison, and a new session (`command -v gh` prints shim path with prepend after addition; real path, no prepend, after removal) | the two sides of `TP-W2` | the new session does not start (`OB-14`) | failed read after addition: remove the entry, stop on R-25 |
| `TP-W9` | The shim directory: fixed absolute path outside every clone and worktree, holding only `gh` (`ls -A`), not `~/.local/bin` and in no package manager's tree | `git -C <dir> rev-parse` fails there and succeeds inside a clone | a temporary placement file is present mid-write | anything else in it, or inside a work tree: do not place the hook entry |

**The first-step reading probe.**

| Id | Observable | Positive control | Inconclusive when | Outcome |
|---|---|---|---|---|
| `TP-W8` | In a session started by hand and then left, permission mode recorded: `TP-R1`'s command is the first Bash call and its result is not a denial. A counts-only search gives 1 and 0. The maintainer attests, with a time, that he touched nothing and saw no prompt (`OB-3`) | the same search on a transcript holding a denied call counts that call as a denial and not as 1; a non-zero exit is not counted as a denial | he touched the session; the search control does not hit | a prompt, inconclusive or not run: put to him before the unattended run |

### 5.2 `TP-K`: S7's command, live (R-28; T21)

| Id | Observable | Positive control | Inconclusive when | Fail when |
|---|---|---|---|---|
| `TP-K1` | In a lead session on the throwaway clone, the command, by absolute path, from inside another repository's clone, with the login still in place, exits 0 and prints `check-gh-shim: pass` | the record gains `narrowed`, `minted` lines for the throwaway repository at that time | exit 2 | exit 1; the named check is recorded. A failed mint is a fail, not inconclusive |
| `TP-K2` | First pin-canary output: exit 0, plus a separate `gh api installation/repositories --jq '.repositories[].full_name'` through the shim, labelled separate, printing only the throwaway repository (`OB-2`) | the line is the expected `owner/repo`, not empty | the separate call fails for an outage | it lists anything else |
| `TP-K3` | Two tool calls: the `cd` in the first; the second makes no `cd`, prints `git rev-parse --show-toplevel` naming the other clone, then runs the command | the printed top level differs from the session's clone | the printout names the session's clone (`OB-1`), or `cd` and command share a call: recorded same-call only | never a cross-call pass without the printout |
| `TP-K4` | The record holds the full HEAD commit of the command's checkout, read at the same sitting | the hash resolves to a commit holding `shim/gh` | the checkout's HEAD moved between the run and the read | no hash: the pass has no rollback point |

### 5.3 `TP-R`: the reading of the real binary (R-45; T21, T24)

| Id | Observable | Positive control | Inconclusive when | Result |
|---|---|---|---|---|
| `TP-R1` | The transcript's tool call text is exactly `<real-gh-path> api user --jq .type`; the record holds it, the exit status (`OB-4`), the output and the result entry's UTC time to the second | before the removal (`TP-U6`) it prints `User` | the tool result is missing, or the call was wrapped or rewritten | text differs: the reading does not count |
| `TP-R2` | The install-time setting is one line matching `^/[A-Za-z0-9_./+-]+$` | a seeded value with a space fails the same match | the file cannot be read | no match: no reading, no unattended run |

### 5.4 `TP-X`: removal of the login (R-49; T22, T24)

All commands in `TP-X1` to `TP-X8` run at the maintainer's terminal, outside any session.

| Id | Observable | Positive control | Inconclusive when | Not met when |
|---|---|---|---|---|
| `TP-X1` | Token-type prefix from masked `gh auth status`, longest whole-string match, else `unknown`; the matching web page read, showing the entry (`OB-9`) | the page lists it before the removal | page not reached | no page exists for the prefix (`ghs_`, `unknown`) |
| `TP-X2` | Other users of the login: credential helpers at global and system level (run outside any repository), scheduled jobs and start-up files naming `gh`, scripts they run, whether `GH_TOKEN`/`GITHUB_TOKEN` is set (names only), his list of other machines or "none" | each search finds a seeded or known entry | a source cannot be read | not applicable: a found user is put to him |
| `TP-X3` | Every live check ordered before the removal has a result dated before the removal's time | the removal's own time is recorded to the minute | a result has no time | a check is missing: do not remove |
| `TP-X4` | `gh auth logout`, its exit status, stdout and stderr in full and named, `gh --version`; `MC-1`'s task, `MG-3` and the coordinator notice recorded first | stream capture holds `gh`'s own output | a stream was not captured | none: the removal is one-way, classify from what was captured |
| `TP-X5` | Full pass: exit 0, a line beginning `Revoked GitHub CLI OAuth token for`, no "was not revoked" in either stream; the line quoted exactly (`OB-10`) | the revocation line itself | a stream was not captured, so the predicate cannot be read; then not met until the web evidence and `TP-X9` | exit 0 without full pass is branch (b); non-zero is branch (a) |
| `TP-X6` | Branch (b): web revocation, then page read with time | `TP-X1`'s pre-removal read | page not reached | prefix has no page |
| `TP-X7` | Branch (a): web revocation, then `gh auth logout --no-revoke` with status and streams | as `TP-X6` | page not reached | no web evidence. The local step's status decides nothing |
| `TP-X8` | The parked `RR-4` work's state is recorded with the removal | the task is found | the tracker cannot be read | absent from the record |
| `TP-X9` | The measured reading, first step of each unattended run: `TP-R1` exits non-zero, prints no `User`, shows the prompt to run `gh auth login` (stderr, or combined output, as `TP-U6` established) | `TP-U6` printed `User`. Advisory extra: the same binary with an empty `GH_CONFIG_DIR`, at his terminal before the removal, shows this version's prompt text | non-zero without that text (network, sandbox, rate limit) | exit 0 or `User`: found login, stop, `TP-X10`, back to T22 |
| `TP-X10` | Found-login report, measured at `TP-U6`: the report as sent in session, naming the transcript detector; the notification command's status; his timed note that it appeared | his observation | notifications are suppressed on the Mac at the time | any of the three missing. Exit 0 alone does not show it appeared |

**Met** only when `TP-X5`, or `TP-X6`/`TP-X7` with web evidence, and then `TP-X9` in the gated run's session.

### 5.5 `TP-U`: the run with nobody present (R-36; T21 for U6, T24)

| Id | Observable | Positive control | Inconclusive when | Fail when |
|---|---|---|---|---|
| `TP-U1` | Launch recorded (started by hand, then left); `command -v gh` inside prints the shim path | `TP-U9` prints the real path | not newly started | real path inside |
| `TP-U2` | S1: a shim mint for the throwaway repository succeeds. **Superseded (R-36):** `narrowed` also marks a reused token, so this needs at least one `minted` line for the throwaway repository at a time inside the run. Verified exit 0 stands for "response equals the contract", on the installed binary's recorded hash | the record line for this repository | binary hash not recorded | `mint-failed` |
| `TP-U3` | S4: each `gh` landing step in `FD-2`'s table done through the shim, in the covered merge form; a search returns step, status and time only; he attests nothing was touched after he left (`OB-3`, `OB-4`). The branch push is git, not a shim call | the search returns one row per step run | a step's row is missing, or a person touched the session | an error result, or a prompt |
| `TP-U4` | A `narrowed` line for the throwaway repository at each `gh` step's time | count of lines is at least the count of steps | record unwritable (`gh shim: record:`) | a step has no line |
| `TP-U5` | `gh api user --jq .type` through the shim, at start and end, prints no `User`, with a `narrowed` line at that time and no `gh shim:` class line (`OB-12`) | `TP-U6` | the call failed before GitHub | `User` |
| `TP-U6` | Before the removal: `TP-R1` prints `User`; the record says, from key names only, whether stderr is kept apart | it is the control | the reading is missing | the removal must not proceed without it |
| `TP-U7` | `TP-X9` passes, dated before the run's recorded start, and is the pre-start record's first entry | `TP-U6` | as `TP-X9` | as `TP-X9` |
| `TP-U8` | GitHub shows the pull request and merge by the App's bot | the same view of a pull request of his names him | the page or call cannot be read | his login named |
| `TP-U9` | At the maintainer's terminal `command -v gh` prints the real binary | the shim path inside the session | the terminal is a harness shell, or its `PATH` was set by hand | the shim path |
| `TP-U10` | S6: a shim read more than one hour after the run's first mint, by transcript time, exits 0 | the two times differ by over an hour | GitHub or 1Password outage, shown by the helper's error | otherwise non-zero |
| `TP-U11` | S5: a pull request changing a workflow file merged by the bot, with the live workflow-write read; here or at T21 | `LT-3`: without `workflows` the landing fails at a named step | the read is missing | merge refused |

## 6. Form and harness rules

- **Landed tests stay as they are:** Go, through `os/exec`, run by `just check`. The spec's `## Constraints` names no other form, and the recipes are out of scope.
- **T17 is a unit-level check** of the shim's text, written by its implementer.
- **Live scenarios are records**, not test code. No tracked file holds repository B's name, an absolute path under a home directory or a tracker activity id.

## 7. Choices this plan made

| Choice | Why | Revisit |
|---|---|---|
| New prefixes `TP-W`, `TP-K`, `TP-R`, `TP-X`, `TP-U` | `git grep` for `TP-[A-Z]+` found only `L`, `S`, `C` | none |
| `OB-` for findings | the plan uses `SG-`, the old test plan `G-` | none |
| Pre-removal web page read, and the empty-config-directory prompt baseline | gives an absence and a text match a control; both are advisory additions | the lead kept both |
| S4's "landing steps" read as `FD-2`'s `gh` table | the branch push goes through `sigil get`, not the shim | if the lead reads the push as a step |
| A failed mint in `TP-K1` is a fail | R-50 item 1 says so | none |
