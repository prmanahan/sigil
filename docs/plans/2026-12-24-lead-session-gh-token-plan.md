---
plan: lead-session-gh-token
status: active
author: Wyrd
task: "#4741 in the maintainer's tracker"
epic: "#4734 in the maintainer's tracker"
form: full
base: 148b6480274b191a5caaec3fc75f2722c6defdef
supersedes: docs/plans/2026-11-25-lead-session-gh-token-plan.md
specs:
  - path: docs/specs/lead-session-gh-token.md
    spec_version: "c9de4b2d6e6087d1283c214e38f64322828dafa0 blob f2d423e114027f0390b14bb7ad10c93ab2ad7529"
---

# Plan: Narrowed GitHub token for lead sessions' `gh` work, re-cut

## Purpose

This plan carries the locked spec `docs/specs/lead-session-gh-token.md` (lock commit `c9de4b2d6e6087d1283c214e38f64322828dafa0`, blob `f2d423e114027f0390b14bb7ad10c93ab2ad7529`) from what is already on `main` to done: unattended agent sessions open and merge pull requests on their own repository without the maintainer, at least privilege.

**It supersedes `docs/plans/2026-11-25-lead-session-gh-token-plan.md`**, which was cut against the spec before its amendment. No task in that plan is dispatched any more. The old file stays in place, because landed tests, `shim/check-gh-shim` and `CLAUDE.md` cite its decisions (D20).

**Form.** Full form. Task and decision numbers continue the old plan's, from `T16` and `D20`, so an old `T12` or `D16` cited in code still means one thing. `R-N` is the spec's requirement id. `FD-n`, `LT-n`, `KG-n`, `RR-n`, `ED-n`, `DEF-1`, `MC-1` and `RISK-x` keep the Frame's meaning. `MG-n` is a maintainer gate and `SG-n` a spec gap, both defined here.

**Read with it.** The spec; the Frame `docs/intent/lead-session-gh-token-frame.md`, whose locked blob is the one the spec pins (`29d1dcfb1af368cb7a85b23b43e0b1e27f14d48d`); and the intake `docs/intent/lead-session-gh-token.md`.

## State of the trunk

Read at the base commit from files, git objects and the task's record. No build, test or gate was run in authoring.

| Delivery | On `main` at | Requirements | State under the amended spec |
|---|---|---|---|
| Landing mint: `token_landing.go`, `main.go#dispatchToken`, their tests | `95314d3` | R-1 to R-7 | Stands. No requirement text changed |
| `gh` shim: `shim/gh`, `shim_*_test.go` | `b51993e` | R-8 to R-24, R-39 | The script stands. One new R-9 test is missing (T17) |
| S7's command: `shim/check-gh-shim`, its tests | `a828950` | R-28 | Stands. The amendment changed when it runs and what is recorded, not what it does |
| README setup and reversal | `1254657` | R-27 | Reopened: it documents the retired `~/.zshrc` line (T18) |

**What the amendment changed**, by comparing each requirement's block in the prior and the current text (39 blocks before, 42 now):

- **New:** R-45, R-49, R-50.
- **Changed:** R-8, R-9, R-22, R-23, R-25, R-26, R-27, R-28, R-30, R-31, R-35, R-36, R-38.
- **Unchanged:** the other 26.
- **Retired, and planned by no task:** R-40 to R-44 and R-46 to R-48. Neither `shim/gh` nor any Go file on `main` holds code for them.

**Changed requirements whose landed work already meets the new text**, read from code and tests:

- R-8: only the shim directory's rule was re-worded; the script is untouched.
- R-9's state-file and clock rules: `TestShim_L1_ClockOutputThatIsNotDigitsIsRefusedBeforeArithmetic` and `TestShim_L1_LeadingZeroIsRefusedWithItsClassLine` (`shim_function_test.go`).
- R-22's and R-23's FIFO and symbolic-link cases: `TestShim_R21_RecordPathThatIsNotAPlainFileIsRefused`, `TestShim_R23_MarkerPathThatIsNotAPlainFileIsRefused` and their controls (`shim_nonregular_test.go`).

**Changed requirements that need work:**

- R-9: the test that reconciles `shimPostCaptureCommands` with the shim's text does not exist (T17).
- R-27, with R-25's entry text and R-26's guarded edit: the README (T18). `CLAUDE.md` also still describes a monthly run that is now `MC-1` (R-50).
- R-25, R-26, R-30, R-31, R-35, R-36, R-38, R-45, R-49, R-50: live or on the task (T19 to T26).

**Two landed criteria have no recorded evidence.** The range was all 158 entries on the build's task, and the same search found other known entries.

- The spec has the builder record exactly three *macOS runtime* test names, and the lead read their `-v` output. The tests exist; no record names them. T17 closes this.
- R-5's skip-gated test exists and has no recorded run with 1Password. T20 closes this.

**The re-lock of 2026-12-24** came after the reading above, and this plan is re-pinned to it. The live ids are the same 42. It reaches the tasks as follows:

