---
test_plan: lead-session-gh-token-reuse
status: active
author: Glitch
task: "#4741 in the maintainer's tracker"
amends: docs/plans/2026-12-24-lead-session-gh-token-test-plan.md (that plan stands except where section 4 supersedes it)
derived_from:
  - docs/specs/lead-session-gh-token.md (locked at f3a56f759ec81d6e90a1e8e8f28606cb16f8e782, blob 382c87ad35d522352b7ddbeab706991dd6c59ee5)
code_read: "shim/gh and shim/check-gh-shim as they stood before the change, shim_edge_test.go, check_gh_shim_edge_test.go and shim_harness_test.go, for what must change and for process plumbing; TestShim_R23_TenConcurrentCallsPrintOneWarning for section 2. No assertion here is taken from the scripts."
---

# Edge test plan: the shim reuses a stored token (change of 2026-12-28)

## 1. Scope

The change: `shim/gh` keeps the session repository's landing token in one `0600` file per repository and reuses it for 50 minutes (R-16); `shim/check-gh-shim` deletes the expected repository's file before its pin canary (R-28). Ids `TP-S27` to `TP-S33`, `TP-C7`, `TP-C8` and `TP-V1` to `TP-V4` are new. Nothing was run to write this plan.

"Stored file" below is `$HOME/.cache/sigil/gh-shim/<owner>+<repo>`, one line `<minted_at>TAB<owner/repo>TAB<token>`.

## 2. New gate scenarios (black-box, `just check`)

**Rule for every scenario that seeds a stored file.** A seed in the wrong format makes each "the shim mints" assertion pass for nothing. So the same test first, or in a sibling arm with a fresh fixture, seeds a usable file with the same helper and sees it reused.

| Id | Req | Given / When / Then | Control: what a broken shim does that fails it |
|---|---|---|---|
| `TP-S27` | R-16, R-21 | Given nothing stored and a helper that prints a different token on each run. When two calls run. Then the helper ran once, both fake `gh` runs got the first token, the record is `minted` then `reused` (class `narrowed`, empty `mint_seconds` on `reused`), and the stored file holds three fields, `0600`, in a `0700` directory | A shim that stores nothing, or never loads, runs the helper twice |
| `TP-S28` | R-16 | Given a fixed clock and a stored token 3,600 s old. When a call runs. Then the helper runs once, `gh` gets the new token, stderr is empty, and the file holds the new token | A shim that ignores age hands over the seeded token. Seed control: the same seed at 60 s old is reused |
| `TP-S29` | R-16 "No fallback", R-12 | Given that expired token and a helper that exits non-zero. When a call runs. Then `gh` does not start, the class is `mint-failed`, the record is `mint-failed`, and the seeded token is in no output | A shim that falls back to the stale file starts `gh` |
| `TP-S30` | R-16, R-18 | Given two clones of two repositories and a helper whose token names its argument. When calls run in A, B, A, B. Then the helper ran twice, each call handed over its own repository's token, and two files exist | A shim with one shared file runs the helper once and gives B the token of A |
| `TP-S31` | R-16 "Store" | Given nothing stored and a failing `mv` first on `PATH`. When a call runs. Then it exits 0, stderr has exactly one `gh shim: store:` line without the token, `gh` got the minted token, and no file under the test root holds it | A shim that leaves its temporary file fails the scan; one that aborts fails the exit status. The fake `mv` logs its run, so a bypassed fake fails |
| `TP-S32` | R-11 | Given a stored token. When `gh auth token` and `gh extension install o/r` run. Then both are `refused` with no helper call and no `gh`; the one `auth` line holds `rm -f -- '<fixture stored-file path>'`, `live token` and `do not open or print`; the `extension` line holds none of the three; neither output holds the token | A shim with one refusal text for all four subcommands, or none naming the file |
| `TP-S33` | R-23 | Ten concurrent calls with nothing stored and 190 `minted` lines seeded. The fake helper records its start and waits, polling against a deadline, until all ten have started. Then all exit 0, the helper ran ten times, the record holds **ten new `minted` lines**, one warning printed, and the marker is one well-formed line | A non-exclusive marker prints more than one warning. Without the barrier and the count of ten, late starters reuse the first stored token, never reach the check, and the race thins unnoticed |
| `TP-C7` | R-28 | Given a usable stored token for the expected repository, another repository's file, and a failing helper. When the command runs. Then exit 1, `pin-canary`, no token in its output, and the other file is byte-identical | A command that lets a `reused` line corroborate, and keeps the file, exits 0 |
| `TP-C8` | R-28 | The same with a working helper. Then exit 0, **the helper ran once**, and the other file is byte-identical | A command that does not delete gets a `reused` canary with no new `minted` line, exits 1 and runs the helper zero times |

