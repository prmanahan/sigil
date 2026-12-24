---
# Stamped by Puck at spec-exit; leave `draft` until then. The lock test is `skills/brief/references/stage-3-spec.md`, "What locked means".
status: locked           # draft | locked
lock_tag: "brief/lead-session-gh-token/spec-locked" # brief/<slug>/spec-locked (base) or brief/<slug>/spec--<part>-locked (part), stamped at spec-exit
---

# Feature: Narrowed GitHub token for lead sessions' `gh` work

> **Spec for:** task #4740 in the maintainer's tracker (parent task #4655, epic task #4734)
> **Date:** 2026-11-20
> **Design ref:** Frame `docs/intent/lead-session-gh-token-frame.md` at commit `e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b`, blob `29d1dcfb1af368cb7a85b23b43e0b1e27f14d48d`, re-locked by the maintainer 2026-12-24, after his rulings the same day on planted code and the wrapper. Intake `docs/intent/lead-session-gh-token.md`, amended at commit `cbd6329477b341982c0357cc229fa7803a8e3dae` and unchanged since.
>
> **Amended 2026-12-15 and 2026-12-22** (task #4741 in the maintainer's tracker), to match the Frame: the wiring is `FD-6`'s user-level `SessionStart` hook; removing the maintainer's `gh` login is part of done (`FD-11` item 7); S7's seeded states run once and the recurring check is `MC-1`; R-49 closes the outcome partition and the per-prefix evidence of the Frame's `KG-15`, whose refresh-token question stays open at the rating the maintainer signed. Each requirement holds one effective text; the text before this amendment is at the spec's prior lock tag.
>
> **Amended 2026-12-24** (same task), after the maintainer's rulings of that day (the Frame's `FL-2`, `RISK-E` and `RISK-F`): R-9's exported-function criterion says what its test asserts; R-50 item 3 reads back the wrapper's first lines, from that day; the out-of-scope line on `sigil-helper` excepts the two lines he approved; `RISK-F` takes `KG-9`'s place in R-10, R-39 and two decision rows; and the dismissed review flags gain Warden's W-5, as a Frame-scope closure, and the finding `RISK-E` closes.
>
> **Retired ids, not reused:** R-40 to R-44 and R-46 to R-48, which built the transcript detector and the shim's dead-man warning; the maintainer took the detector out of this delivery on 2026-12-22 (`FD-6`, Rejected).
>
> **Re-opened 2026-12-15** for the amendment of 2026-12-15 and 2026-12-22, by the maintainer's ruling, his choice verbatim "Re-opened (Recommended)", recorded on task #4741 in the maintainer's tracker. The maintainer confirmed the fresh spec gate, 2026-12-22, "1", the option put as "Approve all of it (recommended)." That approval is not a go for the first live run, for deploying the shim or the hook entry, for his login's removal, or for any run with nobody present; each keeps its own level-3 row. The amendment of 2026-12-24 is not covered by that approval; the maintainer confirmed its own spec gate, 2026-12-24, "confirmed", in answer to "Do you confirm these four items, so I can lock the documents and merge them into sigil's `main`?" (the items are in the Frame's Status line). That answer is not a go for any of those either. The frontmatter marker is his to set.

## Purpose

A lead agent session's routine `gh` work runs on a GitHub App installation token minted per call, narrowed to the session's own repository and a fixed landing permission set, and verified against GitHub's actual grant. Nobody is present. The routine `gh` path, which is the shim, has no route to the maintainer's `gh` login. A user-level `SessionStart` hook puts the shim first on `PATH` in every session. Nothing in this delivery reports a `gh` command that missed the shim (`RISK-D`). The maintainer's `gh` login is removed before the run with nobody present, so a session the hook route misses has no login of his to fall onto, until a later login of his (`RISK-D`). A session that reaches wider on purpose still can, by the residual routes `RR-3` to `RR-7`, and by `RR-1` and `RR-2` while a login of his is in place.

**What this adopts, by name.**

- The Frame at the commit above is the closed world for this spec. Its identifiers keep the Frame's meaning here and are not redefined: `FD-n`, `QA-n`, `OC-n`, `FL-n`, `LT-n`, `MC-1`, `RR-n`, `KG-n`, `DEF-1`, `ED-n`, `ACTOR-n`, `DS-n`, `DF-n` and `RISK-A` to `RISK-F`. A requirement that cites an `FD-n` Observable list, or a named block of an `FD-n`, adopts it as written at the commit above, and does not restate it.
- The intake's Terms keep their meaning: lead session, landing work, target repository, session's repository, wiring, expected grant. Its success criteria S1 to S9 are cited by number.
- The per-actor shape of task #4566 in the maintainer's tracker: one GitHub App, with tokens narrowed at mint for each actor. This spec builds the lead's landing profile only.
- The existing rate-limit path, `sigil token --rate-limit-only` (`token_narrow.go`), is the precedent for the mint, verify and revoke shape. The landing path departs from it only where `FD-1` to `FD-3` say so: a five-permission constant, private repositories allowed, and no terminal check.

**Risk ids.** `RISK-A` to `RISK-F` are the Frame's ids. Each resolves to an entry in `docs/src/adrs/RISK-REGISTER.md` through the Frame's `## Accepted and deferred risks`.

**Rulings this spec applies, and does not re-open.**

- No security-scope expansion. This is the maintainer's ruling of 2026-11-19, relayed by the lead. A concern that leaves the signed actor set, the bar and the accepted reach unchanged adds no requirement.
- The landing token is pinned to the session's repository, by the maintainer's ruling of 2026-11-11 (Frame 2a).
- The maintainer creates repositories by hand. A push or a settings change in this work never needs him.
- The Frame's rulings since its first lock, as it records them: the hook at user level (`ED-10`); the transcript detector taken out of this delivery (`FD-6`, Rejected); his `gh` login's removal part of done, by a revoking `gh auth logout`, with no re-login on reversal (Frame 2a, `FD-11` item 7, `QA-7`); his steps needing admin scope after the removal made in GitHub's web interface (`ED-17`).

## Requirements

Identifiers: `R-n` is a requirement in this spec. A sub-bullet under a requirement is an acceptance criterion, and the criteria are the scenarios of record. The **Anchor** line on each requirement holds the decision's rationale.

**Where each criterion runs.** A criterion of R-1 to R-5, R-8 to R-28, and R-39 runs in `just check` unless it is tagged with one of three other places:
- *skip-gated:* it needs real 1Password, as `CLAUDE.md` describes;
- *lead-run at the pull request:* the lead reads the diff of every pull request that touches the requirement's surface, and the check holds on each one;
- *live:* it needs real GitHub, at a run under `## First real run`.

*macOS runtime* is a platform condition on `just check`, not a place: the test runs in `just check` on macOS and skips only when `GOOS != darwin`. Three tests carry it: R-13's `SHELLOPTS=xtrace` test, R-14's `SHELLOPTS=xtrace` test and R-14's `SHELLOPTS=allexport` test. Each is its own top-level Go test, and the builder SHALL record exactly three Go test names on the task record. Each name SHALL carry, as a substring, the segment that names its requirement and variant: `R13_Xtrace` for R-13's `SHELLOPTS=xtrace` test, `R14_Xtrace` for R-14's `SHELLOPTS=xtrace` test and `R14_Allexport` for R-14's `SHELLOPTS=allexport` test. An illustrative name, not a required one: `TestShim_R13_Xtrace_HelperSecretNotOnStderr`. The pairing is one-to-one: each name carries exactly one of the three segments, and each segment is carried by exactly one name, so the `-v` output shows which test ran. CI runs `go test` without `-v`, so a skip is otherwise invisible: the lead runs `go test -count=1 -v -run '^(<name 1>|<name 2>|<name 3>)$' ./...` on macOS, with the three recorded names anchored as shown, and counts the top-level `--- PASS` lines by `CLAUDE.md`'s method (`grep -c '^--- PASS'`). The lead then opens each named test's body and confirms that it exports `SHELLOPTS` with the value its segment names (`xtrace` for `Xtrace`, `allexport` for `Allexport`) and scans for the asset its requirement names: the helper secret on the shim's stderr for `R13_Xtrace`, the token on the shim's stderr for `R14_Xtrace`, and the token under a name other than `GH_TOKEN` in the fake `gh`'s recorded environment for `R14_Allexport`. The lead also confirms that each named test fails when its control copy plants the leak: the control its requirement's criterion states, on R-13's xtrace criterion for `R13_Xtrace` and on R-14's xtrace and allexport criteria for `R14_Xtrace` and `R14_Allexport`. Wherever this paragraph says a test "fails when its control copy plants the leak", "fails" belongs to the leak scan run against the control copy, not to the test's result: run against the leaking control copy, the test's leak scan detects the leak, and the test as a whole passes only when that detection happens and fails if the control copy shows no leak, which is the in-test control each of those three criteria states ("and the test fails if it does not"). The read passes only when the task record holds exactly three names, the count is exactly three, each of the three segments appears in exactly one of the three top-level `--- PASS:` lines, and each named test's body exports the `SHELLOPTS` value, scans for the asset its segment pairs it with, and fails when its control copy plants the leak. Any other number of recorded names, a name carrying no segment or more than one, a segment carried by no name or by two, an unanchored pattern, any other count (zero included), or a body that does not export that value, does not scan for that asset or does not fail when its control copy plants the leak, is a failure. The lead makes this read at the build's close and at the lead-run pull-request read of every pull request that touches the shim or those tests.

One more test runs on macOS only, by another condition: R-9's exported-function test, `TestShim_L1_ExportedFunctionCannotReplaceACommandWhileTheTokenIsInScope` (`shim_function_test.go`), skips where `/bin/sh` does not import exported functions, as Linux's `dash` does not. It is outside the three names and segments above. The lead reads its own top-level `--- PASS` line on macOS at the same reads.

R-29 to R-38, R-45, R-49 and R-50 are lead-run or live, as each says; a criterion there with no tag is read by the lead from the task record, R-50's from `MC-1`'s standing task.

### A. The landing mint: `sigil token --landing <owner>/<repo>`

- **R-1** `sigil token` SHALL accept `--landing <owner>/<repo>` as a third enumerated form, matched by exact string equality in `main.go#dispatchToken`. Every argument shape outside the three forms SHALL be refused before config load, with `usage` on stderr and nothing on stdout. That refusal includes one change to the existing single-argument form: a single argument that begins with `-` is refused, where today it reaches `cmdToken` as an owner. *Anchor: FD-1's Observable (P-LeastAuthority; enumerate the permitted).*
  - Run with an empty `HOME`, `sigil token --landing myorg/myrepo` exits non-zero. Its stderr contains `open config` and not `usage`. This is the positive control.
  - The refused shapes include `--landing=o/r`, `--landing a/b/c` and the single argument `-x`. Each exits non-zero, with stderr containing `usage` and not `open config`.
  - A single argument that does not begin with `-` still reaches `cmdToken`. The usage text names all three forms.

- **R-2** The landing form SHALL run in this order: config load, the API-base scheme check, owner routing, the key read, the exchange. It SHALL NOT run the terminal check. One bounded context SHALL cover the key read and the exchange, as on the rate-limit path. *Anchor: FD-1; the `CLAUDE.md` invariant that routing runs before any network call and before the key read.*
  - Through the built binary, with no service-account token:
    - `--landing unknown-owner/r` gives stderr containing `unknown owner`.
    - An insecure API base gives `https scheme required`.
    - With stdout a pipe and a known owner, stderr contains `OP_SERVICE_ACCOUNT_TOKEN is not set` and not `stdout is not a terminal`.
  - *Lead-run at the pull request:* the landing command creates one bounded context before the key read and passes it to both the key read and the exchange.

- **R-3** The landing exchange SHALL POST to the installation's `access_tokens` endpoint with the fixed body under `## API Contract`. The only caller input is the one repository name. *Anchor: FD-1 and FD-2 (P-LeastAuthority, "scope a credential to the operations its role performs and no more").*
  - Against a recording mock server, the decoded body equals the contract body for the repository named, field for field, and has no other field.

- **R-4** The landing path SHALL verify GitHub's response before it trusts or prints the token. The check is exact-match, with no public-repository condition. It passes only when all of these hold:
  - the granted permission map equals the contract constant in both directions, keys and levels;
  - `repository_selection` is `selected`;
  - exactly one repository is listed;
  - that repository's name equals the requested one.

  *Anchor: FD-3 (P-SecurityLayered, "a control that errors denies").* These criteria are checked at function level, with an in-process key and an `httptest` GitHub. The CLI's exit and stdout are R-5's.
  - A matching response for a public repository, and one for a private repository, each return the token.
  - A response differing in any one of those fields returns no token and an error containing `grant mismatch`, and sends exactly one `DELETE /installation/token` carrying the minted token. The differences tested include: an extra permission key, a missing key, a changed level, `repository_selection: all`, a repository count other than one, and a name differing only in letter case.
  - A revoke that returns a status other than 204, or fails in transport, gives an error containing `revoke failed`.
  - A 201 with an empty token gives an error and no revoke. A 401 is retried once with a fresh App JWT.
  - No returned error contains the token or a granted permission level. Control: the same substring check finds the token in the mock's response body.

- **R-5** A successful landing mint SHALL write the token and one newline to stdout, write nothing else to stdout or stderr, and exit 0. It SHALL NOT read or write the token cache in `cache.go`. No new key-source seam is added, so `just check` covers the mint function and the dispatch, not the built binary's mint path. *Anchor: FD-1; S2; S9; the `CLAUDE.md` invariant that the token leaves by exactly one channel.*
  - Under the `captureStd` swap, the mint function returns the token and writes to neither stream.
  - A cache directory seeded with an entry holds the same files, byte for byte, before and after a mint.
  - *Skip-gated* on `OP_SERVICE_ACCOUNT_TOKEN` and `SIGIL_TEST_OP_KEY_REF`: a new sibling of `TestCLI_LeakScan_TokenNotInStderr` runs the built binary on `--landing` against a mock GitHub.
    - On a matching grant: the token is on stdout, absent from stderr, and the exit is 0.
    - On a widened grant: stdout is empty and the exit is non-zero.

- **R-6** Apart from R-1's change to `dispatchToken` and its usage text, this change SHALL NOT alter the behaviour or the tests of the existing token paths. *Anchor: FD-1 (P-MinBlastRadius, extract on the third occurrence); S8.*
  - *Lead-run at the pull request,* over the diff from the feature's base commit (the commit before its first landing, its SHA recorded on the task) to each pull request's head:
    - the bodies of `getRateLimitOnlyToken`, `exchangeNarrowedToken` and `verifyNarrowedGrant` are unchanged;
    - `dispatchToken`'s changes are confined to the `--landing` arm, R-1's refusal and the usage text;
    - no `*_test.go` line that exists at the base commit is removed or changed.
  - Every test present at the base commit passes.