- R-9: the exported-function criterion now says what `TestShim_L1_ExportedFunctionCannotReplaceACommandWhileTheTokenIsInScope` asserts, so the landed test meets it as it stands. R-10, R-13 and R-39 changed in wording or citation only. No landed task is reopened.
- `shim/gh` changed in comments only, so its blob is now `c5002fcbd302c6a66f4700ddb864b7fcbfdce20a`. T20 places that file (D27).
- R-50 item 3 gains a read-back of the deployed `sigil-helper`, due from 2026-12-24 and so before `MC-1` begins (T20, D32).

**Live state**, read on 2026-12-24:

- The deployed shim file has the same git blob as `shim/gh` at the base, `14b3ed83a117c26ce6dbab567b47a07897d401a9`. That is no longer the landed file.
- Neither `~/.zshrc` nor the user-level harness settings names its directory, so no session reaches it.
- The kept prior `sigil` binary is present. Its hash was not re-read here.

## Not planned

None. The spec set has one member, `docs/specs/lead-session-gh-token.md`, enumerated with `git ls-files -- 'docs/specs/*'`. It passes both limbs of the lock test: the tag resolves to `c9de4b2d6e6087d1283c214e38f64322828dafa0`, and `git diff --quiet` against the tag exits 0.

## Not covered

None. The coverage map gives each of the 42 live ids an owner.

## Unwired tasks

None. T17 adds a test of the shim that `just check` already runs in place. T16, T18 and T19 are documents. T20 to T26 are live steps and records.

## Maintainer gates

Each needs the maintainer's own go when it is reached. The spec's approval covers none of them, and one go never covers another.

| Gate | What it covers | Asked before | What the ask carries |
|---|---|---|---|
| `MG-1` | The first live run: the attended sitting, T20 and T21 | T20's first live step | Bolt's walk of the amended runbook (R-38) |
| `MG-2` | Deploying the shim, then the `SessionStart` hook entry | T20 places the shim, and again before the hook entry (D24) | R-27's blast radius: every session on the Mac. SG-4's volume note |
| `MG-3` | Removal of his `gh` login | T22's removal step, which he types | What the removal stops, for each user of the login found (R-49) |
| `MG-4` | Each run with nobody present, a re-run included | Every such run | R-31's pre-start record. For the first later run, also the two parts the spec's starter row leaves open: what a later run records beyond its first entry, and how a failed landing reaches him |

**Notice.** The shim, the hook and the login's removal reach every session on the machine. T20 and T22 each send a notice to the uberpuck coordinator session before the act, and record that it was sent. The notice informs; it is not a go.

## Coverage map

