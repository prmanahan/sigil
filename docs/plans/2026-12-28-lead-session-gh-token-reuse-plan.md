---
plan: lead-session-gh-token-reuse
status: active
author: Wyrd
task: "#4741 in the maintainer's tracker"
epic: "#4734 in the maintainer's tracker"
form: short
base: f3a56f759ec81d6e90a1e8e8f28606cb16f8e782
extends: docs/plans/2026-12-24-lead-session-gh-token-plan.md
specs:
  - path: docs/specs/lead-session-gh-token.md
    spec_version: "f3a56f759ec81d6e90a1e8e8f28606cb16f8e782 blob 382c87ad35d522352b7ddbeab706991dd6c59ee5"
---

# Plan: the `gh` shim reuses a stored landing token

## Purpose

This plan carries the 2026-12-28 change to the locked spec `docs/specs/lead-session-gh-token.md` (lock commit `f3a56f759ec81d6e90a1e8e8f28606cb16f8e782`, blob `382c87ad35d522352b7ddbeab706991dd6c59ee5`): `shim/gh` keeps each repository's landing token in one `0600` file and reuses it for 50 minutes. A mint per call was projected at 1,288 1Password reads on a peak day, against a daily limit of 1,000.

**Form.** Short form. Task, decision, gate and gap numbers continue the 2026-12-24 plan's, from `T27`, `D36`, `MG-5` and `SG-8`. That plan stays active for the tasks listed under "Tasks of the 2026-12-24 plan that still stand"; where the two differ, this one governs. Its decisions hold unless a row here changes one.

**What does not change.** The `sigil` binary, `sigil-helper`, the hook entry, and the shim's path and name.

**Go or no-go.** Go for T27 and T28. T29 waits for the maintainer's own go, `MG-5`: his re-lock and his acceptance of `RISK-G` are not that go.

## Not planned

None. The spec set has one member, and it passes both limbs of the lock test: its tag resolves to the commit above, and the file has not drifted from it.

## Not covered

None. Comparing each requirement's block at `444b9626eb3f0355636b7bd331719c25d9627da1` and at the lock commit gives 42 live ids in both, 17 of them changed:

| Changed requirements | Owner |
|---|---|
| R-7, R-9, R-11, R-12, R-13, R-14, R-16, R-21, R-23, R-27, R-28 | T27 |
| R-38 | T28 |
| R-30 | T30 (the repeats) |
| R-49, R-31, R-36, R-32 | T22, T24, T24, T26, as amended below |

The other 25 are unchanged and keep the owners in the 2026-12-24 plan's coverage map.

## Unwired tasks

None. The hook already puts the shim in every new session; T29 places the new one.

## Tasks

### T27 — Reuse the token: shim, check command, tests and documents

