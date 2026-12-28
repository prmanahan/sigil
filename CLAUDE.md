# sigil — project instructions

A git credential helper that mints short-lived GitHub App installation tokens, so unattended
agent runs reach GitHub without a human unlocking the 1Password desktop app. Built 2026-06-28;
reviewed, shipped, and in daily use since. Home: `github.com/prmanahan/sigil`. Licensed Apache-2.0
(`LICENSE`).

Single flat Go package, 43 Go files, ~15.4k lines (`git ls-files '*.go' | wc -l`, `cat *.go | wc -l`, 2026-12-28).

## Read this before treating anything here as settled

Where a comment and the code disagree, the code is right and the comment is a fossil. Most stale
comments were reworded before publication, but none of this is machine-checked.

## Layout

Flat `package main` at the repo root. No `cmd/`, no `internal/`, no subpackages.

| File | Responsible for |
|---|---|
| `main.go` | CLI dispatch (`run()`), the `get` / `token` / `doctor` handlers, `dispatchToken`'s argument-polarity parser, config + key loading, PEM parsing, credential-protocol I/O |
| `config.go` | The three-field TOML config and its loader |
| `routing.go` | `resolveInstallation` — repo owner → installation ID. Fail-closed, no default |
| `jwt.go` | `mintAppJWT` — the RS256 App JWT. `now` is injected, for testability |
| `exchange.go` | The App-JWT → installation-token HTTP exchange (nil body, full permissions), and the `errUnauthorized` sentinel |
| `token.go` | The seven-step orchestrator; the only file that composes routing + cache + jwt + exchange |
| `token_narrow.go` | `sigil token --rate-limit-only`: the fixed-body (`{"permissions":{"metadata":"read"},"repositories":[repo]}`) access_tokens POST, `verifyNarrowedGrant`'s exact-match check against GitHub's actual response, and revoke-on-mismatch. Sibling to `token.go`/`exchange.go` — never imports `cache.go` |
| `token_landing.go` | `sigil token --landing <owner>/<repo>`: the landing mint. The fixed five-permission body (`contents` write, `pull_requests` write, `checks` read, `workflows` write, `metadata` read, plus `repositories: [repo]`), `verifyLandingGrant`'s exact-match check against GitHub's actual response (a private repository is allowed; the repository name is matched exactly, letter case included), and revoke-on-mismatch through `token_narrow.go`'s `revokeNarrowedToken`, unchanged. Sibling to `token_narrow.go`, whose three function bodies it copies rather than shares — never imports `cache.go` |
| `cache.go` | On-disk token cache, `0600`-enforced. Only `token.go`'s full-permission path reads/writes it |
| `*_test.go` | Tests. `credential_channel_test.go` pins the stdout/stderr channel separation of `writeCredentialResponse`; `parse_key_test.go` covers `parseRSAPrivateKey`; `token_landing_test.go` covers the landing mint (verifier as a property over single-field perturbations, request body, revoke, cache, stream silence of `getLandingToken`, `dispatchToken`'s three forms and their order); `lazy_key_test.go` and `cli_cache_test.go` pin the routing → cache → key-read order |
| `justfile` | `build` · `test` · `vet` · `fmt` · `fmt-check` · `check` · `ci` (`check`, then `govulncheck` at a pinned version: exactly what GitHub CI runs, so run it before opening a PR) · `hooks` (installs a COPY of the pre-commit hook into the clone's git hooks dir) · `secret-scan` (full history and tree scan). Neither `hooks` nor `secret-scan` is part of `check` or `ci`. ⚠ **No `install` recipe** |
| `.github/workflows/ci.yml` | The CI workflow: `pull_request`, `push` to `main` and a weekly `schedule`, `permissions: contents: read`, no secrets, a job timeout and a concurrency group. One job on `ubuntu-latest` and `macos-latest` that checks out, sets up Go from `go.mod`, installs `just` and runs `just ci`. `just` 1.59.0 is downloaded from its casey/just release by a plain `run:` step and checked against a SHA-256 committed in the workflow matrix (from the release's `SHA256SUMS`, cross-checked by hashing the downloaded asset); a mismatch fails the step. It is not `extractions/setup-just`, which sibling repos use, because that action does not verify its download; a `just` bump means re-reading both hashes. The only actions used are GitHub's own, `actions/checkout` and `actions/setup-go`, pinned to a full commit SHA with the tag in a comment; a bump re-reads the SHA from the action's repository. `.github/dependabot.yml` proposes weekly `github-actions` updates (not `gomod`). `govulncheck` is pinned in the `ci` recipe, so a bump is a justfile change |
| `config.example.toml` | The template. Non-secret fields only; its comments carry the secret-boundary rationale |
| `testdata/*.toml` | Three config fixtures: valid, malformed, and no-installations |
| `LICENSE` | Apache-2.0, unmodified text, no NOTICE file |
| `.gitleaksignore` | One entry: a known false positive on a test fixture string. Together with the inline `// gitleaks:allow` on the same fixture in `token_narrow_test.go`, it configures the secret scan, which two things run: the `.githooks/pre-commit` hook (`gitleaks git --staged`) and `just secret-scan` (`gitleaks git` for history, then `gitleaks dir` for the tree, **run by hand**). The CI workflow does not run it. Keep both; do not widen either. ⚠ **The `.gitleaksignore` entry is commit-keyed**, so it suppresses only the history scan; the inline `gitleaks:allow` is what covers the staged and tree scans. Measured: the tree scan with `--ignore-gitleaks-allow` reports 1 finding despite the entry (the staged case is inferred from the entry's commit-keyed form, not run) |
| `.githooks/pre-commit` | Secret scan of the staged change, failing closed: an unreadable staged set (a plain `git diff --cached` preflight), a missing `gitleaks`, a scan error, a finding, **or an `ERR`-level line on gitleaks' stderr even at exit 0** all refuse the commit; only exit 0 and no `ERR` line passes. ⛔ **The stderr check is load-bearing — do not remove it as redundant.** gitleaks 8.30.1 logs a failure of its own git step (measured: `GIT_INDEX_FILE=/dev/null`) at `ERR` and still exits 0 with `no leaks found`, so its exit status alone reads an unscanned change as clean. ⚠ **Per-clone and locally bypassable, and `git commit` only** — `just hooks` installs a *copy* into the clone's git hooks dir (never committed, so it does not travel with a clone), a later edit to `.githooks/pre-commit` needs a re-run, and `git commit --no-verify` skips it. A velocity aid, not a boundary; CI does not run the scan, so no CI layer backs it. Needs `gitleaks` on `PATH` (8.30.1 measured). `precommit_hook_test.go` pins the decision logic with stub `git`/`gitleaks` in the default gate; it does not run a real gitleaks |
| `.githooks/gitleaks-tree.toml` | Config for `just secret-scan`'s tree half only (explicit `-c`, never auto-loaded): default rules plus an allowlist of `^\.claude/worktrees/` so sibling worktrees do not produce false hits. Deliberately not a root `.gitleaks.toml`, which gitleaks would load for every scan, the hook included |
| `shim/gh` | The `gh` shim for agent sessions: a POSIX `#!/bin/sh` script, run in place by the tests and deployed by hand (not by any recipe). It resolves the session's repository from the harness process (`CLAUDE_PID` → `lsof` cwd → the clone's `origin`), takes the repository's stored token or mints one through `sigil-helper token --landing`, and `exec`s the real `gh` with the token in that one child's environment. It is a control on a trust boundary and a **control surface**: review a change to it as one, and widen narrowly. Invariants and traps are in *The `gh` shim*, below |
| `shim/check-gh-shim` | S7's one command (spec R-28): a POSIX `#!/bin/sh` script, run in place, that checks the deployed `gh` against HEAD's committed `shim/gh` by git object id (the same bytes, as `git hash-object` names them), runs the pin canary and the login check through it. Usage `check-gh-shim <owner/repo> <clone-path>`; exit 0 pass, 1 fail, 2 inconclusive. A **control surface**, like the shim. See *`check-gh-shim`*, below. Tests: `shim_check_test.go` |
| `shim_*_test.go` | The shim's tests (`package main_test`). `shim_harness_test.go` builds a fixture per test: fakes for `sigil-helper`, the real `gh` and (on Linux) `lsof`, a fake harness process, and a PATH and environment built from scratch. `shim_static_test.go` is the lexical check of R-14 over the script's text, with its 24 seeded copies; `shim_reuse_test.go` holds the stored token (R-16); `shim_secret_test.go` holds the three *macOS runtime* tests |
| **Control surfaces** | `.githooks/`, `.githooks/gitleaks-tree.toml` and `.gitleaksignore` decide what the secret scan sees or suppresses; `.github/**`, the justfile's `ci`/`check`/`test`/`vet`/`fmt-check` recipes and the `go` line in `go.mod` decide what CI checks, because under `pull_request` a PR's own workflow and justfile define its check. The `gh` shim's `SessionStart` hook entry, in the user-level `~/.claude/settings.json` (outside this repository; its text is in the README), decides whether agent sessions reach the shim at all, and it fails open and silently: an edit to it adds or removes that one entry and never restores the whole file. The first two statements of `~/.local/bin/sigil-helper`, also outside this repository, keep the service-account token and sigil's GitHub tokens off stderr and its sign-in on GitHub, and their loss is silent until the lead's read-back (R-50 item 3). A change to any of them is a change to a control: review it as one, and widen narrowly (never disable) |

⚠ **`unexported` buys nothing here.** One package, no import boundary — every identifier is
reachable from every file. Invariants that read as "enclosed" are enclosed by *convention*.

**One exception to the flat package, and it is load-bearing:** `cli_test.go` is
`package main_test`. It holds the only `TestMain`, which is what makes `just check` gate
compilation — see below.

## Verify command

```
just check
```

Chains `vet` → `fmt-check` → `test` (`go vet ./...`, `test -z "$(gofmt -l .)"`,
`go test ./...`). **Measured 2026-12-28
(`go test -count=1 -v ./...`, macOS): 296 top-level tests pass, 3 skip, 0 fail, exit 0.**
⚠ **State the counting method, because it has already drifted once**: this number is
top-level only — `go test -count=1 -v ./...` then `grep -c '^--- PASS'` and `'^--- SKIP'`,
which counts neither subtests nor `TestMain`. The tree holds 300 `func Test` (`cat *_test.go | grep -c '^func Test'`); one is `TestMain`,
leaving 299 top-level tests = 296 pass + 3 skip (same method). The three skips are
`TestCLI_HelperGet_ValidGitHubPath`, `TestCLI_LeakScan_TokenNotInStderr` and
`TestCLI_Landing_LeakScan_TokenOnStdoutOnly`, all gated on the 1Password variables.
**`just ci` is `check` plus `govulncheck`, and it is what GitHub runs** (`.github/workflows/ci.yml`, on
`ubuntu-latest` and `macos-latest`); run it locally before opening a PR. ⚠ **Measured locally 2026-11-11; GitHub runs since are listed below:**
`just ci` on go directive 1.26.10, 14:52:55 to 14:53:04, exited 1 (govulncheck found GO-2026-6859, exit 3); at e99273b on
go1.26.11 it exited 0 (14:54:44 to 14:54:59, "Your code is affected by 0 vulnerabilities").
**Measured locally 2026-12-15:** `just ci` on go directive 1.26.12 (the go command fetched go1.26.12 under
GOTOOLCHAIN auto; local Go was 1.26.11) exited 0, 17:11:38 to 17:13:12 UTC, "Your code is affected by 0
vulnerabilities".
**Measured on GitHub 2026-11-18 (`gh run list --repo prmanahan/sigil --workflow CI`, `gh run view <id> --json jobs`):**
both jobs (`ci (ubuntu-latest)`, `ci (macos-latest)`) passed on the 2026-11-11 `push` to `main`, the 2026-11-16 weekly
`schedule` run, and PR #11 (2026-11-18, rebase-merged as 2fb8fac, both required checks green). The one red run, the
2026-11-11 `pull_request` run on 0589b71, **predates the requirement** (ruleset version 57356339). **Observed
2026-12-15:** PR #23's run 49594443831 was red on both required checks with ruleset 27038849 active; its
auto-merge was enabled and `mergeStateStatus` was `BLOCKED`. ⚠ `BLOCKED` alone does not name its cause, so
that a red check holds a merge is consistent with that observation, not proven by it.
The Linux job skips the pty CLI tests (they run only on darwin), so the macOS job is *expected* to be
the one with pty coverage; ⚠ **that is not confirmed on the hosted runner**: CI runs `go test` without `-v`, so the
logs do not show a skip or a run.
⛔ **The skip count is 3 on macOS (2026-11-25), gated on `OP_SERVICE_ACCOUNT_TOKEN` + `SIGIL_TEST_OP_KEY_REF`**,
and the two skipped tests below remain the only coverage of the happy path and the end-to-end
stderr leak scan. ⚠ **Those two are the only skips measured, and they are not the only ones
possible.** Three more are platform-conditional and did not skip on macOS: the two CLI pty tests
(`cli_test.go`, `cli_cache_test.go`) skip unless `GOOS` is darwin (they use the BSD `script`
argument form) or when `script` is absent, and `tty_test.go` skips when `/dev/ptmx` cannot be
opened. On another OS the skip count will be higher than 2 and the pty coverage will be absent;
that has not been measured here. ⚠ `just check` prints `(cached)` on a warm test cache; `go clean
-testcache` first when the run itself is the evidence.

**`check` has no `build` recipe and does not need one.** `cli_test.go`'s `TestMain` runs
`go build` into a temp dir and panics on failure *before* any test executes, and Go compiles
the internal and external test packages into one binary with one `TestMain`. So the build
gates every test in the repo. **Positive control, measured 2026-08-21:** with a fully warm
cache, `go test -count=1 -run '^NoSuchTestZZZ$'` — matching *zero* tests — still took 1.456 s.
That residual is the build running. ⇒ A compile break fails `just check`.

⛔ **`just check` DOES NOT cover the happy path.** Two tests skip unless **both**
`OP_SERVICE_ACCOUNT_TOKEN` and `SIGIL_TEST_OP_KEY_REF` are set, and they are the two that
matter most:

| Skipped test | What goes unchecked |
|---|---|
| `TestCLI_HelperGet_ValidGitHubPath` | The **entire end-to-end path**. A default run never proves the helper emits `username=` / `password=` at all |
| `TestCLI_LeakScan_TokenNotInStderr` | The **only** end-to-end check that a token does not reach stderr, across the whole binary (`get` and `token --rate-limit-only`). `writeCredentialResponse` alone is covered in the default gate — see below |

Both are gated on real 1Password, not on network or GitHub — everything else mocks GitHub with
`httptest`. Green here means *"the units are fine and nothing leaked a PEM"*, never *"it works."*

⛔ **The false green, narrowed but not closed.** `fmt.Fprintln(os.Stderr, token)` added inside
`writeCredentialResponse` once left `just check` at exit 0, all tests `ok`: the in-comment claim
that the function "has no code path to `os.Stderr`" was backed only by a test that declined to
check. **Now:** `TestWriteCredentialResponse_TokenReachesOnlyTheGivenWriter`
(`credential_channel_test.go`) swaps the `os.Stdout` and `os.Stderr` package variables for pipes
(`captureStd`), calls the function, and fails if the token reaches either. The same seed was
re-applied and the test failed on it (stderr contained the token); reverted, it passes.
⚠ **The swap sees only writes made through those two variables.** A write to file descriptor 2
directly (`syscall.Write`, a child process) never touches the variable and would pass. The
black-box CLI test below runs the built binary and reads its real descriptors, so it does catch
that, but only on the paths it drives.
⚠ **What it covers, exactly:** that one function, `writeCredentialResponse`, in the default gate
with no 1Password. A second default-gate check goes through the built binary:
`TestCLI_Get_CacheHit_NoKeyRead_TokenOnStdoutOnly` (`cli_cache_test.go`) seeds a cache entry,
runs `sigil get` with no service-account token, and asserts the token is on stdout and stderr is
empty — so a token printed to stderr anywhere on **`sigil get`'s cache-hit path** (config load,
routing, cache read, output) now fails the gate. **What it does NOT cover:** the cache-**miss**
path — the mint, the 401 retry, `exchange.go`, error formatting after a key read — and
`sigil token <owner>`'s, `--rate-limit-only`'s and `--landing`'s (`cmdTokenLanding`) stderr (the pty
test only checks the cached token appears; it does not assert stderr; `getLandingToken` alone is
covered under `captureStd`, the built-binary `--landing` path is not), and `doctor`. A `fmt.Fprintln(os.Stderr, token)` added
on any of those still leaves `just check` green. The wider invariant ("the token leaves by exactly
one channel") for those paths remains carried by the skip-gated `TestCLI_LeakScan_TokenNotInStderr`
plus convention; it is **not** closed. Closing it needs an in-gate run of the built binary that
reaches the mint path against a fake key and a mock API — which needs a non-test seam for the key
source, deliberately not added.

⚠ **`parseRSAPrivateKey` is covered — `parse_key_test.go`, keys generated in-process.** It is
security-critical and the function behind the one production bug this repo has had (PEM newlines
stripped by a concealed 1Password field). Covered: valid PKCS#1; valid PKCS#8 RSA; PKCS#8 holding
ECDSA and Ed25519 (error naming the type); no PEM block (empty, garbage); newline-stripped PEM for
both encodings, with an intact-newlines control proving the stripping alone causes the failure; an
unsupported block type (`EC PRIVATE KEY`); truncated DER in both arms. The key-material check
(`assertNoKeyMaterial`) takes the DER bytes that actually reached the function (for the truncated
case, the truncated bytes, not the full key) and tests three windows spread across them, each in
raw, hex (either case), `%q`-escaped and base64 (standard and URL) form. **Seeded and measured:**
removing the PKCS#8 type assertion (`rsaKey, _ := k.(*rsa.PrivateKey)`) made the non-RSA test
fail (`expected an error for a non-RSA PKCS#8 key, got key <nil>`); quoting the input into the
corrupt-DER error, once with `%q` and once with `%x`, made the truncated-DER test fail in both
arms; each reverted, the tests pass. **Not covered:** the real 1Password round trip (the
field-type landmine itself — a concealed field — only manifests there, and `readKey` needs real
1Password, so only the skip-gated tests reach it); the key-material assertion is a windowed substring check, not a proof that no
error path can ever quote bytes; the stdlib's own error text for corrupt DER is asserted not to
leak, not pinned.

⛔ **`semgrep` is NOT in `just check` or `just ci`, and nothing re-runs it.** It was run once, at the
original review. `govulncheck` is not in `just check` but is in `just ci`, so CI runs it on every PR
and every push to `main`; it last ran clean (0 reachable vulnerabilities) locally on 2026-12-15 at Go
directive 1.26.12. `just ci` reported GO-2026-6859 against 1.26.10 (`just` exit 1);
`just ci` at e99273b on 1.26.11 exited 0 with 0 vulnerabilities (both runs local, 2026-11-11).
GitHub ran 1.26.11 green through the 2026-12-07 weekly run; its 2026-12-15 runs (49442048328 scheduled,
49594443831 on PR #23) failed on GO-2026-7052, GO-2026-7051 and GO-2026-7049 (net/http, fixed in 1.26.12).
**Measured 2026-12-15** (a control run against main at a828950, go 1.26.11): exit 1, "affected by 3
vulnerabilities", with govulncheck's traces running through `exchange.go` (`exchangeInstallationToken` →
`http.Client.Do`) and `main.go` (`cmdDoctor`); govulncheck traces through `cmdDoctor`, which is not a claim
that it is reachable in practice. The directive is now 1.26.12 and `just ci` there exited 0 locally on
2026-12-15; GitHub's CI passed at 1.26.12 on the push to `main` (run 49603250540, d705b8c) and on the weekly
schedule run (50834448713). ⛔ **A directive bump reaches the installed binary only by a hand rebuild and
deploy of `~/.local/bin/sigil`** (check with `go version ~/.local/bin/sigil`); the installed binary reports
go1.26.12. Also in the control run's output: GO-2026-5024, in
`golang.org/x/sys/windows` v0.40.0, Windows-only, module-level, no affected package imported (it predates
this change; bumping `x/sys` is separate upkeep).
⚠ **It also runs weekly** (Monday 06:17 UTC, a `schedule` trigger), so an
advisory against an unchanged tree is seen within a week. Per GitHub's docs ("Notifications for scheduled workflows are
sent to the user who last modified the cron syntax in the workflow file",
`events-that-trigger-workflows.md` in `github/docs`), a red scheduled run notifies the user who last
modified the cron line, subject to their notification settings. ⚠ If that commit lands through the App,
no human may be notified (inferred, not measured). **Parked, human-noticed:** a red weekly run is
seen only if someone looks at the Actions tab, cadence weekly. GitHub also disables scheduled workflows after 60 days without repository activity (GitHub's
documented behaviour, not measured here). One direct
dependency drags in a WASM runtime, a plugin framework and an OTLP/protobuf stack — that surface
accrues advisories between runs.

## Remote and merge posture (current, not aspirational)

- **`github.com/prmanahan/sigil`** is the home; default branch `main`. ⚠ **Whether a clone's
  `origin` is wired to reach it through Sigil is a per-clone question** — see *Remotes*, below.
- ⚠ **A ruleset, `protect-main` (id 27038849), is active on `main` — measured 2026-11-18.**
  Rules: `deletion`, `non_fast_forward`, `required_linear_history`, `pull_request` with
  rebase-only merges, **0 required approvals** and `require_extra_approval_for_unattributed_changes:
  true` (GitHub supplied that one; the seed does not carry it), and `required_status_checks` requiring
  `ci (ubuntu-latest)` and `ci (macos-latest)`, both `integration_id` 15368 (GitHub Actions),
  `strict_required_status_checks_policy: false` (a branch need not be up to date with `main`) and
  `do_not_enforce_on_create: false`. No bypass actors
  (`current_user_can_bypass: never`). ⇒ A direct push to `main`, a force-push, a deletion and a
  merge commit are refused server-side; a change reaches `main` only through a PR, rebase-merged, with both CI checks required.
  ⛔ **Zero approvals means whoever can push a branch and open a PR can merge it.** The ruleset
  forces the PR path and requires CI, but puts no second person on it. It is not review and
  not verification — do not read "protected" as "reviewed".
  ⛔ **Applied by hand with the frozen `~/claude_workspace/scripts/repo-protect`; the
  `required_status_checks` rule was added afterwards, in ruleset version 57356339 (2026-11-11 15:17 -04:00),
  by the prmanahan account (user id 395106). `gh api repos/prmanahan/sigil/rulesets/27038849/history` records the
  actor and the time, not whether it was done through the UI, the API or a script. Nothing
  detects drift** — a loosened or deleted ruleset reads as nothing until someone looks. The repo
  standard that will own it is #4222, not built; until its check exists, re-read
  `gh api repos/prmanahan/sigil/rulesets/27038849` rather than trusting this entry.
- ⛔ **A PR runs the `CI` workflow (`.github/workflows/ci.yml`), and the ruleset requires both of its jobs.**
  CI runs `just ci` (`vet`, `fmt-check`, `test`, `govulncheck`) on `pull_request`, on `push` to
  `main` and weekly. It does **not** run the 1Password-gated happy-path tests (no secrets there; both skip) and
  does **not** run the secret scan. ⇒ **A PR cannot merge on a red or missing `ci (ubuntu-latest)` or
  `ci (macos-latest)`, and auto-merge waits for them** (GitHub's documented behaviour; ⚠ the one
  observation is PR #23, run 49594443831, red on both checks with auto-merge enabled and merge state `BLOCKED`,
  2026-12-15; `BLOCKED` alone does not name its cause). ⛔ **"Required" is not "verified":** a
  green PR means vet, format, the default test gate and `govulncheck` passed, never that the happy path
  worked or that nothing secret was committed. ⇒ **The per-clone pre-commit secret-scan hook remains a
  layer the actor being constrained can skip** (`--no-verify`, or never installing it), and no CI layer
  backs it. The check is a gate on the PR route; it is still not review. Do not let a green PR imply the
  happy path was verified.
- **Land via PR**: squash to one delivery commit, push to `origin`, open the PR,
  rebase-and-merge, then fast-forward local `main` **from the remote** — never advance it
  locally. The sequence above is executed by hand, so any guards a landing skill would carry —
  chiefly the pinned rebase base and the branch-delete predicate — are yours to apply rather
  than automatic.
- **Squash to one delivery commit carrying the task number** before landing.
- **Repo settings, measured 2026-11-11 (`gh api repos/prmanahan/sigil`):** `delete_branch_on_merge`
  `true` (a merged PR's remote branch is deleted; local and worktree branches are still yours to
  delete), `allow_auto_merge` `true`, `allow_update_branch` `true`; **only rebase merge is allowed**
  (`allow_merge_commit` and `allow_squash_merge` `false`). Auto-merge with 0 approvals merges once
  the two required checks pass (GitHub's documented behaviour, not observed here). `security_and_analysis`: secret scanning
  and push protection `enabled`; non-provider patterns, validity checks and Dependabot security
  updates `disabled`. These are settings, not committed files — they can change with no diff here.
- **Work in a worktree**, never the main checkout.

## Install and runtime wiring

Three pieces outside the repo, and the repo is useless without them.

1. **`~/.local/bin/sigil`** — the built binary. ⚠ **No `install` recipe exists.** `just build`
   writes `./sigil` into the repo (gitignored); the deployed copy is placed by hand. **Nothing
   detects divergence between source and deployed binary** — a green `just check` says nothing
   about what is actually on disk at that path.
2. **`~/.local/bin/sigil-helper`** — a short `#!/bin/sh` wrapper whose first two statements must
   stay `set +x +v +a` and `unset GODEBUG SIGIL_GITHUB_API_URL`, in that order. Without the first, an
   inherited `SHELLOPTS=xtrace` prints the service-account token to stderr. Without the second,
   `GODEBUG=http2debug=2` makes sigil's HTTP client log the App JWT and the start of GitHub's reply
   there, and the URL variable sends the App JWT to a host the caller chose. Only the lead's
   read-back of the `#!/bin/sh` line and both statements would notice a loss (R-50 item 3: parked,
   human-noticed, at least monthly and whenever the wrapper is replaced; it already runs, before the
   rest of `MC-1`). The wrapper then reads the 1Password service-account token from the macOS
   Keychain, exports it, and `exec`s the binary. The rest of its job is the env-var injection sigil
   deliberately refuses to do itself, keeping the Keychain dependency out of the Go binary.
3. **The repo's own `.git/config`** — registers the helper for `https://github.com` and sets
   `useHttpPath = true`, alongside the `origin` remote. ⛔ **Per-clone and never committed**, so it
   does not travel with the repository — see *Remotes*. ⚠ A global `includeIf` arrangement scoped
   to a workspace path is the retired way of doing this; if you find one, it is dead weight, not
   configuration to restore.

Config lives at `~/.config/sigil/config.toml` — `op_key_ref` (an `op://` **pointer** to the App
private key, never key material), `app_id`, and an `[installations]` table mapping repo owner to
installation ID. Copy `config.example.toml` and fill it. ⚠ It holds no secrets by design, but it
does publish the App ID and installation IDs to any local user who can read it.

⛔ **Adding an `[installations]` entry may silently widen what agents can mint — and nothing
here will tell you.** Agent permission rules that keep the full-permission `sigil token <owner>`
command away from agents may deny it by matching the owner name literally. If so, adding an
owner to this table means `sigil-helper token <newowner>` matches no deny rule: an agent can mint
a **full-permission, write-capable** token for that owner, and the first sign of it is the token,
not an error. The narrow `--rate-limit-only` form is unaffected — it verifies its own grant and
fails closed. Check any agent permission rules that match owners by name, in the same change that
adds the owner.

⚠ **This is PROSE, not mechanism, and that is the durable point.** Nothing in this repo checks
the coupling — an allowlist of tool names cannot express a constraint that lives in a command's
*argument*. If a mechanism is ever built, it belongs on the rule side (deny by default,
allow-list the narrow form), not here.

⚠ **No new owner is needed to evade a literal owner match.** `sigil token <owner>/<anything>`
routes exactly like `sigil token <owner>`, because routing reads only the first path segment, so
a rule that matches the argument as a whole string can be stepped around with a suffix.

## Remotes — one, `origin`, over https

⛔ **This section states the CONVENTION, not the state of your clone.** Remotes and credential
config live in `.git/config`, which is never committed — so none of it arrives with a `git
clone` and none of it is true on a new machine until someone wires it. **Check, do not assume.**

**The convention.** An agent's clone of a GitHub-backed repository carries one remote, `origin`,
over https, so every git operation goes through the credential helper and therefore through Sigil:

```
origin      https://github.com/<owner>/sigil.git   → via Sigil → the APP
```

**Confirm before pushing:**

```bash
git remote -v          # origin must be https:// — if it is git@, this clone is UNWIRED
```

⛔ **A clone whose remote is on `git@` is unwired. Do not push agent work from it.** Wire it
first — the README's setup section (step 11, "Register the helper") carries the credential-helper
block, and its optional "second remote" section shows adding an `ssh_origin` SSH remote for a
human's own pushes. That is an addition beside `origin`, never a replacement for it: an agent's
clone keeps `origin` on https, which `git remote set-url origin
https://github.com/<owner>/sigil.git` restores. A `git@` remote bypasses the credential helper
entirely: SSH never consults git's credential system at all, so Sigil is not merely bypassed — it is never asked, and the push authenticates as
whoever owns the SSH key (the maintainer), not as the App.

⚠ **A successful push proves authentication, not *which* helper supplied it** — `gh` holds a
valid token too. To confirm Sigil served a request rather than something else, check that
`~/.cache/sigil/<installation-id>.json` was written at that moment. A bare success does not
establish it.

⛔ **No `url.insteadOf` rewrite as a substitute for wiring the remote.** `insteadOf` applies when
git resolves *any* URL, so the transport actually used can differ from the one configured.
**Measured** in a throwaway repo: with a `git@`→https rewrite set, `git ls-remote --get-url
<remote>` returns the rewritten **HTTPS** URL. Fix the remote's URL itself instead; a rewrite is
the shape that looks like the obvious fix, which is why the ban is recorded rather than assumed.

⛔ **Landing here is done by hand**, as described under *Remote and merge posture*: squash to one
delivery commit, push to `origin`, open the PR, rebase-and-merge, then fast-forward local `main`
from the remote.

## Security invariants — do not regress these

Stated in `main.go`'s header comment. Each names what breaking it costs.

- **The App private key never touches disk.** Resolved in-process from 1Password over the API,
  parsed from memory. ⇒ Breaking it puts the root credential that mints every token on disk;
  recovery is key rotation plus re-install.
- **`OP_SERVICE_ACCOUNT_TOKEN` is env-only.** Never written, never logged, no field for it on
  `Config`. The wrapper injects it; sigil never reads the Keychain. This is secret zero.
- **The token leaves by exactly one channel.** ⚠ Signature and convention, plus two default-gate
  checks: a test for `writeCredentialResponse` alone, and the built-binary check on `sigil get`'s
  cache-hit path — see the false green above. **This is the invariant most
  likely to break silently.**
- **Cache files and the cache dir are `0600`/`0700`, re-chmod'd explicitly** after creation,
  because POSIX ignores the mode argument when the file already exists. ⇒ Deleting the "redundant"
  chmod leaves a pre-existing `0644` file at `0644`, holding live GitHub tokens. **This is the
  best-mechanised invariant in the repo** — defensive code, correctly tested, reasoning inline.
- **The cache holds a token and an expiry, nothing else.**
- **Routing is fail-closed and runs before any network call and before the key read, on all four
  token paths** (`sigil get`, `sigil token <owner>`, `sigil token --rate-limit-only`,
  `sigil token --landing`). Unknown
  owner errors; no default installation is ever guessed. ⇒ Breaking it mints a token for the wrong
  installation.
- **Order on `sigil get` and `sigil token <owner>`: config → API-base scheme check → (token path
  only) terminal check → owner routing → cache lookup → key read, on a cache miss only.** A cache
  hit or an unknown owner never reads the key, so never touches 1Password; the key is loaded once
  and reused for the 401 retry (`getInstallationTokenLazy` in `token.go`). ⇒ Breaking it makes
  every `git` operation read 1Password even on a cache hit, and makes an unknown owner fail with a
  key error instead of the routing error. `--rate-limit-only` and `--landing` are each config →
  scheme check → routing → key read, never read the cache, and (unlike `token <owner>`) run no
  terminal check.
  Pinned in the default gate: the key-load order and call counts by `lazy_key_test.go` (key
  loader), and the same order through the built binary with no service-account token by
  `cli_cache_test.go` — cache hit for `get` and `token`, unknown owner for `get` and
  `--rate-limit-only` (none for `token <owner>`), and the terminal gate refusing under a pipe
  **with a live cache entry present** (`TestCLI_Token_NonTerminal_LiveCache_StillRefuses`; moving
  the gate into the key-loader closure made it fail while the empty-cache refusal test stayed
  green). The scheme-before-key-read part is asserted for `sigil token`
  (`TestCLI_InsecureAPIBaseURL_ExitsNonZero`) and unasserted for `sigil get` and
  `--rate-limit-only`. For `--landing` the scheme-before-routing order is asserted in process
  (`TestDispatchToken_LandingOrder`), not through the built binary.
  ⚠ **Not pinned in the default gate: `dispatchToken`'s arm-to-handler wiring for `--landing` and
  `--rate-limit-only`.** The two handlers share an identical pre-key-read path, so no default-gate
  test can tell a swapped arm from a correct one. The `--landing` arm is pinned only by T3's
  skip-gated `TestCLI_Landing_LeakScan_TokenOnStdoutOnly`, and the `--rate-limit-only` arm only by
  the existing skip-gated `TestCLI_LeakScan_TokenNotInStderr`; in both cases also by the lead's R-6
  diff read of `dispatchToken`.
  One 30-second context, created before the key read, covers the key read and the API exchange
  together on all four paths: `readKey` hands it to the 1Password client and the secret
  resolution, so a slow key read spends part of the same budget. ⚠ **That deadline bounds the
  1Password network waits, not everything the SDK does.** The WASM core load and guest compute
  are not interrupted: onepassword-sdk-go v0.4.0 sets no manifest timeout (so
  `WithCloseOnContextDone` stays off), and `GetExtismCore` loads the core under
  `context.Background()`. Do not read the 30 s as a ceiling on a run.
  Pinned: `getInstallationTokenLazy` passes the caller's context, deadline included, to the key
  loader (`TestGetInstallationTokenLazy_LoadKeyReceivesCallerContext`). Not pinned: that `readKey`
  forwards it to the SDK, at its call sites in `cmdGet`, `cmdToken`, `cmdTokenNarrowed` and `cmdTokenLanding`, or
  that the SDK aborts on it. The test proves only that the lazy function forwards its context;
  the rest needs real 1Password.
- **Error messages carry no key or token material.** They quote types, status codes and lengths,
  and also file paths (the cache directory), URLs (the API base) and GitHub response strings (the
  granted permission names, repository name and `repository_selection` in `verifyNarrowedGrant`'s
  and `verifyLandingGrant`'s mismatch errors; never a granted permission level). Wrapped library errors pass the library's own text through unchanged: the
  PEM/DER parse (asserted not to leak key bytes for `parseRSAPrivateKey`), and the 1Password SDK
  errors in `readKey` (client init, secret resolve), the JSON decodes and the HTTP transport
  errors, none of which is asserted.
- **Cached expiry is GitHub's `expires_at` minus five minutes**, so a cache hit can never hand
  back a token within five minutes of death.
- **A `--rate-limit-only` token is verified against GitHub's actual grant before it is trusted
  or printed, and is never cached.** `token_narrow.go`'s `verifyNarrowedGrant` checks
  `permissions`, `repository_selection` and `repositories` from the response — five conditions,
  all ANDed, exact match (the permission set; `repository_selection`; the repository count; the
  repository name; and a refusal of a private repository) — not from what was requested. Any
  mismatch revokes the token (`DELETE /installation/token`) and returns an error instead. ⇒ Breaking the verification lets
  a silently-widened grant reach stdout. GitHub's grant does not always match the request: an
  access_tokens body of `{"permissions":{}}` has been observed to grant every installation
  permission including write, and `{"permissions":{"metadata":"read"},"repositories":[]}` to
  select all repositories. Do not weaken `verifyNarrowedGrant` to a single
  `permissions["metadata"]=="read"` check, which passes the first of these silently.
- **A `--landing` token is verified against GitHub's actual grant before it is trusted or printed,
  and is never cached.** (`sigil` never caches it; the `gh` shim stores the one it was handed, see
  *The `gh` shim*.) `token_landing.go`'s `verifyLandingGrant` is exact-match in both
  directions: the permission map equals the five-permission constant (keys and levels),
  `repository_selection` is `selected`, exactly one repository is listed, and its name equals the
  requested one. Any mismatch revokes the token and returns an error carrying key names,
  `repository_selection` and the repository name, never a granted level or the token. A 201 whose body fails to decode has any decoded token
  revoked. ⇒ Breaking it lets a widened grant reach stdout. Unlike
  `--rate-limit-only` it accepts a private repository, and the permission set is a constant: no
  flag, argument or config field supplies permissions (`dispatchToken` takes only the repository).
  The repository is the caller's argument: sigil does not pin it to a session, and that pin is the
  shim's job (RR-7, RISK-B). The constant includes `workflows: write`, which carries RISK-A's
  indirect reach.
  ⛔ **`--landing` is write-capable and runs unattended by design** (no terminal check, by the
  spec). It is the same prose-only coupling as the owner-matching note above: nothing here keeps an
  agent off it, so an agent permission rule that must do so has to name the `--landing` form.
- **The full-permission `sigil token <owner>` refuses a non-terminal stdout**, from the
  credential-free preflight band: after the scheme check, before the App key is read, before any
  network call — so a refused run reads no secret and makes no `access_tokens` POST. ⇒ Breaking
  it turns the ordinary unattended invocation (a pipe, a redirect to a file, an agent shell)
  from a loud immediate failure back into a silent mint.
  ⛔ **This one is a SPEED BUMP, NOT A BOUNDARY — and this section is exactly where that gets
  misread.** Four gaps are enumerated at `requireTerminalStdout` in `main.go` and all four are
  open: `sigil get` is itself an unattended full-permission token printer by design (see
  gotchas — it dominates the other three); the cache already holds a live token on disk, so
  `sigil token <owner> > /dev/null` mints into the cache rather than wasting the mint; a pty
  walks straight through and **need not even be allocated** — redirecting into a terminal device
  the user already owns is enough; and `/dev/null` is a character device, so that redirect is
  permitted. The gate narrows the *accidental* case to a loud failure. An agent permission rule is
  what keeps this command out of unattended runs, and nothing here replaces it.

## The `gh` shim (`shim/gh`) — do not regress these

A hand deploy places it, so a session runs the copy last placed and not this tree's; the spec is `docs/specs/lead-session-gh-token.md`
(R-8 to R-24, R-39). The wiring is one user-level `SessionStart` hook entry that prepends the shim
directory through `CLAUDE_ENV_FILE`, with no matcher and no condition; no shell start-up file is
edited (R-25). ⛔ **The hook entry is a control surface:** review a change to it as one. A session it
misses runs the real `gh` and nothing reports it. Deploy, reversal and the guarded settings edit are
in the README.

- **The token reaches `gh` only as an assignment prefix on the final `exec`.** Never argv of a
  program, never printed, and in one file only: the stored token below. The token variable is `_sgs_tok`, not `GH_TOKEN`; `GH_TOKEN`
  takes it in the hand-off only. ⛔ **Do not call `env` in the script**: `env GH_TOKEN=… gh` puts the
  token on `env`'s argv, where `ps` shows it.
- **The stored token (R-16): `~/.cache/sigil/gh-shim/<owner>+<repo>`**, `0600` in a `0700`
  directory, one line `<epoch seconds> TAB <owner/repo> TAB <token>`, reused while less than 3000 s
  old. The load is one `command awk` whose exit status decides; anything it rejects mints, silently,
  and the rejected token never reaches `gh`. The store writes `.tmp.<pid>` (no `+`, so no
  repository's file) under noclobber and renames it, after `not_regular` on the target, because `mv`
  onto a directory moves the file inside it. A failed store prints one `gh shim: store:` line and the
  call goes on. ⛔ **The `>/dev/null` on the store's and the record's subshells is load-bearing:**
  bash 3.2 keeps the line of a `printf` whose redirected write failed and flushes it to the call's
  stdout on exit, which printed the token (`TestShim_R16_AFailedWriteReachesNeitherStream`). ⚠ The load shows the file's form, age and
  repository, never who wrote it (`RISK-G`).
  ⛔ **The one validity `case` covers both sources and sits before the store.** Without it, an `awk`
  that exits 0 and prints nothing hands `gh` an empty `GH_TOKEN`
  (`TestShim_R16_ALoadThatPrintsNothingDoesNotStartGH`). No lock: calls that start together with
  nothing stored each mint.
- **`set +x +v +a` is the first statement, and the first line is exactly `#!/bin/sh`.** An inherited
  `SHELLOPTS=xtrace` would trace the landing token, and the service-account token too in a wrapper that
  has lost its own `set +x +v +a`; `allexport` would export the token variable to every child.
  Both are *macOS runtime* only: Linux `dash` ignores `SHELLOPTS`, so CI's Linux job skips the three
  tests that prove it. ⚠ **CI runs `go test` without `-v`, so a skip is invisible there**: read
  the macOS `-v` output as the spec's "Where each criterion runs" says.
- **`unset _sgs_tok` before the load is load-bearing.** A variable of that name that
  arrived exported would otherwise keep its export mark and carry the token to the children the
  shim starts before the `exec`. `TestShim_R14_InheritedExportOfTheTokenVariable` fails without it.
- **Both git reads run in a subshell with every `GIT_`-prefixed variable unset**, with the names read
  from `awk`'s `ENVIRON`, because `export -p` prints differently under macOS `/bin/sh` (bash 3.2) and
  Linux `dash`. Do not "simplify" this to `env -u` (banned) or to a named list.
- **It fails closed with one `gh shim: <class>:` line** (`home`, `real-gh`, `no-repo`, `refused`,
  `mint-failed`). The helper's stderr passes through, so a `mint-failed` call can write more than one
  line. An unwritable record warns once (`gh shim: record:`) and never stops the call.
- **The volume warning (step 7) runs after a mint only, and fires when `(N + 52) x reads_per_mint_tenths >= 7 x daily_limit`**, in
  integers: 182 at the shipped 30 tenths and 1000, 154 at 34. The two constants are single assignment
  lines in the script and the tests edit copies by those exact lines. ⛔ **A change to either constant
  recomputes R-23's two figures in the same change** (`shim_volume_test.go`'s property test follows
  the inequality, but the 182 and 154 tests name the numbers). The marker (`<UTC date>.warned`, one
  line `<time>\t<N>`, `0600`) is created with noclobber, so the shim that creates it is the one that
  prints. An unwritable record skips the check (R-22); a failure inside it prints one
  `gh shim: volume:` line and continues. The marker's reader is `MC-1`, the monthly lead-session check (R-50):
  parked, human-noticed, at least monthly.
  **One UTC day per call:** `_sgs_day` is read once, before step 3's first possible record, and names
  the record's file, the count's file and the marker. A call crossing UTC midnight therefore writes
  and counts in one file; only the line's own time field, read when it is written, can name the next
  day. `record` refuses a `_sgs_day` that is not `dddd-dd-dd` (an unreadable clock is an unwritable
  record). `TestShim_R21_R23_ACallCrossingMidnightUsesOneDay` injects a `date` that changes day.
  **A non-regular record log or marker is refused, not opened** (`not_regular`: a symlink, or anything
  that exists and is not a regular file): a FIFO would block the call before `gh`, and a link to
  `/dev/null` would look recorded. The record's refusal prints `gh shim: record:`, the marker's
  `gh shim: volume:`, and the call goes on. ⚠ The check and the open are separate (a swap between
  them is not covered; the directory is the same user's, `0700`). The marker-FIFO hang itself is
  bash-only (dash's noclobber is `O_EXCL` and fails instead of blocking).
- **No `set -e`, no locale assignment, and the only `export` is the restore of `GODEBUG` and
  `SIGIL_GITHUB_API_URL` (below).** The real `gh` must get the caller's environment unchanged apart
  from FD-4's list (FD-7).
- **`shim_postcapture_test.go` derives every command run after the load returns and checks
  `shimPostCaptureCommands` against it**; it parses only the grammar the shim uses and fails on the rest.
  It also fails on a missing `command` prefix, and refuses `trap`, `eval`, `alias`, `.`, a variable as a
  command name and `command` with an option anywhere in the script.
- **The static check is lexical and says so.** `shim_static_test.go` fails closed on syntax it does not
  understand (backticks, line continuations), so a harmless-looking rewrite of the script may need the
  check taught the new shape first. Its 24 seeded copies are anchored on the script's exact lines; an
  edit to an anchored line fails the seeds loudly (anchor not found) rather than silently.
- **Known gap, accepted:** R-12's exactly-one-line holds up to trailing empty lines: command
  substitution strips them, and R-14's capture shape forecloses checking. The same applies to the
  `origin` read. Accepted by the maintainer as a spec erratum, 2026-11-25.
- **Accepted risk, above the bar (`RISK-E`, register entry `R-0005`):** the `command` prefixes and
  `unset -f command` (below) are not full protection. Between that `unset` and the load the
  script runs unprefixed `[` tests and one `read`, so under bash an exported function with either name
  can define a new `command` and reach the token, or turn tracing back on, after which only the
  wrapper's own `set +x +v +a` keeps the service-account token off stderr; one named `sigil-helper`
  runs at the capture itself. What `shim/gh` does stays as it is by the
  maintainer's ruling.
- **R-39 compares file identity only** (`-ef`, plus a `[ -e "$0" ]` guard because `-ef` answers
  false, not an error, for a path it cannot stat). A real-`gh` path that is a wrapper running `gh`
  from `PATH` re-enters the shim on every pass, and mints on each pass with no usable stored token. That limit is recorded, not checked.
- **FD-7: `gh` gets the caller's environment unchanged apart from FD-4's list.** Four mechanisms
  hold that and the helper's protection together.
  - **`GODEBUG` and `SIGIL_GITHUB_API_URL` are absent from the helper, and exact for `gh`.** The helper
    holds the App JWT: `GODEBUG=http2debug=2` makes Go's HTTP client log it to stderr, and the API URL
    variable sends it to a host the caller chose. Their set-ness and values are saved (`_sgs_godebug_set`,
    `_sgs_godebug`, `_sgs_api_url_set`, `_sgs_api_url`) before the `unset`, and exported again after
    step 7, before the `exec`: set (an empty value included) if they were set, absent if not.
    `TestShim_FD7_GodebugAndAPIURLReachGHAsInherited` and
    `TestShim_R13_HelperEnvironment_DebugAndAPIURLAreScrubbed` pin both halves. ⛔ **Decided, not open:** `BASHOPTS` and
    `BASH_XTRACEFD` are removed before the helper runs and are absent from `gh`'s environment too.
    Locked spec R-13 requires the removal and a test that they are absent from `gh`; the lead ruled
    (2026-11-25) that the spec is the governing text over FD-7's general rule, so FD-7's "unchanged"
    does not restore them.
  - **Every variable the script assigns starts with `_sgs_`**, a prefix a caller will not plausibly
    export, and the top `unset` line covers only those names. A caller-exported `name`, `url`, `repo`,
    `dir`, `file`, `class`, `now` or `top` reaches `gh` unchanged
    (`TestShim_FD7_CallerExportedGenericNamesReachGHUnchanged`); a prefixed name that arrives exported
    is unset before its first assignment, so the shim's value does not leak
    (`TestShim_InternalNamesAreNotExportedToGH` derives the names from the script, fails on one without
    the prefix and on a miss in the `unset` line). A new variable takes the prefix and joins the line.
  - **`command` in front of every command that runs after the load**, so an exported shell
    function of that name (bash imports `BASH_FUNC_name%%`; dash does not) is not run with the token
    variable in reach, unless a function planted earlier has redefined `command` (`RISK-E`, above); and
    **`unset -f command`** right after `set +x +v +a`, because bash lets an exported
    function replace `command` itself (measured 2026-11-25, macOS `/bin/sh`; Warden measured that the
    unset removes an imported `command` under bash 3.2 and is harmless under dash).
    `export` needs no prefix: a special builtin is found before a function in posix mode (measured: the
    shadowing test's control copy cannot make an `export` function run).
  - **The clock's readings are digits, checked before the arithmetic**, because a value such as
    `x[$(cmd)]` runs `cmd` there, and a leading zero (`0?*` arm) is refused too, because `08` aborts
    `$(( ))` with no class line. The same arm guards the minted count. A bad reading is refused as
    `mint-failed` with an empty `mint_seconds`. **The starting reading is checked before the load and
    the helper**, so a bad clock refuses before any token is loaded, or minted and dropped; the record is a
    `mint-failed` line with empty `mint_seconds` (the Data Model's "empty when no mint was attempted").
    The ending reading, checked after the mint, is recorded the same way.
- **`git_clean` fails closed when `awk` fails**: the names are captured first and the sentinel
  `--end--` must be the last line, so an `awk` that errors or dies part way refuses as `no-repo`
  instead of running git with an injected `GIT_DIR` in place.
- **The Linux fake `lsof` in `shim_harness_test.go` is checked on macOS only through a `/proc`-like
  fixture** (`shim_lsof_fake_test.go`). CI's ubuntu job is the only run against the real `/proc`.

## `check-gh-shim` (`shim/check-gh-shim`) — S7's one command

Invocation, pinned by T7 (plan D16; T8 and `MC-1`, the monthly lead-session check of R-50, call it this way):
`shim/check-gh-shim <owner/repo> <clone-path>`, both positional. `<clone-path>` is a clone of a
**different** repository, and the command runs from a working directory inside it. Exit 0 pass,
1 fail, 2 inconclusive; a non-zero exit puts one line `check-gh-shim: <check>: <reason>` on stderr,
`<check>` being `preconditions`, `byte-compare`, `pin-canary` or `login-check`. A wrong argument
shape is `preconditions` with the usage text, exit 2. ⚠ **Invoke it by absolute path:** it runs from
inside another repository's clone. The script never changes directory and finds its reference (`gh`)
from `$0` as invoked (measured 2026-12-03 with a stub script: `$0` is the path as given, relative
when invoked relative, and a relative path that resolves from the working directory still works). The
hazard is a relative path written against another directory, such as the lead's checkout: it does not
resolve from inside the clone, so the command does not start.

- **Order is the contract:** preconditions (2) → byte-compare → pin-canary → login-check, and a later
  check never runs when an earlier one did not pass. Preconditions are read as **conditions that must
  hold** (D19): the given clone's origin must resolve to a repository other than the expected one
  (compared case-insensitively) and the working directory must be inside the given clone. Both
  precede any shim call, so a refused run mints nothing.
- **It deletes the expected repository's stored token before the canary** (R-28), after reading the
  start time, so the call has to mint; a token stored earlier would pass a `sigil` that cannot mint.
  A deletion that fails is a `pin-canary` failure. No earlier check that fails deletes anything.
- **It holds no token and prints none.** It never echoes the shim's output; a mismatch reports a
  reason, not the text. The shared seeded control (a copy that prints the token on stdout or stderr)
  is in `shim_check_test.go`.
- **The canary decides on the call's whole output:** exit 0 and stdout exactly the expected
  repository and one newline. The record's minted line (stamped at or after the start, expected
  repository) only corroborates; it never passes a call by itself. A record path that is a symlink or
  not a regular file is **no corroboration and fails `pin-canary`**: the shim refuses to write one
  (`not_regular`), so a line found there was not written by the shim. The start's clock reading must be
  a UTC date-and-time shape, else `pin-canary` (an empty start would let every old line corroborate);
  the end-of-call day must be a `dddd-dd-dd` shape too, as the shim checks its own, because it names a
  file below `$HOME`; a call that crosses UTC midnight reads both days' files.
- **The reference is HEAD's committed blob for `gh` beside `$0`, and not the working tree or the
  deployed file.** `git ls-tree HEAD -- gh` names the entry's mode and blob id (status checked on its
  own, never piped), the mode must be `100755` or `100644` (a symlink at HEAD fails), and the deployed
  `gh` is hashed with `git hash-object --no-filters` and its id compared with the blob's: no
  working-tree state git can misreport (`assume-unchanged`, `skip-worktree`, a clean filter,
  `core.autocrlf`) is consulted. Every git read goes through `git_clean`, which unsets every `GIT_`
  variable and runs `git --no-replace-objects`: a `git replace` ref on HEAD's commit or tree makes
  `ls-tree` name a substitute blob (measured by Warden on git 2.54), so the byte-compare would pass on
  substituted bytes; `GIT_NO_REPLACE_OBJECTS` alone would be scrubbed with the other `GIT_` variables.
  `TestCheck_R28_ReferenceNotTheCommittedText_ExitsOneByteCompare` has a row for each of a replaced
  commit and a replaced tree (a replaced subtree below the root is not seeded).
  ⚠ **Known limit, signed:** the check trusts the local object store below the root tree without
  re-verifying it. `ls-tree` verifies the hashes of the commit and the root tree but not of subtrees
  (measured by Warden on git 2.54: overwriting the loose object for the `shim/` subtree made
  `git --no-replace-objects -C shim ls-tree HEAD -- gh` name a forged blob, rc 0; only `git fsck` sees
  it; a loose forgery of an already-packed object loses to the pack), so a same-user forgery of a
  subtree object is not detected. The maintainer signed it 2026-12-03, "State the limit, sign it
  (Recommended)": the spec's Dismissed review flags, "check-gh-shim final read (2026-12-03)". The comparison is by git
  object id, not a `cmp` of the two files' bytes: equal ids stand for equal bytes on a hash git trusts
  (**measured only on Apple Git-157, whose `git version --build-options` shows `sha1: SHA1_DC`**, sha1
  with collision detection; another build or a sha256 repository was not run). `byte-compare` also
  fails when the beside-file and the `gh` on `PATH` are the same file (`-ef`). The reason is not that
  the comparison could not fail: a deployed `gh` that links to the tracked file takes every later
  working-tree edit live with no commit, and this script reached through a symlink in the deployed
  directory reads its reference from that directory's repository, which is not this one. It also fails
  when git cannot be read (HEAD's entry unreadable) and when the beside-file is not a regular file
  (`-f`).
  ⚠ Only `gh` beside the script is compared with HEAD: `check-gh-shim` itself may be edited or
  uncommitted and the command still passes, and it does not check that the repository holding `gh` is
  the one the lead means. A deployed `gh` that equals HEAD's blob passes whatever the working tree
  holds. The fixture copies that run a seeded command (`shim_check_test.go`) are a copy of the script
  beside a copy of `shim/gh`, committed in their own throwaway repository. The two tests that run the
  real script in place, `TestCheck_R28_TheShippedPairInACommittedCheckout_ExitZero` and the edge tests
  (`check_gh_shim_edge_test.go`), deploy HEAD's `shim/gh` (`shimCommittedText`: `git cat-file blob
  HEAD:./gh`, replace refs off), not the working file, so an uncommitted edit to `shim/gh` leaves them
  green (demonstrated 2026-12-03: an appended line, `go test -run '^TestCheck_|^TestEdgeCheckGHShim'`
  green). They are red only when `shim/gh` is not committed at HEAD. Reasoned, not run: a test that
  reads the working `shim/gh` for another purpose (`shim_*_test.go`'s shim tests) is unaffected, and
  stays red on an edit to the shim by design.
- **The login check is negative by design:** only a line that is exactly `User` fails; a failing
  call passes. `gh`'s own stderr on that call is dropped, but lines beginning `gh shim:` (the shim's
  record, store and volume-warning lines) pass through; the call's exit status travels on fd 4 around the
  filter, so it is gh's and not the filter's, and the script captures it into the output string, where
  no decision reads it (only a line that is exactly `User` decides). gh's fd 4 is closed, so gh cannot
  write into that stream. Its positive control is R-36's one-time S4 control, not this command.
- **Exit 0 does not show the cross-call half of FD-11's canary** (a `cd` made in an earlier Bash call):
  the lead records that from the transcript (R-28's cross-call record).
- **Fail closed:** a check that cannot be evaluated (no `gh` on `PATH`, HEAD's entry for the tracked shim unreadable or
  not a regular file, the beside-file missing, clock unreadable) fails with its own check name (exit 1), never passes.
  `GODEBUG` is unset early, because the canary call's stderr passes through and
  `GODEBUG=http2debug=2` would log the token there (this verifier is not bound by FD-7).
  ⚠ Same hardening as the shim where it applies (first statement `set +x +v +a`, then `unset -f
  command`, a `_sck_` prefix with an `unset` line, `GIT_` variables unset for git reads);
  `shim_check_test.go` pins the first two and the prefix, lexically (the scan uses the shim test's
  anchor class, so an assignment in a case arm or after `;` is seen, but its own name classes: names of
  either case and `for` loop variables, with only `IFS` exempt; seeded rows for an upper-case
  assignment and a loop variable must be flagged; the unset-line scan reads `_sck_` names of either
  case, with its own seeded rows). Every external command the script runs is `command`-prefixed, started by
  `exec` (`exec git`), or run by a path containing a slash, which bash will not import a function for
  (Warden measured that bash 3.2 refuses `BASH_FUNC_/usr/bin/true%%`; the `"$_sck_gh"` calls), because a
  decision rides on each: `awk` (which `GIT_` names `git_clean` unsets), `tr` (the case fold in the
  expected-repository comparison) and `printf` (the CR and tab values) are prefixed, and
  `TestCheck_Hardening_ExportedFunctionCannotReplaceACommandADecisionRidesOn` pins `awk` and `tr`
  (not `printf`: reasoned, not run).
- **Not wired:** nothing runs it but the lead, by hand (once for S7, then in each `MC-1` run), and
  `just check`'s tests. A change to it is a
  change to a control; review it as one.

## Per-repo gotchas

- ⛔ **`sigil get` IS an on-demand, non-interactive, FULL-PERMISSION token printer — by design,
  and it dominates every bypass the `sigil token` TTY gate documents.** Three lines on stdin —
  `protocol=https`, `host=github.com`, `path=<owner>/<anything>` — and it writes
  `username=x-access-token` / `password=<full-permission installation token>` to stdout under a
  **pipe**. No pty, no prior git operation, a warm cache not required (a cold one mints), no subcommand, nothing the gate is
  near. ⚠ **`resolveInstallation` reads only the FIRST path segment**, so the repo half is
  arbitrary: `path=myorg/x` routes identically to `path=myorg/real-repo`. This is **required,
  not a defect** — git drives the credential helper over pipes on every invocation, so gating it
  would break every git operation on every wired repository. A stdout gate structurally cannot
  reach it. ⇒ **Do not read the `sigil token` TTY gate as controlling access to full-permission
  tokens**: the cheaper, fully-supported, unattended path to the same credential is the helper
  itself. Narrowing the grant the helper requests is a known follow-up (`exchange.go` POSTs
  `access_tokens` with a **nil body**, so git receives every installation permission including
  write when it needs repo read/write on one repo); the narrowing machinery already exists in
  `token_narrow.go`.
- ⛔ **The 1Password field TYPE is a landmine that has already detonated.** A *concealed* field
  strips PEM newlines. The key must be stored as multiline text or a file attachment.
  `config.example.toml` is authoritative on the shape. The failure surfaces as "no PEM block
  found" with nothing pointing at field type; `parseRSAPrivateKey`'s tests reproduce the
  symptom, but only a real 1Password round trip reproduces the cause.
- ⛔ **The empty `helper =` line in the gitconfig is deliberate** — `credential.helper` is a list
  accumulated across system → global → local, and an empty value resets it. Delete it as untidy
  and whatever was configured earlier answers first, typically the `gh` credential helper.
  `gh` holds a valid token, so it answers *successfully* every time and Sigil is never
  consulted. The failure is silent by construction: git operations keep working, just not
  through Sigil.
- ⛔ **`useHttpPath = true` is load-bearing.** Without it git sends no `path`, routing gets an
  empty owner, and every fetch fails with an error that never mentions gitconfig.
- ⚠ **`.gitignore` has two UNANCHORED entries: `config.toml` and `*.pem`.** They match at any
  depth. A fixture named `testdata/config.toml` would be **silently untracked** — the existing
  fixtures dodge this only by their names. A PEM fixture cannot be committed at all; generate keys
  in-process instead, as `jwt_test.go` and `parse_key_test.go` do.
- ⚠ **`run()`'s `default:` arm routes any unrecognised subcommand to `cmdGet`.** So `sigil --help`
  blocks reading stdin and then behaves as a credential helper. There is no help output.
- ⚠ **`$HOME` is read directly, rejecting `os.UserConfigDir()` / `os.UserCacheDir()` on purpose** —
  XDG variance makes them unpredictable under a test that sets only `HOME`. "Modernising" these
  silently relocates config and cache.
- ⚠ **Two swallowed errors are deliberate**, both with inline rationale: corrupt cache JSON is
  treated as a miss rather than a failure, and a cache-write failure is discarded because the token
  is already in hand. A linter-driven "fix" to either turns a cache problem into a credential
  failure.
- **28 MB binary, multi-second cold build.** The 1Password Go SDK is a WASM core, so the tree
  embeds a WASM runtime, the Extism plugin framework, and an OTLP/protobuf stack. Three direct
  dependencies, nine indirect.
- **Go 1.26.12** in `go.mod` — a `go` directive, so a **minimum, not a pin**, raised from 1.26.11
  to take GO-2026-7049, GO-2026-7051 and GO-2026-7052 (net/http, fixed in 1.26.12); before that,
  from 1.26.10 to take GO-2026-6859 (net/http, fixed in 1.26.11) and from 1.26.4 to take the
  standard-library advisories fixed in 1.26.10. There is deliberately no `toolchain`
  line. **Measured 2026-11-09 with go1.26.10 darwin/arm64, in a throwaway module:** with
  `go 1.26.10` and `toolchain go1.26.10`, `go build` fails (`go: updates to go.mod needed; to
  update it: go mod tidy`) and `go mod tidy` removes the line; a `toolchain` line newer than the
  `go` line (`go 1.26.4` plus `toolchain go1.26.10`) is kept. So the Go tool drops a toolchain
  line equal to the `go` line, and a `toolchain` line therefore cannot be the way to pin
  1.26.10 here. Tests use only the standard `testing` package: no
  assertion library, no mocks, no golden files.

## What is still open

- ⚠ **Installation permissions: read them live, and say which installation you read.** The
  installation carries more permissions than the original design documented, so do not quote any
  written list of them without re-measuring.
- **Rolling the https-`origin` wiring out to other repositories.** There is deliberately no global
  config doing this: every repo needing unattended access is wired individually, per clone. ⚠ **No
  code change is involved**: `resolveInstallation` reads git's credential `path` (`owner/repo`),
  never a filesystem path, and no `.go` file carries a hardcoded path. Keying the map by
  `owner/repo` rather than owner *would* be a code change, and this shape does not need it.
- ⚠ **A new repo may also need adding to the GitHub App installation.** An org installation may
  be `repository_selection: all`; a personal-account installation may be select-repos — check
  each live.
- **Narrow the credential-helper grant** so `git` gets repo-scoped access instead of the
  installation's full permissions. **Deliberately deferred, not deprioritised**, and it is the
  git-critical path, so it needs a spec and a real acceptance run rather than a quick patch. The
  property it closes is the first per-repo gotcha above.
- **The two test gaps were addressed; one remains partly open.** `parseRSAPrivateKey` is covered
  (see above). The channel-separation invariant is covered for `writeCredentialResponse` and for
  `sigil get`'s cache-hit path through the built binary; a token printed to stderr from the
  cache-miss path or the other subcommands still passes `just check`, and the only end-to-end check
  of those (`TestCLI_LeakScan_TokenNotInStderr`) is still gated on 1Password. Closing the wider
  invariant needs either a key-source seam so the built binary can reach the mint path in-gate, or a
  mechanism that bounds what may write to `os.Stderr` — neither exists.
- **One GitHub App per agent** was decided against, and the ruling names its own reversal
  condition: a second execution host. Self-announcing; nothing to watch for.
- **Whether `.claude/` stays gitignored** — undecided. It may be un-ignored later, since agent
  memories are written there. Currently ignored, and that is deliberate rather than an oversight.
  **Do not "fix" the `.gitignore` entry**, and do not read the absence of tracked agent memory as
  a defect.