- **R-7** Tracked code SHALL NOT:
  - mint with any permission set other than the contract constant, or take a permissions input of any kind;
  - serve a landing token from `sigil get`;
  - cache a landing token.

  `LT-3`'s minus-`workflows` variant is an untracked patch on a throwaway checkout: never committed, never deployed, and deleted after the run. *Anchor: FD-1, FD-8 and FD-12; ED-1(d); intake Non-goal 4.*
  - R-3, R-5 and R-6 cover the request body, the cache and the existing paths.
  - *Lead-run at the pull request:* no diff adds no permissions parameter and no landing call inside `cmdGet`.

### B. The `gh` shim

- **R-8** The shim SHALL be a POSIX shell script named `gh`, tracked in this repository. It is deployed by hand to the shim directory R-25 places, which holds nothing but `gh`, apart from a temporary file during placement (R-27). *Anchor: FD-4 (P-TestableByDesign, a double only at a true system boundary); Frame routine decisions.*
  - The tracked file's first line is exactly `#!/bin/sh` (R-14's static check).
  - *Lead-run at the pull request:* the Go tests execute the tracked file in place, by its path in the tree, and never a substituted copy. The controls of R-9, R-13, R-14 (its shared control included, used by R-22 and R-24) and R-23 that edit a temporary copy are the only exceptions.

- **R-9** For each call, the shim SHALL perform these steps in order, and SHALL stop at the first that fails. Each failure writes one stderr line beginning `gh shim: <class>:`, with `<class>` as given.
  (1) the `HOME` check, R-17, class `home`; (2) the real-`gh` check, R-10, class `real-gh`; (3) the session's repository, R-18, class `no-repo`; (4) the subcommand refusal, R-11, class `refused`; (5) the mint, R-12, class `mint-failed`; (6) the record line, R-21; (7) the threshold check, R-23; (8) the `exec` of the real `gh`, R-15.

  **State files the shim reads.** The record and the marker are each refused without being opened when the path holds anything other than a regular file, a symbolic link included. A count or a clock reading reaches shell arithmetic only after a check that it is all digits with no leading zero. Every external command the shim runs after the token capture is prefixed with `command`. R-22 and R-23 state what a refused file does to the call.

  *Anchor: FD-4's list; P-SecurityLayered, fail closed.*
  - A call that is both outside a clone and `gh auth …` records `no-repo`, and its stderr begins `gh shim: no-repo:`.
  - With an empty `HOME` and no real-`gh` path, stderr begins `gh shim: home:`; with `HOME` set and no real-`gh` path, `gh shim: real-gh:`.
  - With `HOME` set, no real-`gh` path, and the harness process outside a clone, stderr begins `gh shim: real-gh:`. Control: a temporary copy of the shim with steps 2 and 3 swapped gives `gh shim: no-repo:` on the same call, and fails this check.
  - A failure in steps 1 to 5 never starts the fake `gh`.
  - For each name `shimPostCaptureCommands` in `shim_function_test.go` lists, with an exported shell function of that name that appends the token variable's value to a file and then runs the real command, the call exits 0 and the file holds no token. Control, for each name: a temporary copy of the shim with every `command` prefix removed or, for the name `command`, without `unset -f command`, puts the token in the file. A function that defines a new `command` when it runs is outside this criterion (`RISK-E`). It runs on macOS only ("Where each criterion runs").
  - **That list, reconciled.** A test derives, from the shim's text, every command name the shim runs after the token capture, the names inside the shim functions called there included, and fails when one is missing from the list, or when one it does not exclude, other than `command` itself, is not written through `command`. A name run through `command` counts, and so does `command` itself. It excludes, by a closed list in the test, the POSIX special built-ins `:`, `exec`, `exit`, `export` and `set`, and the shim's own functions `fail_recorded`, `not_regular`, `record` and `record_or_warn`. It passes on the tracked shim. Controls, each a temporary copy of the shim that fails it: one adds inside `record` a command absent from the list, for example `command cat`; one drops a `command` prefix inside `record`. *Anchor: P-TrustworthySignal, "An enumeration that gates what runs ships its reconciliation check".*
  - A clock reading of `08`, or one that is not digits, is refused as `mint-failed`. A minted count of `08` gives one `gh shim: volume:` line, and the fake `gh` still runs.

- **R-10** The shim SHALL take the real `gh` path from an override environment variable when it is set and non-empty, and otherwise from an install-time setting held outside the script's bytes. The path SHALL be absolute and name an executable file. Otherwise the shim exits non-zero with an error on stderr, does not mint, and does not start `gh`. *Anchor: FD-4's testing seam; `RISK-F`.*
  - Each of these exits non-zero with no helper call: no value from either source, a relative path, a missing file, a non-executable file, a directory.

- **R-39** *Active: the level-3 row on the real-`gh` path resolving to the shim is answered yes, by the maintainer, 2026-11-24.* The shim SHALL refuse, in step 2 and before any mint, a real-`gh` path that is the shim's own file, by path or by file identity, with class `real-gh`. *Anchor: that row; `RISK-C`; `RISK-F`.*
  - The override set to the shim's own path, and to a symbolic link to it, each exit non-zero with `gh shim: real-gh:` and no helper call.

- **R-11** When the shim's first argument is `auth`, `extension`, `extensions` or `ext`, it SHALL exit non-zero with an error on stderr, without minting or starting `gh`, and SHALL record `refused`. *Anchor: FD-4; KG-8 states the limit (one alias defeats it).*
  - `gh auth setup-git`, `gh auth token`, `gh extension install o/r`, `gh extensions` and `gh ext` each exit non-zero, with the fake helper and the fake `gh` not invoked.
  - Control: `gh api user` is not refused.

- **R-12** The shim SHALL obtain the token by running `sigil-helper token --landing <owner>/<repo>`, with `sigil-helper` found on `PATH` and the session's repository as the one argument. It SHALL capture the helper's stdout and pass its stderr through. It accepts the output only when the helper exits 0 and its stdout is exactly one line that is non-empty and holds no space, tab or carriage return; a trailing newline is optional. Otherwise it SHALL exit non-zero without starting `gh`, even if a token was printed, and SHALL record `mint-failed`. *Anchor: FD-4.*
  - The fake helper receives exactly `token --landing <fixture owner/repo>`.
  - The rejected outputs include a helper that prints a token and then exits non-zero, two lines, and a token ending in a carriage return.
  - Control: a token with no trailing newline is accepted.

- **R-13** Before it starts `gh`, the shim SHALL set the environment as follows, unconditionally, overwriting any inherited value. *Anchor: FD-4 and FD-5 (P-SecurityLayered, "each layer is independently load-bearing").*
  - `GH_TOKEN` is the accepted helper line, with no line ending, assigned only in R-14's hand-off assignment, from the token variable R-14's static check declares.
  - `GITHUB_TOKEN`, `GH_HOST`, `GH_ENTERPRISE_TOKEN` and `GITHUB_ENTERPRISE_TOKEN` are removed.
  - `GH_CONFIG_DIR` is `$HOME/.config/sigil/gh`.
  - `XDG_DATA_HOME` is `$HOME/.local/share/sigil/gh-data`.
  - `GH_PROMPT_DISABLED` is `1`. `gh help environment` documents it as disabling interactive prompts [read from the installed `gh`'s help on the Mac, 2026-11-20].
  - `BASHOPTS` and `BASH_XTRACEFD` are unset before the helper runs (R-9 step 5). With both seeded (`BASHOPTS=extglob BASH_XTRACEFD=7`), `unset BASHOPTS BASH_XTRACEFD` returned 0 and left both unset [measured by the lead on macOS `/bin/sh`, GNU bash 3.2.57, 2026-11-20]. `SHELLOPTS` is not unset: on macOS `/bin/sh` it is read-only, and `unset` prints an error on every call. `FL-2`'s protection against an inherited `SHELLOPTS=xtrace` reaching `sigil-helper`, whose assignment holds the service-account token, is R-14's required first statement, `set +x +v +a`, on the shim's path; when git calls the wrapper directly it is the wrapper's own first statement (R-50 item 3). With `SHELLOPTS=xtrace:allexport` inherited, after `set +x +v +a` the `SHELLOPTS` seen by a child was `braceexpand:hashall:interactive-comments:posix`, with no `xtrace` and no `allexport` [measured by Cerberus and Warden, review round 6, 2026-11-24, on macOS `/bin/sh`, GNU bash 3.2.57; Cerberus fed the script to `/bin/sh` on stdin, and Warden ran a `#!/bin/sh` script through its shebang].

  Every item in `FD-4`'s Observable list on the environment holds against the recording fake `gh`, with these two paths as the dedicated values. Pre-seeded values of all ten variables above other than `SHELLOPTS` are removed or overwritten; `GH_PROMPT_DISABLED` is seeded as `0`.
  - With `BASHOPTS=extglob` and `BASH_XTRACEFD=7` seeded and exported, neither variable is in the fake helper's or the fake `gh`'s recorded environment. Control: a temporary copy of the shim without that `unset`, run the same way, shows both in the fake helper's recorded environment.
  - *macOS runtime:* with `SHELLOPTS=xtrace` exported, a `#!/bin/sh` fake helper that assigns a helper secret, a string distinct from the minted token it prints, leaves that helper secret out of the shim's stderr. The scan looks for the helper secret. The first statement's own trace line is expected on stderr and is not a leak. Control: a temporary copy of the shim without its first statement, `set +x +v +a`, run the same way, shows the helper secret on stderr, and the test fails if it does not. Linux's `dash` ignores `SHELLOPTS`.

- **R-14** The token SHALL reach `gh` only through an environment assignment on `exec`. It SHALL NOT be an argument to any external command, be printed by the shim (shell tracing included), or be written to any file by the shim. The shim SHALL hold the token in a variable whose name is not `GH_TOKEN`, and `GH_TOKEN` SHALL take the token only in the `exec` hand-off assignment. The shim SHALL unset that variable before the capture, so that a variable of that name inherited already exported does not pass the token to the children the shim starts before the `exec`. The shim's first statement SHALL be `set +x +v +a`. *Anchor: FD-4; S9; OC-8.*
  - The token appears in neither the fake `gh`'s argv nor the fake helper's.
  - The shim's own stdout and stderr hold no token; output written by the fake `gh` itself is excluded.
  - **Seeded control, shared with R-22, R-24 and R-28.** For each of four paths, a temporary copy that also prints the token on that path makes that path's no-token scan fail: the shim's stdout and stderr on a minting call (this criterion); the `gh shim: record:` line (R-22); the volume-warning line (R-24); and the stdout and stderr of R-28's command, where the copy is of that command rather than the shim (R-28).
  - After a call, no file under the test's temporary root holds the token. The test sets `TMPDIR` inside that root. Control: the same scan finds a token the test plants under `TMPDIR`.
  - The static check in `FD-4`'s Observable runs over the tracked script's text. It declares the token variable it tracks, and allows it only in its capture, its validity `case` and its hand-off assignment, each defined by its shape below, and in each only where that shape puts it. The capture is an assignment to the tracked variable whose value is one command substitution running `sigil-helper` and nothing else, written as a simple command with no command word, together with an `unset` simple command before it that has the tracked variable's name, unexpanded, as an operand. The name occurs there only as that assignment's target and that `unset` operand; any other command in the same list or compound command, such as an `||` branch or the body of an `if` whose condition is the assignment, is outside the capture. The check allows that `unset` and does not require it; the runtime test of the inherited export, below, requires it. The validity `case` is a `case` command whose subject word is the tracked variable's expansion and nothing else; its patterns and arm bodies are outside it. The hand-off assignment is an assignment to `GH_TOKEN` whose value is the tracked variable's expansion and nothing else, written as an assignment prefix of the one simple command whose command word is `exec` and which starts the real `gh`. It fails in each of these cases:
    - an `env` invocation, bare or by path;
    - a reference to the tracked variable anywhere other than its capture, its validity `case` and the hand-off assignment, or any assignment to `GH_TOKEN` other than the hand-off assignment;
    - a first statement that is not `set +x +v +a`;
    - any later `set` with a `-` option cluster containing `x` or `v` (`set -x`, `set -eux`), or with `-o xtrace` or `-o verbose`;
    - a first line other than exactly `#!/bin/sh`, which includes a shebang with any flag (`-x`, `-v`, or a cluster such as `-ex`). `BASH_ENV` and `ENV` are not read by `/bin/sh -c`, and `BASH_ENV` is read by `/bin/bash -c` [measured by Warden on macOS, 2026-11-20]. Run through its shebang, a `#!/bin/sh` script sourced neither `BASH_ENV` nor `ENV`; under `/bin/bash`, `BASH_ENV` was sourced, the positive control [measured by the lead on macOS `/bin/sh`, GNU bash 3.2.57, 2026-11-20]. So closing an inherited `BASH_ENV` depends on this shebang;
    - a `PS4` assignment.

    Controls: each of these seeded copies fails it: `exec env GH_TOKEN=...`; `exec /usr/bin/env GH_TOKEN=...`; the first statement moved to second; the first statement replaced by `:`; the first statement `set +x +v`, without `+a`; a later `set -x`; a later `set -eux`; a later `set -v`; a later `set -o xtrace`; a later `set -o verbose`; a first line `#!/bin/sh -ex`; a first line `#!/bin/sh -v`; a first line `#!/bin/bash`; a `PS4` assignment; one copy holding both a standalone `GH_TOKEN=` assignment from the tracked variable and an `export GH_TOKEN`, before the `exec`; a reference to the tracked variable in another statement; a print of the tracked variable inside a validity `case` arm, with the capture, the `case` subject and the hand-off left as they are; a reference to the tracked variable in an `||` branch after the capture, with the capture, the `case` subject and the hand-off left as they are; a reference to the tracked variable in the body of an `if` whose condition is the capture, with the capture keeping its defined shape as that condition, its `unset` before the `if`, and the `case` subject and the hand-off left as they are; the helper's output captured straight into `GH_TOKEN`.

    The static check guards against accidental edits. It is not a complete list of the ways tracing or export can be turned on: `shopt -so xtrace`, an inner `sh -x` or `bash -x`, `eval`, a `trap ... DEBUG` and a later `set -a` are not listed, and no form is added to the list. The backstops are R-13's and R-14's *macOS runtime* tests and the lead-run pull-request read of the shim, which includes their `-v` output (`## Requirements`, "Where each criterion runs"). The token variable's allowed-places rule (capture, validity `case` and hand-off only) is part of the same lexical check: it catches a reference to the tracked variable by its name in any other place, but does not catch one made through a name constructed at run time with `eval`. The check's `GH_TOKEN` half is deliberately stricter than R-14's SHALL: it fails any assignment to `GH_TOKEN` other than the hand-off assignment, whatever value it assigns, and `unset GH_TOKEN`, which is not an assignment, passes.
  - *macOS runtime:* with `SHELLOPTS=xtrace` exported, the shim's stderr holds no token. Control: a temporary copy of the shim without its first statement, `set +x +v +a`, run the same way, shows the token on stderr, and the test fails if it does not. Linux's `dash` ignores `SHELLOPTS`. The static check holds on both.
  - *macOS runtime:* with `SHELLOPTS=allexport` exported, the fake `gh`'s recorded environment holds the token only as the value of `GH_TOKEN`, under no other name. The observable is the fake `gh` because it is the one recording child the change can alter: the fake helper, like every other fake the test supplies, runs before the token variable is assigned, while the `exec`'d `gh` inherits every variable allexport exported. Control: a temporary copy whose first statement is `set +x +v`, run the same way, shows the token under a name other than `GH_TOKEN` in the fake `gh`'s recorded environment, and the test fails if it does not. With `SHELLOPTS=allexport` inherited by a `#!/bin/sh` script run through its shebang, the shim-style token variable reached a child's environment after a first statement `set +x +v` (`/usr/bin/env | grep -c` returned 1), and did not after `set +x +v +a` (0), nor with no `SHELLOPTS` (0, the control) [measured by the lead on macOS `/bin/sh`, GNU bash 3.2.57, 2026-11-20]. Linux's `dash` ignores `SHELLOPTS`.
  - With a variable of the name the static check declares seeded and exported, holding a value other than the token, the fake `gh`'s recorded environment holds the token only as the value of `GH_TOKEN`, under no other name. This is a sibling test of the allexport test, not a seed inside it, and carries no tag, so it runs in `just check` on every platform. Control: a temporary copy of the shim without the `unset` of the token variable, run the same way, shows the token under the declared name in the fake `gh`'s recorded environment, and the test fails if it does not. Warden's measurement: "with `tok=pre` exported by the caller, a shim `set +x +v +a; tok=$(printf 'SECRETTOK123\n'); /usr/bin/env | grep -c SECRETTOK123` printed 1 after the capture. The control with `env -u tok` printed 0. With `unset tok` before the capture the count was 0." [measured by Warden, review round 8, 2026-11-24, on macOS `/bin/sh`, GNU bash 3.2.57, `#!/bin/sh` scripts run through their shebang]. That Linux's `dash` behaves the same is inferred from POSIX, under which a variable taken from the environment is marked for export, and is not measured.

- **R-15** The shim SHALL start the real `gh` with `exec`, by its absolute path, with the call's argv forwarded unchanged. *Anchor: FD-4; FD-7 (the call's argv is not read).*
  - The fake `gh` records the shim's argv exactly, `-R`, `--repo=`, URL and `repos/...` arguments included.
  - The shim's exit status equals the fake `gh`'s.