- **Files:** `shim/gh`; `shim/check-gh-shim`; `shim_*_test.go`; `check_gh_shim_edge_test.go` if a case there changes; `docs/plans/2026-12-24-lead-session-gh-token-test-plan.md` (spec pin, `TP-S` rows, coverage rows); `CLAUDE.md`; `README.md`
- **Type:** backend
- **Depends on:** None
- **Delivery:** `token-reuse`
- **What:** The shim loads a usable stored token, or else mints one and stores it. `check-gh-shim` deletes the expected repository's stored token before its canary call. The tests and documents that say every call mints change with it. One pull request, one commit, which also carries the re-locked spec, Frame, intake, risk register and this plan (D36).
- **Reaches:** the tracked shim and the check command, run in place by `just check`. No session runs the new shim until T29.
- **Acceptance Criteria:**
  - [ ] R-16: every gate item in its Acceptance list has a passing test, with the control it names.
  - [ ] R-9, R-12, R-13: the load comes first and the helper runs only when it yields nothing; the reconciled post-capture list covers every command run after the load returns, the failed-store path included, with both seeded copies failing it.
  - [ ] R-14: the static check allows the load and the store only in the shapes the spec gives them, and every seeded copy the spec lists fails it. The seeded print control covers all six paths, a reusing call and the `gh shim: store:` line among them.
  - [ ] R-11: each `auth` refusal's one line holds `rm -f -- '<path>'`, `live token` and `do not open or print`; an `extension`, `extensions` or `ext` refusal holds none of the three.
  - [ ] R-21, R-23: a reusing call records `reused` with an empty `mint_seconds`, and never runs the volume check. The once-a-day and ten-concurrent tests drive minting calls.
  - [ ] R-28: with a usable stored token and a failing helper, `check-gh-shim` exits 1 on `pin-canary`. With a working helper it exits 0 and the helper has run once. Another repository's stored token is unchanged by both.
  - [ ] R-27 (lead-run at the pull request): the README holds the two new items, "A token GitHub refuses" and "Where the token is kept", and its reversal order removes the stored-token directory.
  - [ ] Spec level-5 row on `CLAUDE.md`: no sentence in `CLAUDE.md` or the README still says that each shim call mints or that the shim's token is never in a file. Both still say that `sigil token --landing` is never cached.
  - [ ] R-7, R-16 (lead-run at the pull request): the diff changes no Go file but `*_test.go`, adds no lock, no call to GitHub, no second helper call, and no deletion by the shim of any file but its own temporary one.
  - [ ] R-9, R-13, R-14: the lead's anchored macOS `-v` read shows the three *macOS runtime* tests and the exported-function test passing.
- **Test Expectations:**
  - The load is a check on a credential boundary. Its conditions are tested one seeded fault at a time, each against the same well-formed file that is reused.
  - **Every test that runs the shim more than once on one fixture is re-read**, and the report lists each with its disposition: still valid, reseeded to force a mint, or replaced. A test that stays green but no longer reaches its subject is a failure of this task.
  - Mutation target: the load's conditions in `shim/gh`. This is by hand, through the spec's seeded copies; no mutation gate is priced or wired here (D31).
- **Anchors:** D36, D37
- **Size:** `shim/gh` and its tests landed as 4,805 lines (`b51993e`), the check command as 2,003 (`a828950`), the reconciliation test as 827 (`09c71ea`). This is a change to all three. Expect about 4 agent runs on one branch, in this order: the edge-test author's cases, red; the builder's unit tests, red, then the shim; the check command and the sweep; the documents. The branch is red between runs; the delivery is not (D36).

**Advisory notes for the builder** (from review and from reading the code; not contract):