| Requirement | Owner | Also cited by |
|---|---|---|
| R-1 to R-4 | D21 (landed) | — |
| R-5 | D21 (landed) | T20 (the skip-gated run) |
| R-6, R-7 | D22 | T21 (R-7's untracked variant) |
| R-8 | D21 (landed) | — |
| R-9 | T17 (the reconciliation test) | D21 (the rest, landed) |
| R-10 to R-12, R-15 to R-24, R-39 | D21 (landed) | — |
| R-13, R-14 | D21 (landed) | T17 (the recorded names and the `-v` read) |
| R-25 | T21 | T18 and T20 (the entry's text) |
| R-26 | T20 | — |
| R-27 | T18 | T20 (deploy order) |
| R-28 | T21 (the S7 run) | D21 (the command, landed) |
| R-29 | D22 | — |
| R-30, R-34, R-37, R-45 | D23 | T20 to T26, each its own rows |
| R-31 | T24 | — |
| R-32 | T26 | — |
| R-33 | T23 | — |
| R-35 | T25 | — |
| R-36 | T24 | T21 (S4's pre-removal control; S5 if carried there) |
| R-38 | T19 | T20 (the walk) |
| R-49 | T22 | T21 (the found-login report); T24 (the measured reading, which decides "met") |
| R-50 | T20 (the standing task, and the wrapper read-back until the entry is placed) | D32 (the monthly runs) |

## Tasks

### T16 — Test plan, re-cut from the amended spec

- **Files:** `docs/plans/2026-12-24-lead-session-gh-token-test-plan.md` (new)
- **Type:** test
- **Depends on:** None
- **Delivery:** `test-plan`
- **What:** Glitch re-cuts the test plan from the amended spec and the Frame, before any build task. For the landed ways in it traces each amended criterion to the landed test that covers it, by test name only. For the hook, the login's removal and the run with nobody present it states the observable, the positive control and the result that counts as inconclusive.
- **Reaches:** nothing runnable. It is the input to T17, T19 and T21.
- **Acceptance Criteria:**
  - [ ] The test plan is on `main` at `docs/plans/2026-12-24-lead-session-gh-token-test-plan.md`, before T17 or T18 is dispatched (D26). It is pinned to the locked spec's blob, `f2d423e114027f0390b14bb7ad10c93ab2ad7529` since the re-lock of 2026-12-24.
  - [ ] It says it supersedes the 2026-11-25 test plan, and every `TP-` id cited in a landed test keeps its meaning; a new scenario takes an unused id (D26).
  - [ ] Each gate criterion of R-9, R-22, R-23 and R-28 maps to a landed test's name or to T17. One that maps to neither is reported to the lead as a finding, and is not written up as a scenario for a task that does not exist (D25).
  - [ ] It gives each live criterion of R-25, R-26, R-28, R-36, R-45 and R-49 its observable, its control, and what makes it inconclusive (D23).
  - [ ] It names no repository B, no absolute path under a home directory and no tracker activity id (D22).
- **Test Expectations:** none; this task writes no tests.
- **Anchors:** D22, D23, D25, D26

### T17 — Reconcile the shim's post-capture command list

- **Files:** `shim_function_test.go`; `CLAUDE.md` (the test counts, and a line in the shim section). `shim/gh` is not expected to change.
- **Type:** backend
- **Depends on:** T16
- **Delivery:** `shim-list-check`
- **What:** Adds R-9's reconciliation test: it derives, from the shim's text, every command run after the token capture, and fails when `shimPostCaptureCommands` misses one or when one runs without the `command` prefix. The same pull request closes the missing *macOS runtime* record.
- **Reaches:** the tracked shim, run in place by `just check`. No new surface.
- **Acceptance Criteria:**
  - [ ] R-9, "That list, reconciled": the derivation includes the names inside the shim functions called after the capture. It passes on the tracked shim.
  - [ ] R-9: it excludes, by a closed list in the test, exactly `:`, `exec`, `exit`, `export`, `set`, `fail_recorded`, `not_regular`, `record` and `record_or_warn`. A name run through `command`, and `command` itself, count.
  - [ ] R-9: a temporary copy of the shim that adds a command absent from the list inside `record` fails the check, and so does a copy that drops a `command` prefix inside `record`.
  - [ ] R-13, R-14: the task record holds exactly three *macOS runtime* test names, and the lead's anchored `-v` read passes as the spec's "Where each criterion runs" states it.
  - [ ] R-9: the lead reads the top-level `--- PASS` line of `TestShim_L1_ExportedFunctionCannotReplaceACommandWhileTheTokenIsInScope` on macOS at the same read.
- **Test Expectations:** The derivation is a check on a credential boundary, so it fails closed: shell syntax it cannot parse is a failure, not a skip. Cover a command in a pipeline, after `&&`, inside `$( )`, inside a subshell and in a `case` arm. It reads text, so it runs on both CI platforms. Mutation target: the derivation's decision logic, by convention only (D31). If the tracked shim fails the check, stop and report it: a change to `shim/gh` alters a control surface and the deployed copy. Size anchor: `shim_function_test.go` landed at 210 lines in `b51993e`. Expect 1 agent run.
- **Anchors:** D21, D22, D25, D31

### T18 — README and `CLAUDE.md` on the hook route

- **Files:** `README.md` (the `gh` shim section, and two stale lines under Commands and Development); `CLAUDE.md` (shim section, `check-gh-shim` section, control surfaces); the `status` lines of the two 2026-11-25 plan files (D20)
- **Type:** infra
- **Depends on:** T16
- **Delivery:** `readme-hook-route`
- **What:** Replaces the `~/.zshrc` line with the user-level `SessionStart` hook entry throughout the README's setup, deploy, reversal and blast-radius text. Updates `CLAUDE.md` where it names the monthly run, the wiring, or the control surfaces. It also corrects two README lines the landing mint made stale.
- **Reaches:** nothing runnable. It is the deploy and reversal reference for T19 and T20.
- **Acceptance Criteria:**
  - [ ] R-27: the README section holds each of the items R-27 lists, read by the lead item by item at the pull request: placing the shim, setup, deploy order, reversal order, a fault in the shim alone, settings edits, blast radius, and reading. It holds no token or secret value.
  - [ ] R-27: the section tells nobody to add a line to `~/.zshrc`, and it does not say that nothing falls back to the maintainer's login. A session the route misses runs the real `gh`.
  - [ ] R-25 (lead-run at the pull request): the documented entry holds one command, the append with `>>`. The line it writes keeps `$PATH` unexpanded. The entry carries no matcher, no test on the directory, the repository or the shim, and names no `gh`, `sigil` or `sigil-helper` outside the shim directory's path.
  - [ ] R-25, R-27: the documented shim directory meets R-25's placement rules, and its path is written with `$HOME` or a placeholder.
  - [ ] R-26, R-27: the guarded edit is documented for both the addition and the removal, and the README never tells anyone to restore the whole settings file.
  - [ ] R-50: `CLAUDE.md` names `MC-1` where it now names a monthly run, and lists the hook entry as a control surface (spec `## Constraints`, "Control surfaces").
  - [ ] R-5: the README's Development section says three tests skip without 1Password, and names what the third covers.
  - [ ] R-4: the README no longer calls `--rate-limit-only` the one form that checks GitHub's grant; `--landing` checks it too.
- **Test Expectations:** No tracked test: the lead's ruling, carried in the spec, adds no static check of the entry's shape. The author runs the documented command once with `CLAUDE_ENV_FILE` naming a scratch file that already holds a line, and quotes the file in the report. It should show the old line intact and `$PATH` unexpanded, after JSON and shell quoting are both undone. Size anchor: `1254657` added 61 README lines. Expect 1 agent run.
- **Anchors:** D20, D22, D27

### T19 — Amended runbook on the task

- **Files:** none in this repository; the runbook goes on task #4741 in the maintainer's tracker
- **Type:** infra
- **Depends on:** T16, T18
- **Delivery:** `runbook`
- **What:** The lead has R-38's amended runbook written from the spec, the README and the test plan. It covers the attended shim run, the login's removal and the run with nobody present. It starts from the 2026-12-03 runbook, but takes no reading from it that D27 does not keep.
- **Reaches:** nothing runnable. It is the walk-through for T20 to T24.
- **Acceptance Criteria:**
  - [ ] R-38: the task holds the runbook, with Pre-checks, Steps, Post-checks and Rollback, dated before T20's recorded start.
  - [ ] R-38: Pre-checks hold the B pre-check, the workflow-write read, R-37's SHA-256, and `LT-8`'s empty-secret-lists check read in the web interface.
  - [ ] R-38: it says the maintainer types every mint whose token prints at his terminal, the B pre-check mint included.
  - [ ] R-38, R-49: Steps hold the removal with its command, its full-pass rule, branches (a) and (b), the web evidence for each prefix, its place in the order, and the measured reading as each run's first step.
  - [ ] R-27, R-38: Rollback holds R-27's reversal order, with no re-login.
  - [ ] R-36, R-38: Steps write every `gh pr merge` in the covered form T24 states, and place T24's merge soon after its pull request is opened, before S6's wait.
  - [ ] R-25: Steps hold each of R-25's probes with its positive control, and count a wiring check only from a newly started session with no `PATH` or marker set by hand.
- **Test Expectations:** none. The runbook also marks each gate `MG-1` to `MG-4`, both coordinator notices, and which steps the maintainer types (D24).
- **Anchors:** D23, D24, D27

### T20 — Pre-checks, then deploy the shim and the hook entry

- **Files:** none in this repository. Outside it: the shim directory, the install-time real-`gh` path, one entry in the user-level harness settings
- **Type:** infra
- **Depends on:** T17, T18, T19
- **Delivery:** `attended-shim-run`
- **What:** The first half of the attended sitting, behind `MG-1` and `MG-2`. Bolt walks the runbook, the pre-checks are read, the coordinator is told, the shim is placed, and the hook entry goes in last by R-26's guarded edit. `MC-1`'s standing task is opened when the entry is placed. T20 starts only when T21 can follow in the same sitting (D29).
  - **Live state.** Every session on the Mac started after the entry runs `gh` through the shim. Sessions already running are unchanged.
  - **Rollback.** R-27's reversal order: the hook entry first. A running session keeps the prepend until it ends.
- **Reaches:** the deployed shim, in every newly started session on the Mac.
- **Acceptance Criteria:**
  - [ ] R-38: Bolt's walk and the maintainer's go for `MG-1` are recorded before the first live step.
  - [ ] R-5 (skip-gated): one passing run of `TestCLI_Landing_LeakScan_TokenOnStdoutOnly` with both variables set is recorded, by result only.
  - [ ] R-30: the installed `sigil` binary's SHA-256 matches the placement entry recorded on 2026-12-22, whose source commit is `cbd6329477b341982c0357cc229fa7803a8e3dae`. A mismatch stops the task (D27).
  - [ ] R-37: the prior binary exists at its recorded path with its recorded SHA-256.
  - [ ] R-30: `LT-8`'s lists, the installation's workflow write, and the B pre-check are each read again and recorded.
  - [ ] R-34: the maintainer's dated confirmation that the usage output carries no secret is recorded before T21 uses a figure.
  - [ ] Decision-levels row "How sigil's own changes land once the wiring is deployed" (R-50's own mint depends on it too): the maintainer's read of the personal installation's repository selection is recorded.
  - [ ] R-27: the shim and then the hook entry go in, each after the maintainer's go for it (`MG-2`), in R-27's order. The coordinator notice is recorded before the shim is placed.
  - [ ] R-27, R-28: the shim placed is the landed `shim/gh`, not the copy already on the Mac. Before the entry goes in, the deployed file's git blob is recorded and equals that of `shim/gh` at the HEAD it was placed from (`c5002fcbd302c6a66f4700ddb864b7fcbfdce20a` at the re-lock).
  - [ ] R-25 (as deployed): the entry's text passes the same read T18 made of the documented one, and it sits after the entries already there.
  - [ ] R-26: the guarded edit's copy, candidate, byte-identical re-read and rename are recorded, then the three checks after it. A new session's first Bash command, `command -v gh`, prints the shim's path, and its env file holds the prepend. A failed new-session read removes the entry and stops the build on R-25.
  - [ ] R-26: the permission rules containing `sigil` are the same before and after, in both places R-26 names, and the seeded control is found.
  - [ ] R-50: when the entry is placed, the build's task holds a wrapper read-back (item 3), with its date and result, no more than one month old, and one for each replacement of the wrapper.
  - [ ] R-50: `MC-1`'s standing task is open, in progress, with its due date first in its title.
- **Test Expectations:** none; this is a live step.
- **Anchors:** D23, D24, D27, D28, D29, D30, D32

### T21 — Attended live checks, with his login in place

- **Files:** none in this repository
- **Type:** infra
- **Depends on:** T16, T20
- **Delivery:** `attended-shim-run`
- **What:** The second half of the sitting. A lead session newly started in a clone of the throwaway repository runs every live check that must precede the login's removal. `LT-3` runs attended, outside the shim, from an untracked patch on a throwaway checkout. No probe uses the user-level settings file.
- **Reaches:** the deployed shim in a lead session, against real GitHub and 1Password.
- **Acceptance Criteria:**
  - [ ] R-25 (`LT-6`): `FD-6`'s Observable is recorded for every session and agent it lists, for the maintainer's terminal, for each other spawn path his sessions use, and for the `--bare` and `--no-session-persistence` sessions.
  - [ ] R-25: each probe the spec lists has a result, or "not run" with its reason: numbering base and position; a non-zero hook exit; `disableAllHooks`; settings that do not parse; a harness write; `claude -p`; the paths outside Bash.
  - [ ] R-25: the first-step reading's probe is recorded from a session the maintainer started by hand and left, as the first run will be.
  - [ ] R-25: each miss takes the route R-25 gives it. A miss on a listed path or at the terminal stops the build.
  - [ ] R-30: dated results are recorded for `LT-2` to `LT-6`, `LT-7`'s attended half, `LT-9` and `LT-10`, the last only after the B pre-check. `LT-5` and `LT-10` run with his login in place.
  - [ ] R-30, R-36: `LT-2`'s merge uses the covered form T24 states, and the record says whether it ran with no prompt.
  - [ ] R-7: `LT-3`'s patched build is never committed or deployed, and its deletion after the run is recorded.
  - [ ] R-34: `LT-7`'s usage entries hold numbers and times only.
  - [ ] R-28: S7's command exits 0, with its first pin-canary output, the full HEAD commit of its checkout, and the cross-call record showing the `cd` in an earlier Bash call.
  - [ ] R-36, R-45: S4's pre-removal control is recorded. The real binary prints `User`, and the record says whether the transcript keeps stderr apart.
  - [ ] R-49: at that control the found-login report is sent in the session and as a macOS notification, with the command's exit status and the maintainer's timed note that it appeared.
  - [ ] R-30: a failed `LT-9` or `LT-10` takes the level-3 route its row names before T22 starts.
- **Test Expectations:** none; this is a live run. An inconclusive result is triaged and re-run, never counted as a pass. Split the run by check group and record each group as it finishes.
- **Anchors:** D23, D24, D29

### T22 — Remove the maintainer's `gh` login

- **Files:** none
- **Type:** infra
- **Depends on:** T21
- **Delivery:** `login-removal`
- **What:** The maintainer's own step at his terminal, outside any Claude Code session, behind `MG-3`. It is one-way: nothing in this work logs him in again, so every check that needs the login is recorded first. The lead records.
  - **Live state.** Any `gh` that does not go through the shim fails from here on, in every session, script and job that used his login.
  - **Rollback.** None for the removal. A broken shim is fixed by the maintainer opening and merging that one pull request in GitHub's web interface.
- **Reaches:** nothing new. It closes the fall-through onto his login.
- **Acceptance Criteria:**
  - [ ] R-49: every live check R-49 orders before the removal has a recorded result dated before it.
  - [ ] R-49: the token-type prefix, and each other user of the login (credential helpers, scheduled jobs, start-up files, exported tokens, other machines), is recorded before the removal and put to the maintainer with what it stops.
  - [ ] R-50: `MC-1`'s standing task exists, in progress, with its due date first in its title, before the removal is recorded.
  - [ ] R-49: the coordinator notice and the maintainer's go (`MG-3`) are recorded before the command.
  - [ ] R-49: the record holds the time, the command, its exit status, its stdout and stderr in full, and `gh --version`. The outcome is classified as full pass, branch (a) or branch (b), with that branch's steps and web evidence.
  - [ ] R-49: a prefix with no web evidence, in branch (a) or (b), is recorded as not met and raised to the maintainer.
  - [ ] R-49: the state of the parked work to narrow the credential helper's grant is recorded with the removal.
- **Test Expectations:** none; this is a live step. The removal is not "met" here: T24's measured reading decides that.
- **Anchors:** D23, D24

### T23 — Evaluate `DEF-1`

- **Files:** none in this repository. The load-count script lives in the maintainer's research store
- **Type:** infra
- **Depends on:** T21
- **Delivery:** `unattended-run`
- **What:** The lead has the load-count script amended to R-33's window, runs it, and evaluates `DEF-1` from `LT-7`'s attended half. It can run beside T22.
- **Reaches:** nothing runnable. It is an input to T24's pre-start record.
- **Acceptance Criteria:**
  - [ ] R-33: the window is the 15 whole UTC days before the evaluation day, and each call is dated by its own entry timestamp.
  - [ ] R-33: the task holds the per-day counts, the peak, `LT-7`'s reads per mint, the projected daily reads, the result against the 70% line, the script's content hash and the quoted match rule.
  - [ ] R-31 item 2: at or above the line, or with a median mint time over 10 seconds, the maintainer's choice of `DEF-1`(a) or (b) is recorded.
- **Test Expectations:** One day's count is checked by hand against that day's transcripts before the total is used, and a day known to hold calls counts above zero.
- **Anchors:** D23

### T24 — The run with nobody present

- **Files:** none in this repository
- **Type:** infra
- **Depends on:** T22, T23
- **Delivery:** `unattended-run`
- **What:** The goal's proof, behind `MG-4`. The maintainer starts a session by hand in a clone of the throwaway repository. Its first step is the measured reading. The pre-start record is written, he gives his go and leaves, and the session lands a pull request through the shim. It carries S5's workflow change if T21 did not.
  - **The merge command.** The maintainer's harness settings let a session merge its own pull request with no fresh go, under set conditions. The form that meets them here is `gh pr merge <branch name> --repo <owner>/<repo> --rebase --match-head-commit <sha>`. This session uses exactly that form. `--auto`, or a pull request named by number, falls outside it.
  - **Its limit in a long run.** The push or the pull request's creation, and the commit merged, must still be visible in the session's transcript. If compaction drops them, the form is no longer covered. So the session merges soon after it opens the pull request, and the wait for S6's read comes after the merge.
  - **Not yet measured:** whether the covered form runs with no prompt. This plan's own pull request gives the first reading, and T21 gives one in the throwaway repository's clone, through the shim (D24).
- **Reaches:** the deployed shim in an unattended lead session.
- **Acceptance Criteria:**
  - [ ] R-49, R-45: the session's first step is R-45's exact command. It exits non-zero, prints no `User`, and shows `gh`'s prompt to log in. Only then is the removal met.
  - [ ] R-31: the pre-start record's first entry is that reading. It cites items 1 to 5 and 7, or the substitute `FD-11` names, and it is dated, to the second, before the session's first landing step.
  - [ ] The spec's row on the classifier (R-36, S4 "with no prompt"): before the start, the task holds a reading that the covered form ran with no prompt. If the latest reading shows it refused, the task holds the maintainer's answer instead.
  - [ ] R-31: the maintainer's go for this run (`MG-4`) is recorded, and the run's record cites the pre-start record and its own start time to the second.
  - [ ] R-36, S1 and S4: the launch, `command -v gh`, each landing step's exit status and time, the matching `narrowed` lines, both `gh api user` reads through the shim, GitHub's attribution to the App's bot, and the real binary at the maintainer's terminal are recorded.
  - [ ] R-36, S6: a shim read more than one hour after the run's first mint exits 0.
  - [ ] R-36, S5: recorded here or at T21, with the live workflow-write read.
  - [ ] R-49: a found login stops the run, is reported in the session and as a macOS notification, and sends the work back to T22.
- **Test Expectations:** none; this is a live run. The run lasts over an hour because of S6.
- **Anchors:** D23, D24

### T25 — Close out the throwaway repository

- **Files:** none
- **Type:** infra
- **Depends on:** T24
- **Delivery:** `close-out`
- **What:** The maintainer deletes the throwaway repository in GitHub's web interface, after S4's and S5's evidence is copied out. If T24 failed, the lead's report says which branch applies: a fix in hand keeps the repository for one re-run, and otherwise it is deleted now.
- **Reaches:** nothing runnable.
- **Acceptance Criteria:**
  - [ ] R-35: the evidence copy, the deletion and GitHub's 404 are recorded in that order, before the task is marked done or cancelled.
  - [ ] R-35: after a failed run, the report names the branch taken.
  - [ ] R-37: the prior binary's file exists until the last of S1 and S3 to S7 has a recorded pass.
  - [ ] R-30: every row has a dated result except `LT-7`'s one-day half.
- **Test Expectations:** none; this is a live record.
- **Anchors:** D23

### T26 — `LT-7`'s one-day half

- **Files:** none
- **Type:** infra
- **Depends on:** T24
- **Delivery:** `close-out`
- **What:** The lead records the first full UTC day of running, from the record file and the maintainer's usage reading. The build's task stays open until this entry exists.
- **Reaches:** nothing runnable.
- **Acceptance Criteria:**
  - [ ] R-32: the day is the first UTC day that begins after T24 passed and after the deployed shim passed R-28's command, and that holds a `minted` line.
  - [ ] R-32: the entry holds the date, the `minted` count, the reported usage, the implied reads per mint, and whether the UTC day matches the account's reset, with its time.
  - [ ] R-34: the reading is taken after 24:00 UTC, and also just before the account's reset where that is not 00:00 UTC. Entries hold numbers and times only.
  - [ ] R-32: a figure above the shim's constant, or a reset mismatch, is reported to the maintainer.
- **Test Expectations:** none; this is a live record.
- **Anchors:** D23

## Decisions

| ID | Decision | Rationale | Canon anchor |
|---|---|---|---|
| D20 | This is a new plan file. The 2026-11-25 plan and test plan stay where they are. T18 sets both to `status: archived`, naming the file that supersedes each; nothing else in them changes. Their `D14` to `D19` keep governing the landed code that cites them. Numbering here starts at `T16` and `D20`. | Tests, `shim/check-gh-shim` and `CLAUDE.md` cite the old files and ids, so deleting them would dangle those citations, and re-using a number would give it two meanings. | P-PreserveDecisionSpace, "Amend, don't erase"; P-AgentPrimarySource, on checking an identifier scheme for collision |
| D21 | Landed and standing: R-1 to R-5, R-8, R-10 to R-24, R-39, R-9 apart from T17's test, and R-28's command. Their tests stay green at every landing. No task rewrites them. | Their text is unchanged, or the landed code and tests were read against the new text (State of the trunk). | P-MinBlastRadius; V-Maintainability |
| D22 | Read by the lead at every pull request of this feature, this plan's own included: R-6 over the diff from its base `a2574b4` to the head; R-7; the spec's "Public repository" search with its control; and R-29's three searches with theirs, since repository B is already chosen. A pull request that touches the shim or its tests also gets the *macOS runtime* `-v` read. Fixture tokens follow the spec's "Fixture tokens" constraint. | The spec tags these lead-run at the pull request. | spec R-6, R-7, R-29; spec `## Constraints` |
| D23 | R-30, R-34, R-37, R-45 and the live halves of R-25, R-36 and R-49 are constraints across T20 to T26. Each task writes its own rows on the build's task, and T25 checks R-30 complete apart from T26's row. | Their criteria fall at several live steps, and some must precede the login's removal while others must follow it. | spec R-30, "A row with no recorded result is the observable failure"; P-InstrumentBefore |
| D24 | `MG-1` to `MG-4` are separate asks. Inside `MG-2` the maintainer is asked once for the shim and again for the hook entry, with one test call of the placed shim between them. T20 and T22 notify the uberpuck coordinator first. The harness classifier goes to him only if a reading shows it still refuses the covered merge form (T24). | He took the split form on 2026-12-03, and the placed shim reaches no session until the hook is in. The covered form should need no go, but no reading shows that yet. The settings live outside this repository, so a refusal is his to answer, and an early reading leaves him time. | spec `## Decision levels`, level-3 rows; the lead's brief for this plan |
| D25 | No new edge-test task. The landed edge tests already drive each way in once: `sigil token --landing`, `shim/gh` and `shim/check-gh-shim`. The amended gate criteria are unit-level cases on the same surfaces. T17's test reads the shim's text, so its implementer writes it. The amended behaviour with a new entry point, the hook, is proven live at T21 from T16's observables. | An edge test drives the artifact and does not repeat unit cases. If T16 finds a gate criterion with no test, the plan is updated in place before T17 starts. | dev-loop `<tests>`, "cover each way in once"; spec `## Out of scope`, no static check of the hook entry's shape |
| D26 | One test plan, at `docs/plans/2026-12-24-lead-session-gh-token-test-plan.md`, landed before T17 and T18. Existing `TP-` ids are kept. | Landed tests cite those ids. | dev-loop `<tests>`, "A test plan derived from the spec before the build" |
| D27 | From 2026-12-03, `LT-1`, `LT-8` and R-37's copy stand, by the maintainer's ruling. The placement entry is the one recorded on 2026-12-22. Every other reading of that day is taken again, the shim's placement and the B pre-check included. | The spec's level-3 row says so. The shim is placed again so that the placement, its record and the go belong to one run, and because the copy already there is an older blob than the landed `shim/gh`, which R-28's byte comparison would fail. | spec `## Decision levels`, "Which live results of 2026-12-03 stand"; P-CheckCoversTheClaim |
| D28 | All planned pull requests land before T20. A later fix lands through the shim; with the shim broken, the route is the spec's: R-27's reversal before the login's removal, the maintainer's web merge after it. | Planned work then never depends on the control it is changing. | spec `## Decision levels`, "How sigil's own changes land once the wiring is deployed" |
| D29 | T20 and T21 are one attended sitting. The convergence is T21. | T20 alone leaves a safe state, since its own new-session check passes and it can be reversed. But it puts every session on a route whose range is unread until T21. | V-Reversibility, "Name a mitigation path before committing to a change" |
| D30 | No code toggle. The hook entry is the switch, placed last and removed first. | Nothing unfinished is exposed before T20. | dev-loop `<slicing>`; spec `## First real run`, "a lead-held gate, not a code toggle" |
| D31 | Mutation testing is neither priced nor wired here. T17's target is a convention, not a gate. | A tool would be a new dependency, and none is approved. | spec `## Decision levels`, "Any new dependency" |
| D32 | The plan opens `MC-1`'s standing task (T20) and stops there. The runs are a standing procedure on that task. One that falls due while the build is open is made and recorded there, and never waits for the build. The wrapper read-back (item 3) starts earlier, on 2026-12-24: until the entry is placed the lead makes it at least monthly and at each replacement of the wrapper, and records it on the build's task. | R-50 parks it, human-noticed, monthly, with no enforcement. The read-back starts first because git already calls the wrapper. | spec R-50; P-Defer |
| D33 | `NO-TASK`: later runs with nobody present, and any starter for them. Reason: the spec builds none. `MG-4` still governs each one. | A scheduled start is a new unattended loop and the maintainer's call. | spec `## Decision levels`, "What starts a later run with nobody present" |
| D34 | `NO-TASK`: changes to reads-per-mint, the daily limit or the counting window. Reason: each fires on a live result that may never occur. | When one does, its own row gives the steps. | spec `## Decision levels`, the level-4 rows and the counting-window row |
| D35 | `NO-TASK`: a walking skeleton or `verify-smoke`. Reason: sigil already runs, and the gate recipes are out of scope. Adoption is task #4963 in the maintainer's tracker. | — | spec `## Out of scope`, the justfile recipes |

## Sequencing

**Order.** T16, then T17 and T18 side by side. T19 follows T18. T20 waits on T17, T18 and T19. Then T21, then T22 and T23 side by side, then T24, then T25 and T26 side by side.

**Merge pressure.** T17 and T18 both edit `CLAUDE.md`. T17 owns the test counts and T18 everything else; whichever lands second rebases.

**Critical path:** T16 → T18 → T19 → T20 → T21 → T22 → T24 → T26. T26 adds at least one full UTC day after T24. The merge form is read before T24, at this plan's pull request and at T21. Only a refusal there puts a question to the maintainer that can hold T24.

**Why this order.** The login's removal cannot be undone within this work, so everything that needs the login comes before it. The hook goes in after all code has landed, because from then on every `gh` call on the machine depends on it.

**Review gates.** T17 changes a check on a credential boundary: code review and security review before it lands. T18 documents a control surface: the lead's item-by-item read, plus Warden on the hook entry and the guarded edit. Bolt walks the runbook at `MG-1`. The live gates are `MG-1` to `MG-4`.

**First real use.** The earliest real run, the attended landing mint, happened on 2026-12-03 and stands. The next is T20 and T21, attended, on the throwaway repository. What stays off until then is the hook, and until T24 any run with nobody present.

## Test surface

- **Unit, in `just check`:** the landed suites and T17's test. The headline in `CLAUDE.md` is 266 pass and 3 skip on macOS, inherited and not re-run here.
- **Edge:** the landed `TP-L`, `TP-S` and `TP-C` tests (D25).
- ***macOS runtime*:** three tests, plus the exported-function test, read with `-v` at T17's pull request and at the build's close.
- **Skip-gated:** the landing leak scan, run once at T20.
- **Live:** `LT-2` to `LT-10`, the probes, and S1 and S3 to S7, at T20 to T26.
- **Standing:** `MC-1`, monthly, human-noticed (D32).

## Release binding

- **Release:** none. This repository cuts no releases; the shim and the hook entry are placed by hand at T20.
- **Branches:** worktree branches, one pull request per delivery, one commit carrying the task number, rebase-merged by the lead. The pull-request deliveries are `test-plan`, `shim-list-check` and `readme-hook-route`.
- **Baseline:** before T17 is dispatched, the lead runs `just check` on `main` and records the counts by `CLAUDE.md`'s method.
- **Gate for each landing:** `just ci` green locally, `ci (ubuntu-latest)` and `ci (macos-latest)` green, and D22's reads.

## Spec gaps surfaced

None is filled by a task. Each has the level the author would give it and a recommendation.

| ID | Gap | Level | Recommendation |
|---|---|---|---|
| SG-1 | R-31, R-35: after a failed run with nobody present, the spec does not say whether the one re-run is a "first" run, whose record cites all six results, or a "later" one, whose record needs only the reading. | 3, at `MG-4` | Treat it as still the first: cite all six, dating any result the fix touched after the fix. Put the starter row's two open parts to the maintainer at that ask too. |
| SG-2 | R-25, R-30: a failed `LT-9` or `LT-10` has a named route, and an R-25 miss stops the build. None says whether the hook entry stays in place while the maintainer decides. | 3 | Remove the entry by R-27's reversal, as was done with the old wiring on 2026-12-03, unless he chooses to keep it. |
| SG-3 | R-50 gives no first due date for the standing task, and does not say whether the first placement counts as "the wiring is replaced" and so triggers a run. | 5 | Set the date at most one month after placement. Do not count T21's run of the command as an `MC-1` run, since it is made from another clone and lacks the other items. |
| SG-4 | `DEF-1` is evaluated only before the run with nobody present, but the hook makes every session's `gh` calls mint from T20 on. On the Frame's own estimate a peak day can reach the shared 1Password daily limit, which stops `gh` and then git on every lane. | 4: tell him at once, since it touches `RISK-C` | Show him the Frame's load table with the `MG-2` ask. The shim's volume warning is the only signal in between. |
| SG-5 | R-27's remedy for a fault in the shim alone places the last commit that passed R-28's command. Between placement and T21's first pass, there is none. | 5 | Use the full reversal in that window, and say so in the runbook. |
| SG-6 | R-25's `disableAllHooks` probe uses a settings file "committed in a throwaway clone", without saying whether it is pushed. | 5 | Commit it locally and never push it. |
| SG-7 | The 2026-12-03 row keeps three results and re-takes "any other reading". The choice of repository B was a ruling, not a reading, and the row does not name it. | 4 | Keep the choice and redo its pre-check. |

**Found beside this work.** Two README lines the landing mint made stale, on the skipped tests and on which forms check GitHub's grant, are in T18. Nothing else found is left unplanned.