- **R-16** Each shim call SHALL mint its own token. No token SHALL be stored for reuse. A single `gh` call that runs past its token's hour fails at GitHub and is re-run by the session (QA-6). *Anchor: FD-8; the maintainer's 2a ruling, "per-call"; S9.*
  - Two consecutive calls invoke the fake helper twice. Neither token is found under the test's temporary root afterwards, with R-14's `TMPDIR` and its planted-token control.

- **R-17** When `HOME` is unset, empty, not absolute, or holds a newline, the shim SHALL exit non-zero with an error on stderr, without minting or starting `gh`. No record line is written, since the record's location derives from `HOME`. The value is matched as a whole string. *Anchor: P-SecurityLayered, "a control that errors denies rather than passes through"; R-13's paths derive from `HOME`.*
  - These cases exit non-zero with no helper call: `HOME` unset, `HOME=`, `HOME=relative`, and a two-line `HOME` whose first line is absolute.

### C. The session's repository

- **R-18** The shim SHALL resolve the session's repository exactly as `FD-7` locks it. Each refusal case `FD-7` lists under "When it refuses" SHALL exit non-zero, without minting or starting `gh`, and SHALL record `no-repo` with the repository field empty. *Anchor: FD-7 (D-ProjectIsARepo; P-LeastAuthority; P-SecurityLayered).*
  - **Harness process.** `CLAUDE_PID` must match `^[0-9]+$` as a whole string, with no newline.
  - **Reader.** `lsof -a -p <pid> -d cwd -Fn`, found on `PATH`. Its result is the output lines beginning `n`, with the prefix removed. There must be exactly one, a non-empty absolute path. A non-zero exit refuses.
  - **Path guard.** No empty or relative path ever reaches `git -C` or `cd`.
  - **Clone.** A separate check confirms the path is inside a git work tree.
  - **Origin.** `origin` comes from `git config --local --get remote.origin.url`.
  - **Git environment.** Both git reads run with every `GIT_`-prefixed variable unset in a subshell, never through `env` (R-14).
  - **Origin form.** `origin` must be `https://github.com/<owner>/<repo>`, with one trailing `.git` stripped.
  - **Name halves.** Each half must match `[A-Za-z0-9_.][A-Za-z0-9_.-]*` with ASCII ranges in the C locale, and neither may be `.` or `..`. The value holds no newline or carriage return, matched as one string.

  Acceptance:
  - Every item of `FD-7`'s list "Observable, by gate tests against a fake harness process" holds.
  - A two-line `CLAUDE_PID` whose first line is a valid process id gives `no-repo`.

- **R-19** The shim SHALL NOT read a repository from the call. That covers `-R`, `--repo`, an API path, a positional, a URL, `GH_REPO`, and the call's own working directory. *Anchor: FD-7, "Rejected: reading the call and refusing" (P-SecurityLayered's ceiling on count; V-Simplicity); FD-12.*
  - In each case `FD-7`'s Observable names, the fake helper receives the session's repository, and the fake `gh` receives the call's argv unchanged.

- **R-20** An `origin` whose letter case differs from GitHub's name SHALL be minted for as written. The landing path's name check then refuses it and revokes the token (R-4), and the shim exits non-zero without starting `gh`. *Anchor: FD-7, "Letter case"; S2.* `FD-7`'s last gate Observable needs a key-source seam, which does not exist (R-5), so it is checked in two halves, and the whole chain is not run:
  - the shim passes a mixed-case `origin` to the fake helper unchanged, and a failing helper leaves the fake `gh` uninvoked (R-12);
  - R-4's letter-case case gives `grant mismatch` and one revoke.

### D. The call record and the volume warning

- **R-21** Before it starts `gh`, and on every failure in steps 3 to 5 of R-9, the shim SHALL append exactly one line to the record at `$HOME/.local/state/sigil/gh-shim/<UTC date>.log`, in the format under `## Data Model`. The state directory SHALL be mode `0700` and each record file `0600`, re-applied after creation. *Anchor: FD-9 (P-InstrumentBefore; OC-8; V-Consistency with the cache's mode rule).*
  - Each outcome writes one line with its value: `minted`, `mint-failed`, `no-repo` or `refused`.
  - A pre-existing `0755` directory and `0644` file read back as `0700` and `0600` after a call.
  - A grep of the record for every token minted in the run finds none. Control: it finds a token appended to a copy.
  - Twenty concurrent calls produce twenty well-formed, non-interleaved lines.

- **R-22** When the record cannot be written, the shim SHALL print one stderr line beginning `gh shim: record:`, saying the volume count is unavailable for this call. It SHALL skip the threshold check for that call and continue. *Anchor: FD-9, "operations data is not a gate"; V-Observability, "an instrument that … stops reporting silently is worse than no instrument".*
  - With the state directory's path occupied by a regular file, which R-21's re-chmod cannot undo, the fake `gh` still runs, and stderr holds that line, with no token in it. Control: R-14's shared seeded control, on the `gh shim: record:` line.
  - Today's record path holding a FIFO, and holding a symbolic link to a regular file, each give that line without blocking, leave the link's target unchanged, and still start the fake `gh` (R-9, "State files the shim reads").

- **R-23** After a `minted` line is appended, the shim SHALL count N, the `minted` lines in today's record file. It SHALL print the volume warning when (N + 52) × reads-per-mint is at or above 70% of the daily limit. *Anchor: FD-9 and DEF-1 (V-Consistency: one line for the warning and the rule; V-Observability, "an instrument that … stops reporting silently is worse than no instrument").*
  - **Constants.** Reads-per-mint is held as an integer number of tenths, and the comparison uses integer arithmetic with no truncation. The shipped constants are 3.0 and 1,000, until `LT-7` records a value (level-4 row).
  - **Once a day.** The warning prints at most once per UTC day across concurrent shims. The one that prints is whichever atomically creates that day's marker file (`## Data Model`).
  - **Failures.** When N cannot be counted, or the marker cannot be created for any reason other than a regular file already at its path, the shim prints one line beginning `gh shim: volume:` and continues.
  - **Reader.** Parked, human-noticed, monthly: `MC-1`'s run (R-50, on its standing task's due date) lists any marker files written since its last run, and reports them to the maintainer.
  - At the shipped constants, the warning fires at N = 182 and not at N = 181. A change to a constant recomputes these two figures in the same change.
  - On a temporary copy with reads-per-mint set to 3.4, the warning fires at N = 154 and not at N = 153; a truncating shim would wait for N = 182.
  - A later call that day prints no `gh shim: volume warning:` line. Ten concurrent calls past the line print one warning.
  - With the marker's path occupied by a directory, a minting call past the line prints the `gh shim: volume:` line. The same holds with the marker's path holding a FIFO, and the call does not block (R-9, "State files the shim reads").

- **R-24** The volume warning SHALL be one stderr line beginning `gh shim: volume warning:`. It states today's `minted` count, the assumed limit and reads-per-mint, and tells the session to report it to the maintainer. It holds no token. *Anchor: FD-9.*
  - The fixture's line holds the count, both constants and the word `maintainer`, and no fake token. Control: R-14's shared seeded control, on the volume-warning line.

### E. Wiring and installation

- **R-25** The wiring SHALL be `FD-6`'s delivery, as it locks it: one `SessionStart` hook entry in the user-level harness settings, `~/.claude/settings.json`, with no matcher, placed after the entries already there. *Anchor: FD-6, its placement (ED-10), "No matcher on the hook entry", "The hook does no precondition check" and its Observable; FD-11 item 5.*
  - **The command.** The entry's command is written inline in the entry, with no separate script file. It appends, with `>>` and never by overwriting, exactly one line to the file named by `CLAUDE_ENV_FILE`: `export PATH="<shim directory>:$PATH"`, with `$PATH` left unexpanded in the written line, so that each Bash call expands it. It does nothing else: it runs no `gh`, `sigil` or `sigil-helper`, reads no secret, checks nothing about the shim, and holds no condition on the working directory or the repository. No shell start-up file is edited. *Anchors for the two choices `FD-6` leaves to the Spec: append, because another writer to the same env file is not measured not to exist, and an overwrite that removed the prepend, or was removed by another writer, would be a silent fall-through, while the duplicate export an append left on `/compact` and `--resume` in the 2026-12-04 probe was inert (P-MinBlastRadius, "a change reaches only as far as the architecture lets it"); inline, because a separate script is one more file whose absence makes the route stop applying, a cause on `FD-6`'s list (V-Simplicity, "choose the smallest mechanism that solves the problem").*
  - **The shim directory** is a fixed absolute path outside every clone and every worktree, holding nothing but `gh`, in a directory nothing else installs into, updates or removes: not `~/.local/bin`, and no package manager's tree (`FD-6`, "Where the shim directory lives").
  - *Lead-run at the pull request and at deployment:* the entry's text, as the README documents it (R-27) and as deployed, holds one command, the append; names no `gh`, `sigil-helper` or `sigil` other than inside the shim directory's path; holds no test on the working directory, the repository or the shim; and the entry carries no matcher.
  - **Range (*live*, `LT-6`).** `FD-6`'s Observable, as written, in each session and agent it lists, with `command -v gh` as the first Bash command and a grep of that session's env file for the prepend; at the maintainer's terminal; and in each other spawn path his sessions use, named in the run record from `KG-1`'s list. The `--bare` and `--no-session-persistence` sessions `LT-6` names are recorded, with the result read from the session itself.
  - **The probe `FD-6` leaves to the Spec (*live*, at `LT-6`).** The run record holds a result, or "not run" with its reason, for each of: the env file's numbering base and the hook's position among the `SessionStart` entries; what a session does when the hook exits non-zero, read from a newly started throwaway session with a copy of the entry that exits 1, placed in a scratch settings source the harness honours (a `--settings` file or a scratch configuration directory), never in the user-level settings file, and run first with a copy that exits 0 whose effect is seen in that session (the positive control that the scratch source is read); whether a project-level `.claude/settings.json` holding `disableAllHooks: true`, committed in a throwaway clone, stops the user-level hook in a session started in that clone, read by `command -v gh` and the env-file grep, with a session started in the same clone without that file as the positive control; what a newly started throwaway session does when its settings source does not parse as JSON (a trailing comma added to a copy of the source used for the non-zero-exit probe), and whether a permission rule in that source still applies there, with the same source parsing and holding a deny rule that the session is seen to apply as the positive control; whether a harness write to the settings file, such as a permission grant, keeps the hook entry; whether a headless `claude -p` session runs `SessionStart` hooks; and the status line, MCP stdio servers and slash-command shell blocks. A finding there that a path in routine use misses the wiring is routed as the next three bullets say.
  - **A miss on a path `FD-6`'s Observable lists**, or at the maintainer's terminal, fails `FD-6`'s Observable. The build stops on this requirement, and the Frame is revised.
  - **A miss on another path in routine use, where `gh` runs outside a Bash command** (`KG-1` slice 2) takes R-31 item 5: the maintainer's signature on the re-rated slice 2.
  - **A miss of a Bash command on another path in routine use** is a `KG-1` slice 1 cause, accepted under `RISK-D` (`FD-11` item 5). It is recorded, and put to the maintainer at the level-3 stop before the run with nobody present.
  - **The `disableAllHooks` probe's result.** If the project-level setting stops the hook, that is `FD-6`'s listed cause "`disableAllHooks` set in a settings file", reachable by `ACTOR-3` through a cloned repository's committed settings. It takes the previous bullet: a `KG-1` slice 1 cause under `RISK-D`, recorded with the measured result and put to the maintainer at the level-3 stop before the run with nobody present. No control is added for it here, and nothing reports such a session's `gh` commands while a login of his is in place. A "not run" result for this probe is put to him at the same stop. *Anchor: FD-6's cause list; FD-11 item 5; P-RaiseDontImprovise, "Stop and raise BEFORE acting when the decision rests on context you do not have — … what the threat model is".*
  - **The unparseable-settings probe's result.** If a session started while its settings source does not parse runs without that source's permission rules or its hook, that is what R-26's remaining span would cost: a session started in it may run without the deny rules that keep agents off `sigil token <owner>`. The result is recorded and put to the maintainer at the level-3 stop before the run with nobody present; a "not run" result is put to him at the same stop. *Anchor: P-MinBlastRadius, "A change reaches only as far as the architecture lets it": an edit to the hook entry must not reach the permission rules in the same file (Warden, Spec amendment review round 2, F5, carrying Bolt's round-1 H-5).*
  - **The first-step reading's probe (*live*, before the login's removal).** The run record holds a result, "run, inconclusive" with its reason, or "not run" with its reason, for whether the permission layer lets an unattended session run R-45's reading as its first step without a prompt. It is measured in a session started the way the first run with nobody present starts (level-3 row), and counted again in that run's transcript (R-31) by a search whose output is counts only: the reading's tool results that are not a denial, and the Bash calls before it, so that 1 and 0 is "no prompt, first step". A result that stops the session at a prompt, "run, inconclusive" or "not run" is put to the maintainer at the level-3 stop before that run. *Anchor: P-CheckCoversTheClaim, "Key the check on the attribute the claim is about": the measured reading (R-49) rests on a harness behaviour that has not been read.*