- **`TP-C7` alone does not show the deletion.** A command that never deletes also exits 1 there, because a `reused` line does not corroborate. `TP-C8` is what catches a missing delete.
- **`TP-S33` has the same guard to add in the unit suite.** `TestShim_R23_TenConcurrentCallsPrintOneWarning` (implementer's file) calls with nothing stored and asserts no count of mints. It needs the barrier and the ten-line assertion, or `TP-S33` replaces it at the lead's choice.

## 3. Covered at unit level (the implementer's; no edge scenario here)

R-16's acceptance list runs in `just check` and is written red/green by the implementer. The edge tests above do not repeat it:

- age boundaries 2,999 and 3,000 s, and a time one second after the clock;
- each malformed file: wrong repository, letter case, line and field counts, `minted_at` not digits, leading zero, 30 digits, empty or spaced or CR token, empty file, unreadable file. **The "not digits" seed must be a valid-looking time with a letter appended** (the fixed clock minus 60, then `x`). A seed such as `abc` can evaluate to 0 in shell arithmetic, read as expired and mint, so it passes on a shim with no digit check;
- FIFO, directory and symlink at the file path; the directory path occupied; `mint-failed` for each seed that does not load;
- modes re-applied from `0755` and `0644`; `minted_at` taken before the helper starts; sigil's own cache untouched; ten concurrent calls leaving one file; the comparison-removed control copy; a failing helper leaving no file;
- R-9 (the post-load command list and the exported functions), R-14 (static check, `printf` on `PATH`, the seeded leak controls on the reusing call and the `store:` line), R-23 ("What N counts": 181 `minted` plus 400 `reused`).

## 4. Superseded and amended scenarios of 2026-12-24

| Scenario | What changed | Disposition |
|---|---|---|
| `TP-S13` each call mints, no token stored | R-16 reverses it | **superseded** by `TP-S27` |
| `TP-S12` no file under the root holds the token | exactly one does: the stored file | amended |
| `TP-S14` repository never read from the call | later calls would reuse | amended |
| `TP-S15` to `TP-S18` record lines | outcome set gains `reused`; `narrowed` covers it | meaning kept; the shared assertion changes |
| `TP-S22` no second warning the same day | the second call now reuses and cannot warn | amended: the second call must mint |
| `TP-C5` preconditions | also: the stored file survives | amended |
| `TP-U2` S1, "a shim mint succeeds, with a `narrowed` line" | R-36: `narrowed` also marks a reused token | **superseded**: at least one `minted` line for the throwaway repository at a time inside the run |
| `TP-K1` to `TP-K4` | R-30 repeats R-28's command on the new shim | stand; run again (`TP-V1`) |

`TP-U3`, `TP-U4`, `TP-U10` and the R-23 rows of its section 4 stand; "a later call" and "ten concurrent calls" there now mean minting calls.

### 4.1 Existing edge tests that must change

**`shim_edge_test.go`**

| Test or helper | Change |
|---|---|
| `edgeAssertRecord` | add `reused` to the closed set; class `narrowed` for it; `mint_seconds` empty |
| `TestShimEdge_S12_TokenLeavesOnlyThroughTheEnvironment` | goes red. Run a minting and a reusing call; assert the scan's hits are exactly the stored file, and neither call's output holds the token. Keep the planted-token control |
| `TestShimEdge_S13_EachCallMintsItsOwnToken` | goes red. Replace with `TP-S27` |
| `TestShimEdge_S14_RepositoryIsNeverReadFromTheCall` | goes red at its second case. Remove the session's stored file between cases, and seed usable files for `other/x` and `otherowner/otherrepo` with a sentinel that must never reach `gh` |
| `TestShimEdge_S22_NoSecondWarningTheSameDay` | would pass for nothing. Remove the stored file before the second call and assert the helper ran twice |

**`check_gh_shim_edge_test.go`**

| Test | Change |
|---|---|
| `..._GivenCloneResolvesToExpectedRepository_..._TPC5` | seed a stored file and assert it is byte-identical afterwards: a later check never runs when an earlier one did not pass |
| new `TP-C7`, `TP-C8` | added to this file |

`TP-C1` to `TP-C4` and `TP-C6` need no change. The command tests deploy `shim/gh` from HEAD, so `TP-C8` says nothing about the new shim until it is committed.

## 5. Harness helpers needed

| Helper | What it does |
|---|---|
| seed stored file | write `<minted_at>`, `<owner/repo>`, `<token>` as one tab-separated line with a newline, `0600`, in a `0700` directory; return the path |
| read and remove stored file | the path from `HOME` and the repository, spelled from the spec, not from the script |
| fixed `+%s` clock | a `date` first on the fixture `PATH` that prints a set value for `+%s` and passes every other format to the real `date` |
| failing `mv` | replaces the fixture's `mv` wrapper; logs the call and exits non-zero |
| start barrier | the fake helper drops one file per run and polls until ten exist, failing at a deadline |

The edge file keeps its own fakes and assertions, as its header says.

## 6. Live scenarios (R-30 repeats; lead-run, before the login's removal)

Each needs the shim that carries R-16 placed, and a result dated after the placing. The common rules of the 2026-12-24 plan, section 5, apply. All must **pass** before R-49's removal.

| Id | Req | Given / When / Then | Positive control | Inconclusive when |
|---|---|---|---|---|
| `TP-V1` | R-30 (1), R-28 | `TP-K1` to `TP-K4` again on the new shim. Exit 0, with a `minted` line at that time | as `TP-K` | as `TP-K` |
| `TP-V2` | R-30 (2), `LT-5`, R-16 | Given an expired stored token and a failing helper, when a `gh` call runs, then `gh` does not start and the record shows `mint-failed`. The seeded file is removed afterwards | the same call with the working helper succeeds | the failure is not the seeded helper's |
| `TP-V3` | R-30 (2), `LT-5` | Given a well-formed, unexpired stored token GitHub rejects, when `gh api user --jq .type` runs through the shim, then `gh` reports the error, prints no `User`, and the record shows `reused`. The seeded file is removed afterwards | the real binary prints `User` | the call fails before GitHub answers, or the record shows a mint (the seed did not load) |
| `TP-V4` | R-30 (3), `LT-10`(1) | Given the lead session and repository B's clone, when two calls run from that clone, then the second is recorded `reused`, names the throwaway repository and lists only it | the clone's top level is printed, and is not the session's | as `TP-K3`; or the second call minted |

## 7. No scenario derived

| Requirement text | Why |
|---|---|
| R-16 "Nothing more", its lead-run line; R-7 "or store one in `sigil`" | absences in a diff: the lead reads the pull request |
| R-16 "A clock set back", "A repository renamed or transferred", and a killed call's temporary file | accepted behaviour, not a required outcome |
| R-28, another lane storing a token between the deletion and the call | accepted outcome with no deterministic trigger from outside |
| R-27's README lines, R-32's `reused` note, R-38's runbook steps | documents and records, read by the lead |