- One `command awk` command substitution can do the whole load; branch on its exit status. A second `case` on the token variable breaks R-14's static rule. Measured on macOS `/bin/sh` and `dash` [inherited from the lead].
- Test the path with the existing `not_regular` before opening it, and discard `awk`'s stderr: an unreadable file must print nothing.
- `mv` onto a directory moves the file inside it, so the path check has to come before the rename. Take `mv` from `PATH`, because the spec's test puts a failing one there.
- Create the directory and the temporary file under a `077` umask, in a subshell. `mkdir -p` can also create `~/.cache/sigil`, which sigil keeps at `0700`. A temporary name without a `+` cannot be a repository's file.
- New `_sgs_` and `_sck_` names join their `unset` lines.
- In `check-gh-shim`, read the start time before deleting, so that a mint another lane makes in between still counts. Use `command rm`; a deletion that fails is a `pin-canary` failure (SG-10).
- In the README, `rm -f -- "$HOME/..."` needs double quotes. Single quotes stop `$HOME` expanding, and the command then removes nothing and reports success.
- **Tests that contradict the new text** [the review's list, inherited; each name was found in the tree]: `TestShim_R16_EachCallMintsAndNothingIsStored`, `TestShimEdge_S13_EachCallMintsItsOwnToken`, `TestShimEdge_S12_TokenLeavesOnlyThroughTheEnvironment`, `TestShim_R14_NoFileHoldsTheToken`, `TestShimEdge_S14_RepositoryIsNeverReadFromTheCall`, `TestShim_R21_ConcurrentCallsDoNotInterleave`, the two R-14 static-check tests (seed count), `TestShim_R9_PostCaptureList_*`, `TestShim_L1_ExportedFunctionCannotReplaceACommandWhileTheTokenIsInScope`, and the controls in `TestShim_R13_*` that need a second run to mint.
- **Tests that would stay green and test nothing** [same list]: `TestShim_R23_WarnsAtN182AndOnceADay`, `TestShim_R23_TenConcurrentCallsPrintOneWarning`, `TestShimEdge_S22_NoSecondWarningTheSameDay`, `TestShim_R21_RecordHoldsNoToken`.
- **Stale text in `CLAUDE.md`:** the shim section ("never in a file", "Its 20 seeded copies", "mints on every pass", "Not wired into any session until a hand deploy"), the test-file row's seeded-copy count, the `check-gh-shim` section (it now deletes one file), and the test counts, by its own counting method.
- **Stale text in the README:** "Every such call also mints", "each pass mints another token", the table of where credentials live, and the shim's reversal and record sections.

### T28 — Amend the runbook

- **Files:** none in this repository; the runbook is on task #4741 in the maintainer's tracker
- **Type:** infra
- **Depends on:** None; can run beside T27
- **Delivery:** `runbook-reuse`
- **What:** The lead has the runbook extended with the placing of the changed shim and the repeated checks. It comes before any further live step, T21's remaining ones included.
- **Reaches:** nothing runnable. It is the walk-through for T29, T30 and what is left of T21 to T24.
- **Acceptance Criteria:**
  - [ ] R-38: the task holds the amended runbook, with Pre-checks, Steps, Post-checks and Rollback, dated before the next live step.
  - [ ] R-38: Steps hold, in this order, the placing of the changed shim, each repeat by name (R-28's command, the two `LT-5` states, `LT-10`(1) in the lead session), and then the login's removal with R-49's pass rule and both branches.
  - [ ] R-38, R-16: each `LT-5` repeat names its seeded file, seeded with a made-up token, and its removal afterwards.
  - [ ] R-27: Rollback holds the shim-only rollback, to `shim/gh` at `444b9626eb3f0355636b7bd331719c25d9627da1`, and the full reversal with the stored-token directory in it.
  - [ ] R-38: Bolt's walk of the new parts is recorded before `MG-5` is asked.
- **Test Expectations:** none.
- **Anchors:** D38

### T29 — Place the changed shim

- **Files:** none in this repository. Outside it: the deployed `gh` in the shim directory
- **Type:** infra
- **Depends on:** T27 landed, T28
- **Delivery:** `reuse-live`
- **What:** The lead places the landed shim over the deployed one, on the maintainer's go. T29 starts only when T30 can follow in the same sitting.
  - **Live state.** Every running session on the Mac gets the new shim at its next `gh` call.
  - **Rollback.** Place `shim/gh` from `444b9626eb3f0355636b7bd331719c25d9627da1`, the last commit whose shim passed R-28's command, and run that commit's check command. The old shim never reads the stored files, and any token in one is dead within an hour.
- **Reaches:** the reusing shim, in every wired session.
- **Acceptance Criteria:**
  - [ ] Spec level-3 row "Placing the changed shim": the maintainer's go (`MG-5`) is recorded before the placing.
  - [ ] R-27: the notice to the uberpuck coordinator session is recorded, and then the shim is placed by a temporary name and a rename.
  - [ ] R-27, R-28: the deployed file's git blob before and after is recorded; the second equals `HEAD:shim/gh` of the landed commit it was placed from.
  - [ ] R-30: the time of the placing is recorded, in UTC to the second.
- **Test Expectations:** none; this is a live step.
- **Anchors:** D38, D39

### T30 — Repeat the live checks on the changed shim

- **Files:** none in this repository
- **Type:** infra
- **Depends on:** T29
- **Delivery:** `reuse-live`
- **What:** The lead makes R-30's repeats, with the maintainer's login still in place. None needs a step of his.
- **Reaches:** the deployed shim, against real GitHub and 1Password.
- **Acceptance Criteria:**
  - [ ] R-30, R-28: the check command passes on the deployed shim, dated after T29's placing, with the cross-call record and the full HEAD commit of its checkout.
  - [ ] R-30 (`LT-5`): with an expired stored token and a failing helper, `gh` does not start and the record shows `mint-failed`.
  - [ ] R-30 (`LT-5`): with a well-formed, unexpired stored token that GitHub rejects, `gh` reports the error and prints no `User`; the real binary prints `User`, as the control. The record shows `reused`.
  - [ ] R-38: each seeded file is removed afterwards, and the removal is recorded.
  - [ ] R-30 (`LT-10`(1)): of two calls made in the lead session from repository B's clone, the second is recorded `reused`, names the throwaway repository and lists only it.
- **Test Expectations:** none; this is a live run. An inconclusive result is re-run, never counted as a pass. A failed repeat stops T22, and the shim is rolled back as T29 states.
- **Anchors:** D38, D39

## Tasks of the 2026-12-24 plan that still stand

T16 to T20 are done and are not re-planned. The state below was read on the build's task on 2026-12-28.

| Task | State | What it now also needs |
|---|---|---|
| T21, attended checks | Partly done. Recorded: `LT-2`, `LT-4`, `LT-5`, S5, `LT-6` rows 1 to 11 and 15, `LT-7`'s attended half, `LT-9`, `LT-10`, S7's command, and most R-25 probes | T28 first (R-38). **No record found, so still due:** the first-step probe, S4's pre-removal control and the found-login report; `LT-6` rows 12 to 14, where `--bare` showed no result; the harness-write probe; `LT-3`; the closing check that every row has a result. All can run on either shim, so they need not wait for T27. Recorded results stand, apart from the repeats in T30 |
| T22, removal of his login (`MG-3`) | Not started | T30: each repeat has **passed**, not only been recorded, before the removal's time (R-49) |
| T23, `DEF-1` | Done: above the line, and he chose reuse | Nothing |
| T24, the run with nobody present (`MG-4`) | Not started | The pre-start record also cites the pass of R-28's command on the changed shim and the pass of `LT-10`'s repeat (R-31). At least one `minted` line falls inside the run; its landing steps may run on a reused token (R-36). If the run starts on a stored token, its first mint can come up to 50 minutes in, and S6's read more than an hour after that |
| T25, close-out | Not started | Nothing |
| T26, `LT-7`'s one-day half | Not started | The day begins after the **changed** shim passed R-28's command. `reused` lines are left out of the count (R-32). See SG-8 before reading the figure |

## Maintainer gates

| Gate | What it covers | Asked before | What the ask carries |
|---|---|---|---|
| `MG-5` | Placing the changed shim, and rolling it back if a repeat fails | T29 | It reaches every running session at its next `gh` call. The hook and the `sigil` binary do not change. Bolt's walk is recorded |

`MG-3` and `MG-4` stand as the 2026-12-24 plan writes them, each its own ask.

## Decisions

| ID | Decision | Rationale | Canon anchor |
|---|---|---|---|
| D36 | T27 is one task and one landed commit: shim, check command, tests, documents, and the re-locked documents already on the branch. It is the named convergence. | The landed tests assert a mint per call, so the shim alone turns `just check` red, and the new tests alone do too. The spec has a test change with the requirement it tests, in the same change. | spec `## Decision levels`, the `*_test.go` row; dev-loop `<slicing>`, "Every commit on main builds" |
| D37 | No separate test-plan or edge-test task. Inside T27 the edge-test author, not the builder, changes the `TP-S` tests, working from the spec before the shim changes. `TP-S13`, "each call mints", is retired, and reuse takes a new unused id. `TP-S12`, `TP-S14` and `TP-S22` keep their ids. | The ways in are unchanged and R-16's Acceptance list already states every case, so a second test plan would restate it. A separate task could not land green (D36). The separate author is kept. | dev-loop `<tests>`, "Edge tests are a separate author's" |
| D38 | Order: the runbook, then the placing, then the repeats, then T22. Tasks T29 and T30 are one attended sitting, and T30 is where they converge. | One `LT-5` state needs his login as its control and cannot be run after the removal. T29 alone leaves every session on a shim not yet checked live. | spec R-38, R-49; V-Reversibility |
| D39 | No toggle. Placing the file is the switch, and placing the old one is the rollback. | Nothing is exposed before T29, and the rollback is as fast as a toggle would be. This replaces D28's "all planned pull requests land before T20": T27 lands through the shim now deployed. | dev-loop `<slicing>`, on toggles; spec `## Decision levels`, "How sigil's own changes land once the wiring is deployed" |
| D40 | `NO-TASK`: a lock, clean-up of expired files, minting ahead, a retry after a 401, or a setting for the 50 minutes. Reason: the spec rules each out. | — | spec `## Out of scope`; Frame `FD-8`, Rejected |

## Sequencing

- **Order:** T27 and T28 side by side, then T29, T30, T22, T24, then T25 and T26. T21's remaining checks run any time after T28 and end before T22.
- **Critical path:** T27 → T29 → T30 → T22 → T24 → T26. T26 needs a full UTC day after T24.
- **Review gates:** T27 changes a control on a credential boundary, so it gets a code review and Warden's security review before it lands, plus the lead's pull-request reads (D22). Bolt walks the runbook before `MG-5`.
- **While T27 is landed and T29 is not:** the check command on `main` fails `byte-compare` against the deployed older shim. That is expected. Run it from a checkout of `444b9626eb3f0355636b7bd331719c25d9627da1` if it is needed.
- **First real use:** T30, attended, on the throwaway repository. Runs with nobody present stay off until T24.

## Test surface

- **In `just check`:** the shim and check-command suites, unit and edge.
- ***macOS runtime*:** the three `SHELLOPTS` tests and the exported-function test, read with `-v`. CI does not show a skip.
- **Live:** the repeats at T30, then T21's remainder and T24.
- **Not run here:** no build, test or gate was run in writing this plan.

## Release binding

- **Release:** none; the shim is placed by hand at T29.
- **Branch:** a worktree branch from this plan's commit; one pull request, one commit carrying the task number, rebase-merged by the lead.
- **Gate:** `just ci` green locally, `ci (ubuntu-latest)` and `ci (macos-latest)` green, and D22's reads.

## Spec gaps surfaced

None blocks T27 to T30, and none is filled by a task.

| ID | Gap | Level | Recommendation |
|---|---|---|---|
| SG-8 | **R-32's figure will probably raise a false alarm.** It divides all 1Password usage by `minted` lines, and git's own mints are in the usage. Reuse cuts the shim's mints but not git's. At 2 reads per mint and the Frame's estimate of 52 git mints a day, the figure passes 3 on any day with fewer than 104 shim mints. One repository mints at most about 29 times a day. A figure above 3 is what re-opens `DEF-1`. | 3, before T26 | Ask the maintainer to judge that day by its total reads against the 700 line, and to record the divided figure without letting it re-open `DEF-1` by itself. |
| SG-9 | R-11 puts the path in single quotes. If `HOME` holds a single quote, the printed command is broken. | 5 | Leave it as written; note it at the spec's next touch. |
| SG-10 | R-28 does not say what happens when the stored-token file cannot be deleted, for example when the path holds a directory. | 5 | Exit 1 on `pin-canary`. It fails closed, and it fits that item's "Anything else fails". |
| SG-11 | R-50 runs `MC-1` whenever "the wiring is replaced", and does not say whether a changed shim counts. The intake's definition of wiring can be read to include it. | 5 | Make one `MC-1` run after T30, recorded on its standing task. |