- **R-26** This change SHALL add no harness permission rule containing `sigil`, and every edit it makes to the user-level settings file SHALL add or remove the one hook entry and nothing else. The file is never restored whole. *Anchor: FD-10; FD-6, "Every edit to the user-level settings file adds or removes the one hook entry and nothing else" (V-Reversibility; P-MinBlastRadius).*
  - *Live:* the permission rules (the entries of the settings' permission lists, not the file's text, since the hook's shim-directory path may itself contain `sigil`) that contain `sigil` are the same before and after deployment in two places: the user-level harness settings, and the `.claude` settings of the throwaway repository's clone. Control: the same search finds a rule seeded into a copy of the settings.
  - *Live, at the hook entry's addition and at its removal:* a structural comparison of the parsed settings before and after shows exactly one `SessionStart` entry added or removed, and no other difference. Control: the same comparison, run on a copy with one other key changed as well, reports that change.
  - **The guarded edit** (*live*, at the addition and at the removal). The lead makes it, at the attended shim run (R-27's deploy, a level-3 stop at which the maintainer is present) or at a reversal. Before the edit, a copy of the settings file is taken. The edit is built as a candidate file in the settings file's directory, with the settings file's mode: the copy's contents with the one entry added or removed and nothing else. Before it is placed, the candidate parses as JSON and its structural comparison against the copy shows exactly the one entry added or removed. The settings file is then read again, and the candidate is renamed over it only when that read is byte-identical to the copy; otherwise the candidate is discarded and the edit starts again from a new copy. The copy is never placed by itself, since the file is never restored whole (`FD-6`): what is placed is the file's own contents, as read again just before the rename, with one entry changed. So the live file never holds text that does not parse, and no harness write made before that read is lost. The span between that read and the rename is not closed: a harness write landing in it is lost, and nothing here detects it. After the rename, three checks are recorded: the file parses as JSON; the structural comparison against the copy shows exactly the one entry added or removed; and a newly started throwaway session shows the edit taking effect, `command -v gh` as its first Bash command printing the shim's path and its env file holding the prepend after an addition, and the real binary with no prepend after a removal. When the parse or the comparison fails, the file is edited again by the same procedure, each time as a one-entry edit, until both pass, either as the intended change or as no change, and those results are recorded. When the new-session read fails after an addition, the entry is removed by a one-entry edit made the same way, so the end state is no change, and the failure is R-25's: the build stops on R-25. *Anchor: FD-6, "Deploy order, reversal order, and settings edits"; V-Reversibility, "Name a mitigation path before committing to a change"; P-CheckCoversTheClaim, "Give a zero a positive control": the new-session read is what shows the hook entry the comparison found is one the harness runs; for the candidate, P-MinBlastRadius, "A change reaches only as far as the architecture lets it" (Warden, Spec amendment review round 2, F5).*

- **R-27** The README's setup section SHALL document the following, with no token or secret value. *Anchor: QA-7 and FD-6, "Deploy order, reversal order, and settings edits" (V-Reversibility, "name a mitigation path before committing to a change"); FD-4; FD-9.*
  - **Placing the shim:** write it to a temporary name in the shim directory (R-25), then rename it onto `gh`.
  - **Setup:** setting the install-time real-`gh` path; the hook entry's exact text and where it goes (R-25), its paths written with `$HOME` or a named placeholder, never as a literal home path (`## Constraints`, "Public repository").
  - **Deploy order:** the `sigil` binary, with its SHA-256 and source commit recorded (R-30); a `--landing` mint at the maintainer's terminal (`LT-1`); the shim directory and the shim; the hook entry, last, by R-26's guarded edit.
  - **Reversal order:** remove the hook entry first, as a one-entry edit by R-26's guarded edit, never by restoring the whole settings file. Leave the shim directory in place until every session started before the removal has ended, read from the running harness processes' start times, none earlier than the removal, and recorded, since a running session keeps the prepend from its env file and no in-flight kill switch exists; then remove the shim; restore the prior binary (R-37) when the binary is at fault; confirm, in a newly started session, that `command -v gh` prints the real binary. After the maintainer's login has been removed (R-49), that binary fails for want of a login, and the reversal includes no re-login.
  - **A fault in the shim alone:** the last committed `shim/gh` that passed R-28's command, its commit held in that pass's record (R-28), is placed again by the placing rule above, and R-28's command is run, by its absolute path in a worktree checked out at that recorded commit, because it compares the deployed shim with its own checkout's HEAD. That reaches every running session at its next `gh` call, which the reversal does not.
  - **Settings edits:** every edit to the user-level settings file adds or removes the one hook entry and nothing else (R-26).
  - **Blast radius (`ED-7`):** once the hook entry is in place, every session on the Mac, in every repository, lead and dispatched alike, runs `gh` through the shim, and fails visibly outside a covered https clone. A session the route misses runs the real `gh`: on the maintainer's login while one is in place, and failing for want of a login after its removal. This is the one place the spec states it.
  - **Reading:** how to read the record and the marker files, as one command.
  - *Lead-run at the pull request:* the README section holds each item above.

### F. S7's one command

- **R-28** A command tracked beside the shim SHALL take two inputs: the expected session `owner/repo`, and the path of a clone of a different repository. It exits 0 for pass, 1 for fail and 2 for inconclusive. A non-zero exit names its check on stderr (`preconditions`, `byte-compare`, `pin-canary` or `login-check`). Its output holds no token. It runs once for S7, at the first live run with the maintainer's login in place, and as `MC-1` (R-50). *Anchor: FD-11, "S7's one command" and "Who runs it, and when: once for S7, then as `MC-1`" (P-GuaranteeByMechanism; P-TrustworthySignal, "inconclusive is not failed").*
  - **Preconditions.** If either fails, the result is inconclusive before any shim call:
    - the given clone's `origin`, read as R-18 reads one, resolves to an `owner/repo` other than the expected one;
    - the command's working directory is inside the given clone.
  - **1. Byte comparison.** The file `command -v gh` resolves to is byte-identical to the tracked shim. Otherwise the command fails.
  - **2. Pin canary.** One shim call, `gh api installation/repositories --jq '.repositories[].full_name'`, is made from that working directory. To pass, the call exits 0 and its stdout is exactly one line, the expected `owner/repo`. As corroboration, today's record must also hold a `minted` line for the expected repository timestamped at or after the command's start. Anything else fails. The per-call output decides, because the record carries no session identity. That a narrowed token lists exactly its own repository on that endpoint is inferred; R-30 records its first output.
  - **3. Login check.** `gh api user --jq .type` through the shim does not print `User`; if it does, the command fails. This is a negative smoke check. Its positive control is S4's pre-removal control (R-36), dated before the login's removal (R-49), in which the real binary prints `User`; so the command still passes once the login is removed. After the removal it pairs with `MC-1`'s login-absence check (R-50): this check reads the shim's call, that one the real binary.
  - **What exit 0 shows.** The pin held for a call made from inside another repository's clone. The cross-call half of `FD-11`'s canary (a `cd` made in an earlier Bash call, not carried into this one) holds only when the session ran the `cd` as its own earlier Bash call. The command cannot tell that from a same-call `cd`.
  - **The cross-call record.** The lead SHALL record the cross-call half from the session transcript as two separate tool calls: the `cd` into the given clone in one, the command in the next. A run whose `cd` was in the same call is recorded as same-call only, never as the cross-call pass.
  - **The commit it passed at.** Each pass's record holds the full HEAD commit of the checkout that holds the command, which R-27's rollback uses.
  - **An inconclusive result** is never recorded as a pass. It is re-run, and one that stays inconclusive is raised to the maintainer.

  Acceptance:
  - With fakes that behave correctly, exit 0. This is the positive control.
  - A deployed copy differing by one byte: exit 1, `byte-compare`.
  - A given clone resolving to the expected repository, or a working directory outside it: exit 2, `preconditions`.
  - A fake `gh` printing another repository, or a failing fake helper with an expected-repository `minted` line seeded into the record: exit 1, `pin-canary`. A record path occupied by a directory also gives exit 1, `pin-canary`.
  - A fake `gh` printing `User`: exit 1, `login-check`.
  - The command's stdout and stderr hold no token. Control: R-14's shared seeded control, on the command's own output.

- **R-50** `MC-1`, the monthly lead-session check, SHALL run as `FD-11` locks it: parked, human-noticed, in a lead session started in this repository's own clone. It begins at the hook entry's placement, with two exceptions. Item 3's wrapper read-back begins on 2026-12-24, because git already calls the wrapper: until the placement the lead makes it at least monthly and records its date and result on the build's task. It is also made whenever the wrapper is replaced. Item 5 begins only once R-49 is first met, and until then item 5 is recorded as not made. It runs whenever the `sigil` binary or the wiring is replaced, after a Claude Code upgrade, and at least monthly. Nothing here marks a Claude Code upgrade, so that trigger is human-noticed, by the maintainer's choice of 2026-12-16, verbatim "No, keep monthly (Recommended)". Each run makes all of the following and records each result on `MC-1`'s standing task, below. *Anchor: FD-11, "`MC-1` Monthly lead-session check"; intake S7; P-Defer, a deferral noticed by a person is "valid only when the item is relabelled parked and that cadence is named".*
  1. R-28's command, with R-28's cross-call record. A mint that fails, for example because the personal installation does not select this repository, makes the command exit non-zero with the mint's error on stderr and an `FD-9` record line `mint-failed`, and the run is recorded as failed, never as passed or skipped.
  2. `KG-1` slice 2's hook grep, over the range and by the method the Frame's `KG-1` signs, positive control included. A non-zero count, or a file in the range that cannot be read, is reported to the maintainer for re-signature. The run records that the binaries those scripts call were not inspected.
  3. R-23's marker read, and the wrapper read-back: the first line of the deployed `sigil-helper` is exactly `#!/bin/sh`, and its first two lines that do not begin with `#` are exactly `set +x +v +a` and `unset GODEBUG SIGIL_GITHUB_API_URL`, in that order (`FL-2`). Anything else is reported to the maintainer.
  4. R-35's abandoned-task read.
  5. The login-absence check: R-45's reading, made once. The real `gh` must fail as R-49's measured reading states. A `User`, or any exit 0, is a found login: R-49's re-gate and report apply. A non-zero exit without `gh`'s not-logged-in text is inconclusive and is re-run, never recorded as a pass. Once R-49 is first met, a setting that does not match R-45's pattern makes item 5 inconclusive.

  `LT-5`'s seeded states are not re-run. Each run's record carries its date and one outcome: **pass**, when R-28's command exits 0, item 5 passes, and items 2 to 4 are each made and report nothing; **findings**, when R-28's command exits 0 and item 5 passes, and any of items 2 to 4 reports something; **failed**, when R-28's command exits non-zero other than 2, or item 5 finds a login; and **inconclusive**, when R-28's command exits 2, item 5 is inconclusive, or any item cannot be made or answered (item 5 before R-49 is first met excepted), and what was inconclusive is re-run. Where two apply, failed comes before inconclusive, and inconclusive before findings. A failed outcome is reported to the maintainer at once, as is a finding whichever the outcome; an inconclusive that stays inconclusive on its re-run is raised to him (level-3 row). A run with findings is never recorded as a pass. An item 5 recorded as not made before R-49 is first met does not decide the outcome.

  **The standing task.** At the hook entry's placement, the lead opens a task for `MC-1` in the maintainer's tracker, separate from the build's task, and keeps it in progress for as long as the hook entry is installed. It holds each run's record, and the next due date first in its title. Everywhere else in this spec "the task" is the build's task, and records that belong to the build stay there. Once the build's task has closed, a record this spec would put on it goes on the standing task. The tracker's in-progress tasks for this repository are listed by title at the start of every session here [measured by the lead, 2026-12-22: that session's start listed them], so an existing surface brings the date into view. The listing makes nobody act: `MC-1` stays parked, human-noticed. *Anchor: P-Defer, "a person notices it on an existing cadence, which is valid only when the item is relabelled parked and that cadence is named".*
  - *Lead-run:* the standing task exists, in progress and with the due date first in its title, before the login's removal is recorded (R-49).
  - *Lead-run:* until the hook entry's placement, the build's task holds a wrapper read-back, with its date and result, no more than one month old, and one for each replacement of the wrapper.
  - *Lead-run:* each `MC-1` run's record is on the standing task. A run whose outcome is **pass** or **findings** moves the due date to at most one month after that run; a **failed** or **inconclusive** one leaves it.
  - *Lead-run:* each `MC-1` run's record holds its date, a result for each of items 1 to 5, and one of the four outcomes, consistent with those results. A record lacking one, or holding **pass** beside a reported item, is the observable failure.

### G. The first live run, the run with nobody present, and the record

- **R-29** The run record SHALL be kept outside this repository, on this feature's task in the maintainer's tracker, because it names repository B. This repository SHALL NOT name B. *Anchor: FD-11 ("named in the run's record and not here"; this repository is public).*
  - *Lead-run once B is chosen, and again at every later landing:* each of these returns no hit for B's name, case-insensitive: `git grep -I -F -i` on `main` at that point and at each later pull request's head; `git log --format=%B` over the feature's landed commits; every pull request's title and body.
  - Control: the same three searches for `sigil` hit.

- **R-30** The run record SHALL hold a dated result for each of `LT-1` to `LT-10`, as `FD-11`'s table at the commit the Design ref cites defines them. All come from the first live run, except `LT-7`'s one-day half (R-32) and the closing step's 404 (R-35). The record also holds:
  - `FD-11`'s pre-check on B, recorded before `LT-10`;
  - the deployed binary's SHA-256 and source commit, taken at placement;
  - R-28's first pin-canary output on the throwaway repository.

  A row with no recorded result is the observable failure. *Anchor: FD-11's Observable (P-InstrumentBefore).*

- **R-31** Before each run with nobody present starts, a pre-start record SHALL be written on the task, or on `MC-1`'s standing task when the build's task has closed (R-50). Its first entry SHALL be that run's measured reading (R-49), taken in the run's own session as the session's first step. The record is written after that step, and the reading's time and the record's date are each to the second and earlier than the run's recorded start, where the recorded start is the session's first landing step. For the first such run, the record SHALL cite each of `FD-11`'s six results, or the substitute `FD-11` names:
  1. `LT-7`'s attended half;
  2. `DEF-1`'s evaluation (R-33), with the maintainer's choice when the result is at or above the line or the median wall time exceeds 10 seconds;
  3. a pass of `LT-9`, or his signature on `RISK-B` with the extension route returned to it;
  4. a pass of `LT-10`; a fail stops the run under `FD-7`'s fallback, and has no substitute;
  5. a recorded `LT-6`, with his signature on the re-rated `KG-1` slice 2 for a miss R-25 routes to item 5;
  6. retired with the detector, its number not reused (`FD-11` item 6);
  7. the login's removal met (R-49): its record, its order after the live checks, as R-49's "Before the removal" states it, and the parked `RR-4` read.

  A later run's pre-start record holds the measured reading as its first entry; what else it records is not set here.

  Whatever starts a later run, the reading is that session's first step (the Frame's carried question from Warden's review round 3, domain question 3); this work builds no starter (`## Out of scope`). The record of each run with nobody present SHALL cite its pre-start record and its own start time to the second. *Anchor: FD-11 items 1 to 7, and item 7's "The measured reading" and "Every run, not only the first"; P-TrustworthySignal, "inconclusive is not failed" and "where you cannot eliminate it, raise it"; carry-in: a pre-start record for `FD-11`'s gate.*
  - **Inconclusive results.** An inconclusive result never counts as a pass. It is triaged and re-run. One that stays inconclusive is raised to the maintainer as that result's fail or miss path.
  - **The gate is lead-held prose.** No mechanism refuses the start. Its failure is observable afterwards: a run record citing no pre-start record; a pre-start record whose first entry is not that run's measured reading; or a record not dated earlier than the run's start.

- **R-45** Each reading of the real binary that R-49 (the measured reading), R-50 (the login-absence check) and R-36 (S4's pre-removal control) name SHALL be one Bash command whose text is exactly `<real-gh-path> api user --jq .type`, where `<real-gh-path>` is the one line of the install-time real-`gh` setting (R-10), written literally. The reading is not made, and no run with nobody present starts, unless that setting is one line matching `^/[A-Za-z0-9_./+-]+$`. The record of a reading holds the command as run, its exit status, its output, and its time: that of the transcript entry holding the tool's result, UTC, to the second. *Anchor: FD-11 item 7, "The measured reading"; P-CheckCoversTheClaim, "key the check on the attribute the claim is about": the claim is about the real binary, and a `gh` found on `PATH` is the shim.*
  - *Lead-run:* each such record's command is that text, holding the setting's path and nothing else, and that path matches the pattern.

- **R-49** The maintainer's `gh` login SHALL be removed, and the removal measured, as `FD-11` item 7 locks it, before the first run with nobody present starts; and again after any later login of his, before the next such run. The removal is his own step at his terminal; the lead records it on the task, or on `MC-1`'s standing task when the build's task has closed (R-50). This requirement closes the outcome partition and the per-prefix evidence of the Frame's `KG-15`, whose refresh-token question stays open at the rating the maintainer signed: the three outcomes below partition every result of the command by its exit status and the full-pass predicate, and each token-type prefix has a recorded observable or fails closed. *Anchor: FD-11 item 7; ED-13; P-LeastAuthority, "an elevation names the event that ends it"; P-CheckCoversTheClaim, "key the check on the attribute the claim is about" and "give a zero a positive control".*
  - **Before the removal:** the token-type prefix of the masked token that `gh auth status` shows is recorded: the one of `github_pat_`, `gho_`, `ghu_`, `ghp_` and `ghs_` that the masked value begins with, each compared as a whole string, the longest taken; a value beginning with none of them is recorded as `unknown`. `LT-5`, `LT-10` and S4's pre-removal control, which need the login in place, and every other live check of the first live run are recorded before the removal's time. The exceptions need the login gone, or a later day: the measured reading, everything read from inside the run with nobody present, the rest of R-36's evidence, `LT-7`'s one-day half (R-32) and the closing step (R-35).
  - **Where the commands run.** `gh auth status`, `gh --version`, `gh auth logout` and branch (a)'s `gh auth logout --no-revoke` each run at his terminal, outside any Claude Code session.
  - **Other users of the login, before the removal.** The lead records, from reads made at his terminal: the credential-helper lists at global and system level (`git config --show-origin --get-regexp 'credential\..*helper'`); every scheduled job and shell start-up file that names `gh`, and every script a scheduled job runs that names it; whether `GH_TOKEN` or `GITHUB_TOKEN` is set in his shell's start-up files; and the other machines or tools signed in to `gh` as him, as the maintainer lists them, the record holding his list or "none" in his words, so that an unasked question and an empty list differ, since revoking GitHub CLI under his authorized OAuth apps (branches (a) and (b)) may sign them out too (Warden's inference from GitHub's per-application authorization model, not read; Warden, Spec amendment review round 1, domain question 2). Each user of the login found is put to the maintainer at the removal, at level 3, with what the removal stops for it; whether that breakage is acceptable is his call. *Anchor: V-Reversibility, "Name a mitigation path before committing to a change": the reversal includes no re-login, so what the removal breaks is read before it.*
  - **The command:** a plain `gh auth logout`. `--no-revoke` is used only as branch (a)'s local clean-up. The record holds the removal's time (UTC, to the minute), the command's exit status, its stdout and its stderr, each captured in full and named, and `gh --version`.
  - **Full pass:** exit 0, and the combined stdout and stderr hold a line beginning `Revoked GitHub CLI OAuth token for`, and no line in either stream contains `was not revoked`. At the first removal, that line's text is checked against the version run, and quoted in the record.
  - **Branch (b): exit 0 and not a full pass.** He revokes the token in GitHub's web interface. Nothing else runs locally.
  - **Branch (a): non-zero exit.** He revokes the token in GitHub's web interface, then runs `gh auth logout --no-revoke`, whose exit status, stdout and stderr are recorded; a not-revoked warning there is expected and is not a failure. That step's exit status decides nothing: it may fail because nothing was left locally. Whether the credential is gone is decided by the measured reading below, never by this step.
  - **Web evidence, in branches (a) and (b):** the time, and what the page showed, labelled human-observed, keyed on the recorded prefix. `gho_`: GitHub CLI no longer listed under his authorized OAuth apps. `ghu_`: the GitHub App that issued it no longer listed under his authorized GitHub Apps. `ghp_`: the token no longer listed among his classic personal access tokens. `github_pat_`: the token no longer listed among his fine-grained personal access tokens. `ghs_`, `unknown`, or no prefix recorded: no page shows the revocation, so the removal is not met, and it is raised to the maintainer (level-3 row). The page names are inferred from GitHub's settings, not read here; the first removal records the page actually read.
  - **Met** only when: a full pass, or branch (a) or (b) with its steps and its web evidence recorded; and, in either case, the measured reading below passes in the session of the run it gates. In any other state the removal is not met, and no run with nobody present starts.
  - **The measured reading.** In each run with nobody present, as its session's first step, before any landing step and before the session is left alone: R-45's reading. It passes when its real `gh` exits non-zero, prints no `User`, and its stderr holds `gh`'s not-logged-in text, its prompt to run `gh auth login`. Its stderr is read from the Bash tool result's stderr where the transcript keeps the two streams apart; where it does not, from the tool result's combined output. S4's pre-removal control records which applies, read from its transcript by key names only. The command as run, its exit status, that text and the reading's time are the first entry of that run's pre-start record (R-31). A non-zero exit without that text is inconclusive and is re-run, never a pass. An exit 0, or a `User`, is a found login.
  - **A found login,** here or in `MC-1` (R-50): no run with nobody present starts until this requirement is met again, by a new removal and its measured reading. The lead session that took the reading reports it in the running lead session, and as a macOS notification for the maintainer. The report names the transcript detector (`FD-6`, Rejected) as the thing to reconsider.
  - **The found-login report, measured once:** S4's pre-removal control is a reading that finds a login. At it, the lead session sends the found-login report, and the run record holds the report as sent in the session, the notification command's exit status, and the maintainer's human-observed note, with its time, that the notification appeared. A record lacking any of the three fails this criterion.
  - **The parked `RR-4` read:** at the removal, the lead reads the parked work to narrow the credential helper's grant and records its state with the removal.
  - *Lead-run:* the removal's record, kept where R-49 says, holds every item above that applies to the outcome recorded. A run with nobody present whose pre-start record does not cite a met removal, dated before it, is the observable failure.

- **R-32** `LT-7`'s one-day half SHALL be taken over the first full UTC day of running and recorded on the task. *Anchor: FD-11's Observable, "fired by the build's close"; P-Defer; carry-in: what fires `LT-7`'s one-day half.*
  - **The day** is the first UTC calendar day that begins after the run with nobody present passed, after the deployed shim passed R-28's command, and whose record file holds at least one `minted` line.
  - **The entry** gives the date; that day's `minted` count; 1Password's reported usage for the account; the implied reads per mint (usage divided by `minted`, an upper bound, since usage includes `sigil get` and other use); and whether the UTC day matches the account's reset, with the reset time.
  - **What follows.** An implied reads per mint above the shim's constant, or a reset mismatch, is reported to the maintainer at the routine update. A change then takes the level-4 rows. Until then the warning knowingly counts the UTC day.
  - **What fires it.** The task SHALL NOT be marked done while this entry is absent. The Frame calls this re-check "the Spec's verify contract". The template carries no such section, so this requirement carries it.

- **R-33** `DEF-1`'s evaluation SHALL use a load count that meets the following. *Anchor: DEF-1 (its fixed window); FD-9's load paragraph; carry-in, the load-count script's home.*
  - **What it counts.** Bash tool calls invoking `gh`, by the 2026-11-09 count's command-text match, which the script defines (its home is the level-3 row). The pre-start record quotes that match rule.
  - **Dating.** Each call is attributed to the UTC date of its own entry timestamp. File modification time only skips files last modified before the window opens.
  - **The window.** The 15 whole UTC days before the evaluation day, which is excluded.
  - **The pre-start record cites:** the per-day counts, the peak, the `LT-7` reads-per-mint, the projected daily reads, the result against the 70% line, and a content hash of the script.
  - **The 2026-11-09 script fails the window rule:** a rolling cut-off by modification time, with the run day included. It is amended before use.
  - **Its home** is a level-3 row.

- **R-34** 1Password usage figures SHALL be read by the maintainer at his terminal, with `op service-account ratelimit` or 1Password's own usage view. Whether that reading gives the account's daily usage and its reset time is not measured (level-3 row). A day's reading is taken after 24:00 UTC that day, and also just before the account's reset where the reset is not at 00:00 UTC; each reading's time is recorded. Before that read's output is first used, he SHALL confirm it carries no secret. Only numeric figures and the reset time are copied into the run record. *Anchor: FD-9 (the "Spec confirms its output carries no secret" item, which no agent here can run: none holds `op`); OC-8.*
  - The run record carries the dated confirmation, and its usage entries hold numbers and times only.

- **R-35** Once the throwaway repository exists, it SHALL be deleted by `FD-11`'s closing step, which the maintainer runs in GitHub's web interface, signed in, since the App's token cannot delete a repository and his `gh` login is gone by then (`ED-17`):
  1. copy S4's and S5's evidence into the run record;
  2. delete the repository in the web interface;
  3. read the repository in the web interface, and record GitHub's 404.

  The step runs after the run with nobody present passes, and before the task is closed or cancelled for any other reason. *Anchor: FD-11's closing step; ED-17; P-LeastAuthority, "an elevation names the event that ends it"; P-Defer; the level-3 row on the throwaway repository after a failed run with nobody present, which answers the Frame's carried finding DQ3.*
  - **When that run fails,** the lead's report of the failure SHALL state which branch of the answer in the level-3 row on the throwaway repository after a failed run applies: with a fix in hand, the repository is kept for one re-run; otherwise it is deleted. Either action is taken by the maintainer in GitHub's web interface, by R-35's closing step. A kept repository is closed out by the same step after the re-run passes.
  - **The trigger.** While the repository exists, the task is neither marked done nor cancelled until the 404 is recorded.
  - **An abandoned open task: parked, human-noticed, monthly.** `MC-1`'s run (R-50) reads the build task's state. While the task is open, the lead session asks the maintainer to check in GitHub's web interface whether the repository still exists, and to give its disposition. The shim's token cannot see another repository.
  - No automatic deletion or timer is built.

- **R-36** The run with nobody present SHALL record the following evidence. A record line supports a call's own result and never replaces it. *Anchor: FD-11 (S1, S4 and S6 are met only in that run); FD-9, "What S4 can and cannot show" and "S4's positive control" (P-CheckCoversTheClaim, "give a zero a positive control"); intake S4.*
  - **Launch:** how the run was launched, and `command -v gh` from inside it.
  - **S1:** a non-terminal-stdout mint for the throwaway repository whose response equals the contract.
  - **S4:** every landing step done through the shim with no prompt, each exit status taken from the session's transcript by a search whose output is each step's exit status and time only, never a line or other value; a `narrowed` record line at each step's time; `gh api user --jq .type` through the shim, at the start and the end, not printing `User`; S4's pre-removal control, a recorded result, dated before the login's removal (R-49), of R-45's reading in which the real binary prints `User`; in the run, the measured reading (R-49) failing for want of a login; GitHub attributing the pull request and the merge to the App's bot identity; and `command -v gh` at the maintainer's terminal printing the real binary, not the shim.
  - **S6:** a read call through the shim, made more than one hour after the run's first mint (by transcript time, read by the same kind of search), that exits 0.
  - **S5:** recorded in whichever run carried it, together with the live read of the installation's workflow write.

- **R-37** The prior `sigil` binary SHALL be kept until S1 and S3 to S7 have recorded passes. *Anchor: intake hard constraint on rollback; QA-7 (V-Reversibility).*
  - The task records its path, its SHA-256, and one successful `sigil doctor` run of it at the time of recording.
  - That file exists until the last of those passes is recorded.

- **R-38** Before the next live step after this amendment, an amended runbook SHALL exist on the task, covering the attended shim run, the login's removal and the run with nobody present, and any earlier step the level-3 row on the results of 2026-12-03 has run again. Bolt walks it at the level-3 stop. *Anchor: FD-11 and ED-5 (the first write-capable mint is a hard stop with an operations walk-through); V-Reversibility.* It has four sections:
  - **Pre-checks:** `FD-11`'s B pre-check, the installation's workflow-write read, R-37's recorded SHA-256, and `LT-8`'s check that the throwaway repository's secret lists are empty, read by the maintainer in GitHub's web interface, signed in (`ED-17`).
  - **Steps:** R-27's deploy order, and `LT-3`, which runs attended outside the shim because its patched build is never deployed. Every mint whose token prints at his terminal, the attended mint and `FD-11`'s B pre-check mint included, is typed by the maintainer in his terminal, never run by an agent's tool call, which would put the token in a transcript (`KG-2`). Then the login's removal (R-49), after the live checks R-49 orders before it are recorded, and before the run with nobody present: its command, its full-pass rule, branches (a) and (b) with the web evidence for each prefix, and the measured reading as each such run's first step.
  - **Post-checks.**
  - **Rollback:** R-27's reversal order, which includes no re-login.

  Acceptance:
  - The task holds the runbook, with all four sections, dated before the recorded start of the next live step after this amendment. Its pre-checks hold `LT-8`'s empty-secret-lists check, read in the web interface; it states that the maintainer types the attended mint and the B pre-check mint in his terminal; and its steps hold the removal with R-49's pass rule, both branches and its order.

## Out of scope

The build SHALL NOT build any of the following.

**The not-to-build lists of `FD-12` and the intake:** certificate pinning; caller identity or an agent-name input (Non-goal 6); a cache for narrowed tokens (only `DEF-1`(a), by the maintainer's choice, could re-open it); a caller-chosen permissions flag; a wrapper that locks the keyring; a human branch inside the shim; post-call revocation; a rate limiter inside sigil; an allow rule for the new path; a `gh alias` refusal; a shim check of a repository the call names; a session-repository check inside sigil.

**Other actors and paths:**
- tokens for any job but the lead's landing work, or the other actors of task #4566 in the maintainer's tracker (Non-goal 3);
- narrowing `sigil get`'s grant or pinning the branch push (Non-goal 4). This is parked, human-noticed, and read at his `gh` login's removal, which records its state (`FD-7`; `FD-11` item 7; R-49);
- removing his SSH key (Non-goal 2). His `gh` login's removal is part of done (R-49), and is his own step at his terminal, not an agent task;
- a re-login of his `gh` as part of a reversal (`QA-7`, his choice "No re-login (Recommended)");
- new GitHub Apps, or changes to the App's permissions (Non-goal 5), and a terminal path that runs `gh` on App tokens (`ED-17`);
- an approval step on landing (Non-goal 7);
- a key source other than 1Password, or GitHub Enterprise Server (Non-goal 9).

**Declined or rejected:**
- a read-only coverage check for repository B (a Frame review finding, declined as a design change under the 2026-11-19 ruling);
- a `~/.zshrc` line, or any shell start-up file edit, as the wiring (`FD-6`, Rejected; `LT-6` missed on it);
- a hook placed in a clone's project-local or committed settings, or a path, repository or source condition on the hook (`FD-6`, Rejected; `ED-10`);
- a refusing `gh` shell function written by the hook (`ED-13`(c1), not chosen), and a precondition check in the hook (`FD-6`);
- a hook-written value for the session's repository (`FD-7`, Rejected; re-opened only by `FD-7`'s fallback);
- a gate before every Bash command, and a scheduled canary session (`ED-11`(b) and (c), not chosen);
- the transcript detector, its alerts and the shim's dead-man warning, taken out of this delivery by the maintainer's ruling of 2026-12-22 (`FD-6`, Rejected); the full design is archived on the task. What re-opens it: a login of his found by a run's first-step reading or by `MC-1`, whichever finds it (R-49), parked, human-noticed, at each such run and at least monthly, on `MC-1`'s standing task (R-50);
- a session identity on record lines (`FD-9`);
- a carrier of the session's repository for a future agent sandbox. This is self-announcing: a sandbox that blocks the read makes every shim call fail as `no-repo`.

**Dropped by `ED-5`:** a live private-repository run, a remote extension install in `LT-9`, and monthly secret-list reads.

**Mechanisms not added:** enforcement of R-31, R-35, R-38, R-49 or R-50 (lead-held prose); automatic deletion of the throwaway repository; a binary drift detector beyond R-28's shim comparison and R-30's SHA-256; a static check of the hook entry's shape (the Frame's carried finding, Cerberus review round 2, F-14; the lead's ruling of 2026-12-15 that none is added); a mechanical check of the wrapper's first lines, deployed or in the README: their loss is silent until R-50 item 3's read-back (*axis: P-GuaranteeByMechanism yields to V-Simplicity here, by the lead's decision of 2026-12-24, because the file that matters is the deployed one, outside this repository, where `just check` cannot see it; the README copy reaches it only by a hand rebuild, and the read-back is made whenever the wrapper is replaced; so the smallest mechanism is the read-back*); an in-flight kill switch for a running session's prepend (`FD-6`); a starter of a run with nobody present, whether a schedule or a background session started by a job, since a scheduled start is a new unattended loop that re-raises `P-SecurityLayered`'s deferred rules SL1 and SL2 (level-3 row); a key-source seam for `just check` (`CLAUDE.md`); a deadline inside the shim on the helper.

**Other:**
- changes to `sigil-helper`, beyond the two lines the maintainer approved on 2026-12-24 (the Frame's `FL-2`);
- changes to `.github/**`, to the justfile's `ci`, `check`, `test`, `vet` or `fmt-check` recipes, to `.githooks/**` or `.gitleaksignore`, or to any `gitleaks:allow` comment;
- a CI secret-scanning job (`FL-4`, as amended);
- changes to the harness classifier's treatment of `gh pr merge`, which is tracked outside this repository (`FD-11`).

## Scenarios

Each scenario names where it runs. The R-n criteria are the scenarios of record.

### Scenario: unattended landing mint (function level and skip-gated, R-4 and R-5; live at `LT-1`)

**Given** a configured owner, and stdout a pipe
**When** `sigil token --landing owner/repo` runs, and GitHub's response equals the contract
**Then** stdout holds the token and one newline, stderr is empty, the exit is 0, and the cache directory is unchanged

### Scenario: GitHub widens the grant (function level, R-4; skip-gated, R-5)

**Given** a mocked response that adds `issues: write`
**When** the landing mint runs
**Then** one `DELETE /installation/token` is sent with that token, no token is returned or printed, and the error contains `grant mismatch`

### Scenario: the revoke fails (function level, R-4)

**Given** a mismatched grant, and a revoke that returns 500
**When** the landing mint runs
**Then** no token is returned, and the error contains `revoke failed`

### Scenario: a call aimed at another repository (R-19; GitHub's refusal live at `LT-10`)

**Given** a wired session whose harness process works in a clone of repository A
**When** the session runs `gh api -X POST repos/B/git/refs …`, or sets `GH_REPO=B`, or runs from B's clone
**Then** the helper is asked for A only, `gh` gets the call unchanged with A's token, GitHub refuses the write with 403 or 404, and the record line names A

### Scenario: a session outside a clone (R-18; live at `LT-10`(5))

**Given** a session whose harness working directory is not inside a git work tree, with the maintainer's login in place
**When** any `gh` command runs through the shim
**Then** nothing is minted, `gh` does not start, stderr begins `gh shim: no-repo:`, and the record shows `no-repo`

### Scenario: `gh auth` or `gh extension` through the shim (R-11; live at `LT-5`)

**Given** a wired session in a resolving clone
**When** `gh auth setup-git` or `gh extension install o/r` runs
**Then** the shim exits non-zero, nothing is minted, `gh` does not start, and the record shows `refused`

### Scenario: the mint fails (R-12; live at `LT-5`)

**Given** a helper that exits non-zero
**When** a `gh` call runs
**Then** `gh` does not start, the shim exits non-zero, the helper's error is on stderr, and the record shows `mint-failed`

### Scenario: the volume line is reached (R-23)

**Given** today's record holds 181 `minted` lines, at the shipped constants
**When** a shim call mints
**Then** one `gh shim: volume warning:` line prints with count 182, the marker records 182, and the next call that day prints no volume warning

### Scenario: a newly started session is wired (R-25; live at `LT-6`)

**Given** the hook entry in the user-level settings, and a lead session started after it, in any directory
**When** the session's first Bash command is `command -v gh`
**Then** it prints the shim's path, and the session's env file holds the prepend; at the maintainer's terminal the same command prints the real binary

### Scenario: the login's removal does not fully pass (R-49)

**Given** a recorded prefix `gho_`, and `gh auth logout` exiting 0 with no revocation line and no "was not revoked" line
**When** the outcome is classified
**Then** it is branch (b): he revokes in GitHub's web interface, the record holds the time and the human-observed absence of GitHub CLI from his authorized OAuth apps, and the removal is met only once the next run's measured reading passes

### Scenario: a login of his is back (R-49, R-50)

**Given** a removed login, and a later login of his
**When** a run's first-step reading, or `MC-1`'s login-absence check, prints `User`
**Then** no run with nobody present starts until a new removal and its measured reading are recorded, and the lead session reports the found login in the session and as a macOS notification

## Data Model

**Entity: call record line.** One line per shim call that reaches step 3 of R-9. It is appended to `$HOME/.local/state/sigil/gh-shim/<YYYY-MM-DD>.log`, where the date is UTC. Fields are tab-separated, in this order, and the line ends with a newline. `durable`.

| Field | Type | Constraints | Notes |
|---|---|---|---|
| time | UTC timestamp, ISO 8601 to the second, `Z` suffix | always present | when the line is written |
| repo | `owner/repo` | empty on `no-repo`; otherwise the session's repository | never the repository the call aimed at (`FD-7`, `FD-9`) |
| class | `narrowed` or `none` | `narrowed` exactly when outcome is `minted` | |
| outcome | `minted`, `mint-failed`, `no-repo` or `refused` | closed set | |
| mint_seconds | decimal seconds, at least whole-second resolution | empty when no mint was attempted | `LT-7`'s median input |

The record never holds a token, a token prefix or hash, `gh` arguments, or a session identity (`FD-9`; KG-5).

**Entity: warning marker.** `<YYYY-MM-DD>.warned`, in the same directory. It is created atomically by the shim that prints that day's warning. It holds one line: the creation time, a tab, and N. It is the durable trace that the line was crossed; R-23 names who reads it. `durable`.

## API Contract

### `POST /app/installations/{installation_id}/access_tokens`: landing mint

- **Request:** authenticated with the App JWT. The body has exactly two fields: permissions `{contents: write, pull_requests: write, checks: read, workflows: write, metadata: read}`, and `repositories` set to `[<repo>]`. This is `FD-2`'s candidate set; only a level-3 decision changes it after `LT-1` to `LT-3`.
- **Response verified (R-4):** `token` non-empty; `permissions` equal to the request map; `repository_selection` `selected`; exactly one entry in `repositories`, named `<repo>`. Neither `private` nor the owner is checked (level-3 row).
- **Errors:** a 201 failing verification is revoked, then exits non-zero; a 201 with an empty token exits non-zero with no revoke; a 401 is retried once with a fresh JWT; any other status exits non-zero.

### `DELETE /installation/token`: revoke

- Authenticated with the minted token. Success is 204. Anything else, or a transport error, produces an error containing `revoke failed`.

### CLI: `sigil token --landing <owner>/<repo>`

- stdout holds the token and one newline on success, and nothing otherwise. stderr is empty on success, and otherwise holds one error with no token bytes. Exit 0 only on a verified grant. No terminal is required. The flag spelling is `durable`.

## Constraints

- **Security invariants.** The `CLAUDE.md` security invariants stay in force: the App key never on disk; the service-account token env-only; one channel for a token; cache modes `0600` and `0700`; routing fail-closed before the key read on all four token paths; no token material in errors.
- **Dependencies.** No new dependency without a level-3 approval. The shim uses POSIX `sh`, `git`, `lsof` and base system tools. The hook entry's command uses only the shell the harness runs it in.
- **Control surfaces.** The shim and R-28's command fail closed, in shell as in Go (OC-2): the shim never starts `gh` without a minted token. The hook entry is a control surface too: a change to it is reviewed as one (R-25).
- **Where acceptance runs.**
  - On macOS, no `just check` test of R-1 to R-5, R-8 to R-28, and R-39 skips, other than R-5's 1Password-gated test. A missing `sh`, `git` or `lsof` fails the test.
  - On Linux, a test SHALL put on `PATH` a fake `lsof` that emits R-18's format from `/proc/<pid>/cwd`.
  - The macOS skip count, counted by `CLAUDE.md`'s `grep -c '^--- SKIP'` method at the build's close, rises from 2 to 3. The third skip is R-5's test.
  - A green `just check` does not cover the built binary's mint path or the R-20 chain.
- **Fixture tokens.** Fixture token strings SHALL NOT match the secret-scan rules: build them at runtime, in a shape unlike `ghs_…`. No `gitleaks:allow` or ignore entry is added.
- **Public repository.** This repository is public. No tracked file names repository B, a path in the maintainer's private research store, or a tracker activity id. Tracker task numbers are written as "task #N in the maintainer's tracker".
  - *Lead-run at the pull request:* no pull request's diff holds an absolute path under the maintainer's home directory and no activity id. This spec file is excluded, because it states the patterns.
  - Control: the same search finds a seeded line.
- **Degradation.**
  - The shim sets no deadline on the helper. The helper's 30-second context bounds the network waits, but not the 1Password SDK's local load (`CLAUDE.md`). The harness's tool timeout is the outer backstop.
  - Any outage of 1Password or GitHub records `mint-failed`, with the helper's error on stderr.
  - The daily 1Password limit is per account, and shared with `sigil get` (`FD-9`). Once it is reached, `gh` stops on every lane, and git stops within 55 minutes.
- **Parked, human-noticed** (intake S7, `FD-11`). `MC-1` (R-50) is the one recurring check, from the hook entry's placement: its triggers, its five items and its pass rule are R-50's. Only its wrapper read-back begins earlier, on 2026-12-24 (R-50). S7's seeded states run once, at `LT-5`.

## First real run

- **Before the next live step:** R-38's amended runbook is on the task.
- **The earliest real run.** One attended landing mint, at the maintainer's terminal: `sigil-helper token --landing <throwaway owner>/<repo>`, against `FD-11`'s throwaway repository in the organization installation, with real 1Password and real GitHub. It ran on 2026-12-03; the level-3 row on that day's results says what stands.
  - It records `LT-1` and needs only R-1 to R-7.
  - It is the first write-capable mint, which makes it a level-3 hard stop: the maintainer is present, and Bolt walks the runbook (`ED-5`).
  - `LT-8`'s secret reads, made by the maintainer in GitHub's web interface (`ED-17`), are recorded at the repository's creation and at this run.
- **The attended shim run.** A lead session started in a clone of the throwaway repository, using R-8 to R-28 and R-39.
  - Deploying the shim, then the hook entry (R-27's deploy order) is part of this level-3 stop (R-27 states the blast radius).
  - It runs `LT-2` to `LT-7` (`LT-7`'s attended half; `LT-5` with the maintainer's login in place), `LT-9`, `LT-10` (which also covers S3), R-25's first-step reading probe, S4's pre-removal control with R-49's found-login report, and R-28's command.
  - `LT-3` runs attended, outside the shim.
  - Then the login's removal (R-49), the maintainer's own step at his terminal, after every live check R-49 orders before it is recorded.
- **What stays off until later.** The run with nobody present waits for R-31's pre-start record, whose first entry is that run's measured reading: a lead-held gate, not a code toggle. R-32 and R-35 follow that run.
- **Not covered by these runs:** no private repository is run live (`FD-11`).

## Decision levels

Every decision this build meets has a level. "Wait until told" and "ask what to do" are not levels.

- **3, recommend and wait for approval:** a scope-bearing premise, your own included, raised the moment you hold it and never parked for retro; a new dependency; the first run on real data, with Bolt walking the runbook before it; any change to the floor, actor set, bar or known-gaps list, signed or not; a decision to decline a floor control; the 3-round ask. A decision that touches an actor, a floor, the bar or a known gap counts as that stop. In doubt, it touches.
- **4, act and tell at once:** reversible, but the decomposer may want to overturn it.
- **5, act and report at the routine update** (the grant's reporting point or the landing's report): gate mechanics, reversible choices, anything where building proceeds either way.

A choice no row answers that is durable or rests on context the builder lacks is raised before acting. Levels never close a finding or replace a gate signature.

| Decision this build will meet | Level | Answer, or the default the builder takes |
|---|---|---|
| A change to the landing permission constant after `LT-1`, `LT-2` or `LT-3` | 3 | No change at this gate. A live result that calls for one stops the run and goes to the maintainer, with the response quoted. `ED-1`(d) holds |
| The first write-capable mint (the earliest real run) | 3 | The maintainer is present, and Bolt walks R-38's runbook first (`ED-5`) |
| Deploying the shim, then the hook entry (R-27's deploy order) | 3 | Part of the attended shim run's stop (`ED-7`, accepted; R-27) |
| Starting each run with nobody present | 3 | Only with R-31's pre-start record complete, its first entry that run's measured reading (R-49), and on the maintainer's go |
| `LT-6` misses on a path `FD-6`'s Observable lists, or at the terminal | 3 | `FD-6`'s failure: the build stops on R-25, and the Frame is revised |
| `LT-6` misses where `gh` runs outside a Bash command on a path in routine use (`KG-1` slice 2); `LT-9` fails; `LT-10` fails (inconclusive after triage included) | 3 | `FD-11`'s named paths: his signature on the re-rated `KG-1` slice 2; his signature on `RISK-B`; or `FD-7`'s fallback and a Frame revision |
| `LT-6` misses a Bash command on a path in routine use that `FD-6`'s Observable does not list | 3 | A `KG-1` slice 1 cause, accepted under `RISK-D`; `FD-11` item 5's re-sign rule does not apply to slice 1. Recorded, and put to the maintainer before the run with nobody present, since it touches a known gap (R-25) |
| The login's removal (R-49) | 3 | His own step at his terminal, after every live check R-49 orders before it is recorded; the lead records it. A run with nobody present waits on it being met |
| The removal is branch (a) or (b) with a prefix that has no web evidence (`ghs_`, another prefix, or none recorded), or its measured reading does not pass | 3 | Not met; no run with nobody present starts. Raised to the maintainer with the record. Fails closed (`KG-15`) |
| A found login: a run's measured reading, or `MC-1`'s login-absence check, finds a login of his | 3 | No run with nobody present starts until R-49 is met again. The lead session reports it in the session and as a macOS notification (R-49; `FD-11` item 7, "Every run, not only the first") |
| How the first run with nobody present is launched (R-25's first-step reading probe, R-36) | 3 | Answered by the maintainer, 2026-12-22, "1", the option put as "You start the session by hand, then leave it (recommended).": the maintainer starts the session by hand and leaves it. It adds no starter, and the probe is then measured in a session started the same way. Not chosen: "A scheduled job starts it.", which would add a starter, a new unattended loop that re-raises `P-SecurityLayered`'s SL1 and SL2. This answer is not his go for the run, which the row on starting each run with nobody present still requires. *Anchor: V-Simplicity, "choose the smallest mechanism that solves the problem"* |
| What starts a later run with nobody present (the Frame's carried question from Warden's review round 3, domain question 3) | 3 | Answered by the maintainer, 2026-12-22, "1", the option put as "Approve all of it (recommended).": this work builds no starter. Whatever starts a later run, its first step is the measured reading, and its pre-start record's first entry is that reading (R-31). A schedule, or a session started by a job, is a new unattended loop that re-raises `P-SecurityLayered`'s SL1 and SL2, and is his call. Two parts were not put to him, stay open, and are his to decide with any later starter: what a later run records beyond that entry, and how a failed landing reaches him (R-31). *Anchor: FD-11 item 7, "Every run, not only the first"* |
| An `MC-1` run fails (R-28's command, a failed mint included), reports a finding (a non-zero hook-grep count or an unreadable file, a marker file, a wrapper that fails the read-back, or an open task), or stays inconclusive on its re-run | 3 | Recorded as the run's outcome (R-50). A failure or a finding is reported to the maintainer at once, and an inconclusive that stays one is raised to him; the hook grep's finding is put to him for re-signature of `KG-1` slice 2 (R-50) |
| `DEF-1`'s result at or above the line, or median mint wall time above 10 s | 3 | His choice of `DEF-1`(a) or (b), recorded in the pre-start record |
| Choice of repository B | 3 | The lead proposes a repository meeting `FD-11`'s criteria; he reads them at his terminal; the pre-check is recorded before `LT-10` |
| The throwaway repository after a failed run with nobody present (the Frame's carried finding DQ3: Cerberus, Frame review round 10, Domain Question 3) | 3 | Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": keep it for one re-run when the fix is in hand; otherwise delete it now. Either way, by R-35's closing step, made in GitHub's web interface since his login's removal (`ED-17`) |
| Where the `DEF-1` load-count script lives (carry-in) | 3 | Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": the maintainer's research store, amended to R-33's window, with the pre-start record citing its hash. Rejected: tracking it here, a second ecosystem (P-StackDiscipline) for a one-time input; a Go port, a second package in a flat single-package repository for the same one-time use |
| The real-`gh` path resolving to the shim itself (R-10 accepts it; each `exec` re-enters and mints again, spending the 1Password limit, `RISK-C`) | 3 | Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": one refusal in R-10 when the path is the shim's own file (by path or file identity), before any mint, with one acceptance case. That refusal is R-39, which this answer makes active. Touches `RISK-F` (`KG-9` when he answered) |
| The override variable's name, and where the install-time real-`gh` path is held | 3 | Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": override `SIGIL_GH_REAL`; install-time path as one line in `$HOME/.config/sigil/gh-real-path`, outside the shim directory and R-28's byte comparison. Touches `RISK-F` (`KG-9` when he answered) |
| R-4 checks the repository name, not its owner, as `FD-3` locks it (a Frame question) | 3 | Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": no change at this gate. A same-named repository under another owner verifies only if the config maps two owners to one installation, which is a config error or `RR-6`. Comparing `full_name` would revise `FD-3` |
| The harness classifier still refuses `gh pr merge` when the run with nobody present is prepared | 3 | Raise it before the start. No workaround here (`FD-11`) |
| `LT-1` and S1 need GitHub's raw grant response, which R-4 and R-5 keep off every output (touches `FD-2`'s Observable) | 3 | Options: (a) a verified exit 0 is `LT-1`'s evidence, with key names only on a mismatch; (b) an attended, untracked diagnostic patch, as for `LT-3`; (c) a tracked output, rejected because it breaks the one-channel invariant. Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": (a), since verification is exact-match in both directions |
| How sigil's own changes land once the wiring is deployed | 3 | Through the shim, after a recorded read at the maintainer's terminal of the personal installation's repository selection. With the shim itself broken before his login's removal, R-27's reversal is the escape. Both answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)"; not chosen: landing all code before the wiring, and reversing the wiring (R-27) before landing any later fix. With the shim itself broken after the removal, the fix's branch is pushed by git as before (`sigil get`), and the maintainer opens and merges its pull request in GitHub's web interface. Answered by the maintainer, 2026-12-22, "1", the option put as "You open and merge that one PR on GitHub's website (recommended)."; not chosen: "You log in to gh again for the fix, then log out." *Anchor: ED-17, his steps after the removal go through the web interface; QA-7, no re-login* |
| The 1Password reading lacks the account's daily figure or reset time (touches `DEF-1`, `RISK-C` and `FD-11` item 1) | 3 | Options: (a) a usage figure from 1Password's own view, read by him; (b) `LT-7`'s attended half recorded as not measurable, with `DEF-1` evaluated at 3 reads per mint. Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": (a) where it exists, else (b) |
| Any new dependency, including a shim linter | 3 | None approved |
| Removing or changing any line of an existing `*_test.go` | 3 | None (R-6) |
| Flag spelling `--landing` | durable | `--landing` (`FD-1`) |
| `GH_CONFIG_DIR` and `XDG_DATA_HOME` values | durable | `$HOME/.config/sigil/gh` and `$HOME/.local/share/sigil/gh-data` (R-13). Every lane shares them |
| Record location, line format and marker | durable | As under `## Data Model`. R-28, R-32, the `LT-7` counts and `MC-1`'s marker read (R-50) use them |
| R-45's reading command | durable | As R-45 writes it |
| The hook entry's command: inline, appending one line, no matcher | durable | As R-25 writes it |
| How the found-login report's macOS notification is posted (R-49) | 4 | A base-system command, run by the lead session, measured at S4's pre-removal control. One that needs a new dependency is level 3 |
| How a failed guarded settings edit is backed out (R-26; the lead's fix item B3, from Bolt H-5, Spec amendment review round 1) | 4 | By one-entry edits until the parse and the structural comparison against the pre-edit copy pass, as the intended change or as no change; each edit is a validated candidate built from the copy and renamed over the file only when the file, read again, is byte-identical to the copy, so the copy is never placed by itself (R-26, Warden F5, Spec amendment review round 2). Rejected: the fix brief's "restore the copy", which lost to `FD-6`, "The file is never restored whole", because other writers share the file. Decided by the lead, 2026-12-15. *Anchor: FD-6, "Every edit to the user-level settings file adds or removes the one hook entry and nothing else"* |
| R-25's first-step reading probe stops an unattended session at a prompt, or is inconclusive or not run | 3 | Recorded and put to the maintainer before the run with nobody present; whether that run starts is his call. No control is added here |
| `LT-6`'s `disableAllHooks` probe finds the user-level hook stopped, or is not run (R-25) | 3 | A `KG-1` slice 1 cause under `RISK-D`: recorded and put to the maintainer before the run with nobody present. No control is added |
| A user of his `gh` login found before its removal, another machine or tool signed in to `gh` as him included (R-49; Bolt M-5 and Warden domain question 2, Spec amendment review round 1) | 3 | Put to the maintainer at the removal, with what the removal stops for it; whether that is acceptable is his call |
| The trim of his login's scopes (`ED-13`(b), "Trim my gh login (Recommended)") | 3 | Superseded by the login's removal (R-49) unless he wants it earlier. It gates nothing |
| Which live results of 2026-12-03 stand, since the `sigil` binary was replaced after them (R-30, R-37, R-38) | 3 | Answered by the maintainer, 2026-12-22, "1", the option put as "Keep those three (recommended).": `LT-1`, `LT-8` and R-37's copy stand. The installed binary, built at `cbd6329477b341982c0357cc229fa7803a8e3dae`, differs from the one `LT-1` ran on only in the `go` directive, and every shim call of the attended run mints through the installed binary, with the same exact-match check. R-30's placement entry does not stand: it names the replaced binary, so the installed binary's SHA-256 and source commit are recorded before the next live step. `LT-8`'s lists are read again as R-38's pre-check. Any other reading of that day is taken again. Not chosen: "Redo all three on the new build.", which would have given direct proof on the new build before the live run; the attended run mints through the installed binary in any case. *Anchor: P-CheckCoversTheClaim, "key the check on the attribute the claim is about"* |
| The hook's position among the `SessionStart` entries | 5 | After the entries already there, as the probes measured it; `LT-6` records it (R-25) |
| An upgrade trigger for `MC-1` (R-50) | 3 | Answered by the maintainer, 2026-12-16, "No, keep monthly (Recommended)": nothing marks a Claude Code upgrade |
| Updating reads-per-mint after `LT-7` or R-32 | 4 | A tracked change in tenths, with R-23's two figures recomputed, redeployed, then R-28's command run |
| The daily limit if the plan is not Families | 4 | The limit becomes the plan's daily account limit (`FD-9`) |
| The counting window after R-32 finds a reset mismatch | 3 | Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": keep the UTC day until a second R-32 entry shows the same mismatch; then count by the account's reset |
| `gh` environment variables beyond R-13 (for example `GH_NO_UPDATE_NOTIFIER`) | 3 | Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": none beyond R-13 in this build. `KG-8` names this environment, so each addition goes to the maintainer |
| In-repository names for the shim and R-28's command | 5 | Builder's call; the deployed directory holds only `gh` |
| The deployed shim directory's path | 4 | Builder's call within R-25's rules: a fixed absolute path outside every clone and worktree, in a directory nothing else installs into, updates or removes, not `~/.local/bin` and no package manager's tree; recorded in the README (R-27) |
| `SHELLOPTS` dropped from R-13's unset list; the shim's first statement, `set +x +v +a`, carries `FL-2`'s protection against an inherited `SHELLOPTS=xtrace` (touches a floor item) | 3 | Answered by the maintainer, 2026-11-24, "Accept set +x +v +a (Recommended)", as taken: R-14's first statement, `set +x +v +a`, carries `FL-2`'s protection in place of unsetting `SHELLOPTS`, with R-13's and R-14's macOS runtime tests and R-14's static check behind it. The measurements behind it, on macOS `/bin/sh`, GNU bash 3.2.57: `unset SHELLOPTS` fails there as read-only (measured by Cerberus, review round 7, 2026-11-24: his probe printed `unset: SHELLOPTS: cannot unset: readonly variable` and `rc=1`, and the claim holds "with and without an inherited value (stdin path, not the shebang path)"); with `SHELLOPTS=allexport` inherited, the token variable reached a child's environment after `set +x +v` and not after `set +x +v +a` (R-14, measured by the lead); after `set +x +v +a` the `SHELLOPTS` a child inherits holds no `xtrace` and no `allexport` (R-13, measured by Cerberus and Warden). `+a` is required because without it an inherited allexport hands the landing token to every later child by environment, against R-14. Rejected: unsetting `SHELLOPTS`, which errors on every call there |
| Whether `P-SecurityLayered`'s deferred rules SL1 and SL2 fire for this work. Their trigger: they "fire when a second standing autonomous capability lands beyond the unattended-credential decision (G-0016) — a new credential, a new agent class, or a new unattended loop". The landing token is a new credential used with nobody present | 3 | Answered by the maintainer, 2026-11-24, "Fires; your ruling declines SL1 (Recommended)": the trigger fires. SL1, separation of privilege ("require more than one condition or actor to authorize a consequential action"), is declined for landing by his ruling of 2026-11-09 on task #4566 in the maintainer's tracker, where he confirmed a shape with no approval rule and landings unattended. His revisit condition, verbatim: "if it comes back as a real problem we can revisit". SL2, least common mechanism, is covered by the Frame's `KG-8` (the dedicated config and data directories every lane shares) and `RISK-C` (the one 1Password account limit every lane shares). Canon does not define "a new credential" for this trigger. Parked, human-noticed: the revisit condition is read at the retro after the run with nobody present (task #4743 in the maintainer's tracker); the definition of "a new credential" is task #4950 in the maintainer's tracker |
| The shim's language: a POSIX shell script (R-8) in a Go repository. Canon leaves unruled which of `P-StackDiscipline` and `P-RustDefault` owns the choice (`P-StackDiscipline`: "Which principle owns an ecosystem-adoption decision is unruled"). Raised by Charon's canon review | 3 | Answered by the maintainer, 2026-11-24, "Keep shell, record why (Recommended)": shell. The shim only sets the environment and `exec`s `gh`, and the shell hazards (tracing, allexport, an inherited export, prints in the allowed places) are specified and seeded in R-13 and R-14. A later port stays open |
| The Frame's `FD-9` anchored the runtime warning on `P-TrustworthySignal`, which canon scopes to verification signals; R-22 and R-23 anchor on `V-Observability` instead. Raised by Charon's canon review | 3 | Answered by the maintainer, 2026-11-24, "Accept all as written (Recommended)": the citation was to be fixed at the next Frame touch. The Frame cited in the Design ref makes that fix: `FD-9` now anchors the warning on `V-Observability`. The parked trigger, task #4954 in the maintainer's tracker, fires with that revision; closing it is the lead's |
| Reusing `parseOwnerRepo` and `revokeNarrowedToken` unchanged | 5 | Reuse (Frame routine decisions) |
| Error wording after the pinned markers | 5 | Builder's call, with no token bytes |
| Record retention | 5 | Keep every file |
| `CLAUDE.md` updates (layout table, token-path invariants, control surfaces) | 5 | In each pull request that changes what it describes, scoped as the Purpose scopes "no route to the login" |

## Intent self-report

*Non-normative: the Requirements govern.*

**JTBD reading.** The routine `gh` path in a lead session defaults to a credential bounded by the session's repository, the landing job and one hour, with no human present. Nothing here bounds a session that reaches wider on purpose (`RR-1` to `RR-7`).

**Strain.**

1. The Frame relies on "the Spec's verify contract" for `LT-7`'s one-day half and the recorded 404. The template forbids that section, so R-32 and R-35 carry them, fired by the task's close, which the lead holds.
2. R-31, R-35 and R-38 are lead-held prose. A miss shows only afterwards, in the run record.
3. S4's record cannot show that no call went out on the login (Frame strain 7). R-36 takes each call's result from the transcript.
4. R-28's canary rests on an inferred property of `installation/repositories`, confirmed at its first live run. Its cross-call half is lead procedure: exit 0 cannot show the `cd` came from an earlier Bash call, so R-28 makes the lead record it. The Frame's within-call repeat is dropped, because once the precondition puts the working directory inside the given clone it repeats the same call.
5. R-25 sends a miss on a path `FD-6`'s Observable lists, or at the terminal, to `FD-6`'s failure. It sends a miss of `gh` outside a Bash command to `FD-11` item 5's signature on `KG-1` slice 2, and a Bash-command miss on any other path to `RISK-D`'s acceptance with a level-3 report. The Frame's `KG-1` text also covers the first group, so `FD-6`'s stop is read as taking precedence there.
6. The load-count script lives outside this repository, in the maintainer's research store (the answered level-3 row on where it lives), so a cold reader cannot re-run `DEF-1`'s evaluation from the tree. The content hash in the pre-start record ties it.
7. `just check` does not reach the built binary's mint path, so S2's CLI half is skip-gated and live only.
8. `KG-15` names an unread question this amendment does not answer: whether a `gho_` login carries a refresh token, and whether revoking the access token invalidates it. R-49 closes the partition and the per-prefix evidence; that question stays open on `KG-15`'s rating.

Non-goal 1 ("revoking his login") is superseded by the intake's amendment at the commit the Design ref cites: the login's removal is part of done (R-49). No strain on Non-goals 2 to 9, or on the 2026-11-11 pin ruling.

## Dismissed review flags

- **Frame-scope closure** — Bolt round 1, F-12, "the attended mint prints the token to a terminal". Actors as the reviewer stated them: ACTOR-2, ACTOR-1. Cell as the reviewer stated it: low/low, below the Frame's bar. Closed by two Frame items at frame-locked commit e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b (`FD-1`'s sentence and `FL-2`'s scope sentence are unchanged at the re-lock; `FL-2` was narrowed elsewhere on 2026-12-24, which does not touch this closure): `FD-1`, "Emits the token on stdout only", so stdout is the mint's product; and `FL-2`'s scope sentence, "By his ruling the item governs secrets from a store: the App key and the service-account token." Warden, round 4, re-checked the closure against the Frame's `## Floor check` and found it engages no floor item: `FL-2` covers store secrets, and `FL-3` covers error text, the record and failure behaviour, while stdout is the product (`FD-1`). The closure's premises are kept by R-38: `LT-8`'s pre-check, and the maintainer typing the attended mint (`KG-2`). Signed by the maintainer, 2026-11-24, "Sign the list as written (Recommended)", against the earlier lock. Re-signed by the maintainer, 2026-12-22, "1", the option put as "Approve all of it (recommended).", against Frame lock 750a197e0cc82f114c1cc7341f864df7e1f439e6. Warden re-judged it on 2026-12-22 against Frame commit 750a197e0cc82f114c1cc7341f864df7e1f439e6, and it still qualifies. Re-signed by the maintainer, 2026-12-24, "confirmed", to the list as put to him, against Frame lock e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b. Warden re-judged it on 2026-12-24 against Frame commit a446a745c48b939a38a5b2a6c83c709272029d55, and it still qualifies.
- **Frame-scope closure** — Glitch round 8, G-2, "'the helper's output captured straight into `GH_TOKEN`' is silent on whether the tracked capture remains": the R-14 seeded copy that captures the helper's output straight into `GH_TOKEN` does not say the normal capture stays in the copy. Actors as the reviewer stated them: ACTOR-1, and ACTOR-3 through ACTOR-1. Cell as the reviewer stated it: low/medium, below the Frame's bar. No floor item engaged. Frame lock commit e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b (R-14's seeded copies are unchanged by this amendment). Signed by the maintainer, 2026-11-24, "Sign the list as written (Recommended)", against the earlier lock. Re-signed by the maintainer, 2026-12-22, "1", the option put as "Approve all of it (recommended).", against Frame lock 750a197e0cc82f114c1cc7341f864df7e1f439e6. Warden re-judged it on 2026-12-22 against Frame commit 750a197e0cc82f114c1cc7341f864df7e1f439e6, and it still qualifies. Re-signed by the maintainer, 2026-12-24, "confirmed", to the list as put to him, against Frame lock e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b. Warden re-judged it on 2026-12-24 against Frame commit a446a745c48b939a38a5b2a6c83c709272029d55, and it still qualifies.
- **Frame-scope closure** — Warden, pre-lock read, F-2, "R-35's first bullet has the lead decide whether a fix is in hand, and a failed re-run has no stated outcome". Actors as the reviewer stated them: ACTOR-1, and ACTOR-3 through ACTOR-1. Cell as the reviewer stated it: low/medium, below the Frame's bar. No floor item engaged. Frame lock commit e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b. Since the signature below, R-35 has moved the closing step to GitHub's web interface (`ED-17`) and bounds a failed re-run by its trigger and `MC-1`'s abandoned-task read, so the re-signature is against R-35's current text. Signed by the maintainer, 2026-11-24, "Confirm with the F-1 clause (Recommended)", which added it to the signed list, against the earlier lock. Re-signed by the maintainer, 2026-12-22, "1", the option put as "Approve all of it (recommended).", against Frame lock 750a197e0cc82f114c1cc7341f864df7e1f439e6. Warden re-judged it on 2026-12-22 against Frame commit 750a197e0cc82f114c1cc7341f864df7e1f439e6, and it still qualifies. Re-signed by the maintainer, 2026-12-24, "confirmed", to the list as put to him, against Frame lock e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b. Warden re-judged it on 2026-12-24 against Frame commit a446a745c48b939a38a5b2a6c83c709272029d55, and it still qualifies.
- **Frame-scope closure** — Warden, check-gh-shim final read (2026-12-03), "ls-tree verifies the commit and root tree hashes but not subtrees, so a hand-forged loose subtree object can make byte-compare pass on a gh that is not the committed one". Actors as the reviewer stated them: ACTOR-1, with ACTOR-3 feeding its likelihood. Cell as the reviewer stated it: low/medium, below the Frame's bar. Dominated by `sigil get` and by an edited check-gh-shim still passing. Frame lock commit e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b; the signature below cited none. Signed by the maintainer, 2026-12-03, "State the limit, sign it (Recommended)", against the earlier lock. Re-signed by the maintainer, 2026-12-22, "1", the option put as "Approve all of it (recommended).", against Frame lock 750a197e0cc82f114c1cc7341f864df7e1f439e6. Warden re-judged it on 2026-12-22 against Frame commit 750a197e0cc82f114c1cc7341f864df7e1f439e6, and it still qualifies. Re-signed by the maintainer, 2026-12-24, "confirmed", to the list as put to him, against Frame lock e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b. Warden re-judged it on 2026-12-24 against Frame commit a446a745c48b939a38a5b2a6c83c709272029d55, and it still qualifies.
- **Frame-scope closure** — Warden, Frame re-lock review (2026-12-24), W-5, "no test can fail if the wrapper line is lost". Actors as the reviewer stated them: ACTOR-1, and ACTOR-2 as a reader of the transcript. Cell as the reviewer stated it: low/high, below the Frame's bar; first stated as medium/high, and corrected by Warden the same day, because harm needs the README line lost, the wrapper rebuilt from it, and tracing inherited. No floor item is engaged: `FL-2` rests on the deployed wrapper, which R-50 item 3 reads back, not on the README. No README test is built, by the lead's decision: the file that matters is the deployed one, outside this repository, where `just check` cannot see it; the README copy reaches it only by a hand rebuild, and the read-back is made whenever the wrapper is replaced; so the smallest mechanism is the read-back. Frame lock commit e4e9727f0b571e6c0641301a1ba59c5f71ad6b6b. Signed by the maintainer, 2026-12-24, "confirmed", to the list as put to him.
- **Closed by the register entry for `RISK-E`, not by Frame-scope closure** — Warden, security review of R-9's reconciliation test (2026-12-24); the gap predates that test: R-9's `command` prefixes protect only the commands `shim/gh` runs after the token capture. Between `unset -f command` and the capture, its main shell runs several unprefixed `[` tests and one `read`. bash imports exported functions, so one named `[` or `read` can define a new `command`, which undoes every later prefix and puts the landing token in reach, or can run `export SHELLOPTS; set -x`, which undoes R-14's first statement. One named `sigil-helper` runs at the capture itself and sees the landing token. R-9's exported-function criterion does not reach any of these. Measured by Warden on 2026-12-24 under macOS `/bin/sh`, on stand-in scripts with made-up secrets, not on `shim/gh`. Actors as the reviewer stated them: ACTOR-1, ACTOR-3 through it, and ACTOR-2 as a reader of the transcript. Cell as the reviewer first stated it, for the landing token: low/high, by analogy with `KG-9`. Warden withdrew that the same day: on the Frame's scale the route needs an adversary and is open today, so it is medium/high, above the bar. The maintainer first signed it on 2026-12-24 as a known gap, "known gap, since they'd be logged in to this machine as me anyway", in answer to "May I record this as a known gap, signed by you, with no change to the wrapper?", where "the wrapper" meant `shim/gh`. When he signed, Warden and the lead both rated it low/high, he had been told "Read strictly, your scale could put it above your bar; Warden and I both rate it the same as the one you signed.", and the tracing route was not known. That signature is superseded: he accepted `RISK-E` above the bar the same day, "1", the option put as "Accept both as above-the-bar risks (recommended)." As he narrowed it, also that day, `FL-2` leaves out what code deliberately planted under his user does with the secret, and `RISK-E` carries that. The tracing route is different: the wrapper would print the service-account token because of an inherited setting, which `FL-2` still covers, and `set +x +v +a`, the wrapper's first statement since 2026-12-24, closes it (the Frame's `FL-2`).
- Cerberus round 8, F-B, "Line 145, 'the one simple command whose command word is `exec` and which starts the real `gh`' presupposes a single such command and a text test for 'starts the real `gh`'": the hand-off definition assumes one `exec`. Not security-tagged. Dismissed: R-9's step order has exactly one `exec`, and the builder's matcher is held to the seeded copies. Signed by the maintainer, 2026-11-24, "Sign the list as written (Recommended)".
- Cerberus round 8, F-C, "Line 134 states the read-only fact with no tag; only line 520 carries one" (line numbers of the round-8 draft; the row is the `SHELLOPTS` row under `## Decision levels`): R-13's read-only `SHELLOPTS` sentence has no tag of its own. Not security-tagged. Dismissed: the tag is in the decision row. Signed by the maintainer, 2026-11-24, "Sign the list as written (Recommended)".
- Glitch round 1, F-3, "the CLI-level mint and verify paths have no route through `just check`". Not security-tagged. Closing it needs a key-source seam that this repository records as deliberately not added (`CLAUDE.md`, "What is still open"); the spec instead states where each part is checked (R-4 at function level, the CLI path skip-gated, R-20 in two halves). Recorded by Puck, round 1. Signed by the maintainer, 2026-12-22, "1", the option put as "Approve all of it (recommended)."

- Glitch, Spec amendment review round 1, L-2, "R-25's probe list is satisfied by 'not run'". Not security-tagged. Dismissed: the criterion fails on a probe with no entry; "not run" with its reason is a probe's honest result, and the `disableAllHooks` probe's "not run" is put to the maintainer (R-25). Recorded by DaVinci, Spec amendment review round 1. Signed by the maintainer, 2026-12-22, "1", the option put as "Approve all of it (recommended)."
- Bolt, Spec amendment review round 1, M-7, the part "the lead session reads the last record's date at the start of any session". Its other part, "next-due date (35 days)", is taken: `MC-1`'s standing task holds the next due date (R-50). Not security-tagged. Dismissed: a read at every session's start would be a new standing lead procedure, and `MC-1` stays parked, human-noticed, monthly, as `FD-11` locks it. Recorded by DaVinci, Spec amendment review round 1. Signed by the maintainer, 2026-12-22, "1", the option put as "Approve all of it (recommended)."
- Bolt, Spec amendment review round 1, L-3, "a `gh` upgrade can invalidate [the not-logged-in text] and the Spec fails closed with no stated way back". Not security-tagged. Dismissed: a reading without the text is inconclusive, is re-run, and one that stays inconclusive is raised to the maintainer (R-31, R-49), which is the re-baseline L-3 asks for; nothing is stranded without a report. Recorded by DaVinci, Spec amendment review round 1. Signed by the maintainer, 2026-12-22, "1", the option put as "Approve all of it (recommended)."
## Carried review findings (decomposer override)

- [low, known limitation] The hook's shape rules have no named check / FD-6's Observable says the hook runs one command and no other, holds no condition on the working directory or the repository, and carries no matcher, but no static check with a seeded violation tests those rules, as `FD-4`'s check does for the shim. / Source: Cerberus, review round 2, F-14. Carried, not fixed: a check would be a new mechanism, and the lead ruled on 2026-12-15 that none is added in this pass. The rules are held by the Observable and by review of any change to the hook. (carried from Frame)
