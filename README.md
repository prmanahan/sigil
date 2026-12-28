# Sigil

Sigil is a [git credential helper](https://git-scm.com/docs/gitcredentials) for GitHub. When git needs to authenticate to `https://github.com`, Sigil mints a short-lived GitHub App installation token and hands it to git. The App's private key stays in 1Password and Sigil reads it in process through a service account, so it doesn't need the 1Password desktop app, a biometric prompt or the `op` CLI, and nobody has to be at the machine.

You'd want this if you already keep secrets in 1Password and you have git running unattended on a machine you control, like an overnight job or a coding agent working through a long task. You have to have 1Password, but for people using 1Password it works great. I run it across my GitHub projects. If 1Password isn't part of your setup, [these other tools](#other-tools) are where to look.

Git receives the installation's full grant, meaning every permission the App holds on every repository that installation covers, and a cached token carries that for up to about 55 minutes. Narrowing git's token is planned and it isn't done.

## Why I built it

My unattended runs used to push over SSH with a key served by the 1Password SSH agent. That agent suspends when the Mac sleeps and expires when the session times out, which is exactly when an overnight run needs it, and the run would stop with `Permission denied (publickey)`. When I wrote the problem up in June 2026 it was the most common reason those runs halted, on 27 of the previous 30 days. Keeping the machine awake only worked around it.

I wanted a credential a process could use with nobody present, that kept working after the machine slept and didn't put a long-lived GitHub credential on disk. A GitHub App fits because it has two tiers: a private key that stays protected, and installation tokens that expire after an hour. A 1Password service account gets the key to a headless process, because its token authenticates the process with no prompt and doesn't depend on the desktop app. Sigil connects those two to git.

## What it doesn't do

- It only reads the key from 1Password. That's compiled in, and there's no option for a key file or an OS keyring.
- It only answers for HTTPS to `github.com`. Any other host or protocol gets no output, so git moves on to its next helper, and that means GitHub Enterprise Server isn't supported.
- It doesn't keep the credential away from other processes running as you. [What it protects and what it doesn't](#what-it-protects-and-what-it-doesnt) goes through that.
- There's no prebuilt binary and you write a small wrapper yourself, so setup is twelve steps.
- It has only been used on macOS, though CI also runs the tests on Linux, where they pass with the two CLI tests that drive the binary under `script` skipped. The only macOS-specific piece is the Keychain call in the wrapper.

### Other tools

None of these need 1Password. The first two are credential helpers, and the other two keep the App key off the machine doing the work:

- [bdellegrazie/git-credential-github-app](https://github.com/bdellegrazie/git-credential-github-app) is a Go binary, configured with one helper line per org in your gitconfig, that reads the App key from a file.
- [AmadeusITGroup/gh-app-auth](https://github.com/AmadeusITGroup/gh-app-auth) is a `gh` extension that routes by URL prefix to several Apps or PATs, keeps tokens in memory only, and takes the key from the OS keyring with a filesystem fallback.
- [openabdev/octobroker](https://github.com/openabdev/octobroker) is a server gateway where agents hold a revocable broker key and it holds the App key.
- [octo-sts/app](https://github.com/octo-sts/app) is a service that swaps an OIDC token from a CI or cloud workload for a GitHub token when a trust policy in the repository matches.

The bdellegrazie and Amadeus helpers both predate Sigil. All four projects move, so check their own docs for what they do today.

## How a request flows

This is the path of a credential request from git, for both a cache hit and a miss.

```mermaid
sequenceDiagram
    participant Git as git
    participant Wrapper as sigil-helper
    participant Sigil as sigil
    participant Cache as token cache
    participant OP as 1Password
    participant GH as GitHub

    Git->>Wrapper: request on stdin (protocol, host, path)
    Wrapper->>Sigil: exec with OP_SERVICE_ACCOUNT_TOKEN set
    Note over Sigil: Owner not in the config? Error, before Sigil<br/>reads the App key or makes a network call.
    Sigil->>Cache: live token for this installation?
    alt cache hit
        Cache-->>Sigil: token
    else cache miss
        Sigil->>OP: resolve the App private key
        OP-->>Sigil: key, held in memory only
        Sigil->>GH: signed App JWT, no request body
        GH-->>Sigil: one-hour token with the full grant
        Sigil->>Cache: token, with expiry cut by five minutes
    end
    Sigil-->>Git: username=x-access-token and password=token
```

Git runs the helper with the request on stdin: protocol, host and, because `useHttpPath` is set, the repository path. The wrapper puts the service-account token in the environment and execs `sigil`, and Sigil ignores anything that isn't HTTPS to `github.com`. It then takes the owner from the path and looks up the installation ID in the config. An owner that isn't there is an error, because there's no default installation, and this happens before Sigil reads the App key or makes any network call.

Next is the cache. A live token for this installation goes straight back to git without reading 1Password or calling GitHub, so 1Password reads follow the tokens Sigil mints and not the requests git makes, which matters because [1Password rate-limits service accounts](https://www.1password.dev/service-accounts/rate-limits). A missing or corrupt cache file counts as a miss.

On a miss, Sigil resolves the key from 1Password and signs an RS256 JWT, dated 60 seconds in the past to allow for clock skew and expiring in 10 minutes, which is GitHub's limit. It sends that to `POST /app/installations/{id}/access_tokens` with no request body, which is why the token carries the full grant. A 401 gets exactly one retry with a fresh JWT, for the case where the JWT aged out in flight.

The token is cached with its expiry cut by five minutes, so a cache hit can't hand back a token about to die mid-push, and it goes to stdout as the two lines git expects:

```
username=x-access-token
password=<token>
```

## Where things live

The cached token is the only credential `sigil` itself writes to disk. The `gh` shim, if you use it, also keeps a landing token there ([Where the token is kept](#where-the-token-is-kept)). This is where each piece sits and how they connect.

```mermaid
flowchart TB
    subgraph onepw ["1Password"]
        key["GitHub App private key<br/>in a dedicated vault"]
    end

    subgraph machine ["Your machine"]
        store["Service-account token<br/>Keychain, or wherever your wrapper reads it"]
        wrapper["sigil-helper<br/>sets OP_SERVICE_ACCOUNT_TOKEN"]
        sigil["sigil process<br/>holds the key in memory only during a mint"]
        config["~/.config/sigil/config.toml<br/>op:// reference, App ID, owner map"]
        cache["~/.cache/sigil<br/>installation tokens, 0600"]
        gitclient["git"]
    end

    subgraph github ["GitHub"]
        api["Installation token API"]
        repo["Repository"]
    end

    store --> wrapper
    wrapper --> sigil
    config --> sigil
    key -- "read over the API, never written to disk" --> sigil
    sigil -- "signed App JWT" --> api
    api -- "one-hour token, full installation grant" --> sigil
    sigil -- "token and expiry" --> cache
    cache -- "live token" --> sigil
    sigil -- "token on stdout" --> gitclient
    gitclient -- "token over HTTPS" --> repo
```

| Piece | Where it lives | Lifetime | What it can do |
|---|---|---|---|
| App private key | A dedicated 1Password vault, and Sigil's memory during a mint. Sigil never writes it to disk. | Until you rotate it | Mint tokens for every installation of the App |
| Service-account token | Wherever your wrapper reads it from (the macOS Keychain on my machine), then the `sigil` process's environment. The config has no field for it. | Until it expires or you revoke it | Read that one vault |
| Installation token | `~/.cache/sigil`, as one `0600` file per installation in a `0700` directory, and stdout on its way to git | One hour, served from the cache for up to about 55 minutes | Everything the App was granted on that installation |
| Landing token kept by the `gh` shim, if you use it | `~/.cache/sigil/gh-shim`, as one `0600` file per repository in a `0700` directory, and the real `gh`'s environment | One hour, reused by the shim for 50 minutes | Write to that one repository, as `token --landing` grants |
| Config | `~/.config/sigil/config.toml` | Until you change it | Nothing. It holds an `op://` reference, the App ID and the owner map, and no secrets |

## What it protects and what it doesn't

The design is aimed at leaks. Sigil never writes the App key to disk, so it won't turn up in a backup. An installation token expires within the hour, though until then a leaked one is worth everything it was granted. The one standing secret on the machine is the service-account token, which reads one vault, and you can revoke it without touching the App key. A cached token doesn't need the service-account token, so revoking that doesn't stop Sigil serving a cached token. To cut Sigil off fully, also empty `~/.cache/sigil` (the `gh` shim's `gh-shim` directory inside it included), and a token already handed out stays valid at GitHub until it expires, up to an hour.

It doesn't stop something running as your user on the same machine. Any such process can do what git does: write three lines to `sigil-helper` and get a token for any owner in your config. It can also read the cache file, because `0600` only keeps out other users. And if your wrapper reads the service-account token without a prompt, that process can run the same command and read the App key itself. Narrowing git's token would limit what a leaked token can do, and it wouldn't change anything for a process that can ask for another one. Keeping the App key out of reach of your agents takes a separate OS user or host, and the last two under [Other tools](#other-tools) are built around holding it somewhere else.

`sigil token <owner>` prints the same full-grant token directly, and it reads and writes the same cache as git. It refuses a pipe or a file as stdout, and that check is a speed bump. It turns the accidental case into a loud failure before Sigil reads the App key, but it only tests for a character device, so `> /dev/null` passes and still mints and caches a token. A pty walks straight through it too, and the helper path gives the same token to anything that asks over a pipe, as it has to for git to work.

Everything going through one App also shows up on GitHub as one actor, so you can't tell two agents on the same machine apart by who pushed.

A few smaller rules the code holds to:

- Cache permissions are re-applied after every write, because the mode argument is ignored when the file already exists. A cache file holds a token and an expiry and nothing else.
- The API base URL has to be HTTPS, or plain HTTP on loopback for tests, and that's checked before the key is read.
- Error messages don't quote key or token material.

## Why a GitHub App, and why 1Password

I compared a GitHub App against these four options. Classic PATs and plain `gh auth` weren't among them.

| Option | Why I passed |
|---|---|
| Fine-grained PAT | A standing secret, usable for the rest of its life if it leaks, and it acts as me, which muddies attribution |
| Machine user with a fine-grained PAT | Clean attribution, at the cost of a second GitHub account to secure, and the token still stands |
| Per-repo deploy keys | The tightest scope of the lot, but they're git-only and I wanted pull requests through the API too. They also sit on disk in plaintext by default, one per repository |
| Personal SSH key in the 1Password agent | Account-wide scope, and this is the setup that kept halting |

Keeping the App key directly in the Keychain or a `chmod 600` file would also have worked, with fewer moving parts. The hop through 1Password means what sits on the machine is a read-only token for one vault, and I can revoke that without touching the App key. That helps if the token leaks off the machine or the machine is lost, and it adds little against something already running as me.

I use one App for everything on the machine. Per-agent Apps would give each agent its own actor on GitHub and its own revocation, and I gave those up because they'd mean a key, an installation and a rotation per agent, all on one machine that holds every key anyway. A second host running agents would change that answer.

Sigil is in Go where I'd normally default to Rust. When I built it there was no official 1Password SDK for Rust, so Rust would have meant shelling out to `op` and parsing its output, while the official Go SDK reads the key in process. The cost shows up in the supply chain: the SDK is a WASM core, so the tree brings in a WebAssembly runtime, a plugin framework and an OpenTelemetry and protobuf stack, and the binary comes to about 28 MB.

## Setup

You need a 1Password plan with service accounts and Go 1.26.12 or newer.

1. **Register a GitHub App** on your account, with the webhook off. Set its visibility to *Any account* if it has to install anywhere other than the account that owns it, because a private App can only install there. Public controls who can discover and install the App, and it doesn't expose the key. Note the App ID, which isn't a secret.
2. **Set its repository permissions** to what your automation needs and no more. That's what the App is granted, and git gets all of it.
3. **Generate a private key** and download the `.pem`.
4. **Install the App** on each account or org. Each installation ID is in the URL you land on afterwards.
5. **Store the `.pem` in a dedicated 1Password vault**, as a file attachment or multiline text and never as a concealed field. A concealed field strips the PEM's newlines, and what you see later is `no PEM block found`, with nothing pointing at the field type. Delete the local `.pem` afterwards.
6. **Create a read-only service account** scoped to that vault. Service accounts can't read the built-in vaults, which is why it has to be a dedicated one, and vault access can't change after creation, so getting it wrong means recreating the account.
7. **Put the service-account token somewhere your wrapper can read it without a prompt.** I use the macOS Keychain on an encrypted disk. Don't use `launchctl setenv`, which makes it readable process-wide.
8. **Build and install:**

   ```bash
   git clone https://github.com/prmanahan/sigil.git
   cd sigil
   go build -o ~/.local/bin/sigil .
   ```

9. **Write the wrapper** at `~/.local/bin/sigil-helper` and make it executable. Sigil reads the token from `OP_SERVICE_ACCOUNT_TOKEN` and nothing else, so the Keychain here is one way of supplying it and the wrapper is yours to change:

   ```sh
   #!/bin/sh
   set +x +v +a
   unset GODEBUG SIGIL_GITHUB_API_URL
   OP_SERVICE_ACCOUNT_TOKEN="$(security find-generic-password -s <keychain-item> -w)"
   export OP_SERVICE_ACCOUNT_TOKEN
   exec "$HOME/.local/bin/sigil" "$@"
   ```

   Keep those two lines first, in that order. If the caller has shell tracing switched on through `SHELLOPTS`, the token line would otherwise print the service-account token to stderr. `GODEBUG=http2debug=2` could make Sigil log its GitHub tokens there, and `SIGIL_GITHUB_API_URL` would send its sign-in to another host.

   Keep the `"$@"`. Git passes `get`, `store` or `erase` as an argument, and Sigil treats no argument as `get`.

10. **Write the config.** Copy `config.example.toml` to `~/.config/sigil/config.toml` and fill in the `op_key_ref`, the `app_id`, and one line under `[installations]` for each owner.
11. **Register the helper** in your git config:

    ```gitconfig
    [credential "https://github.com"]
        helper =
        helper = !sigil-helper
        useHttpPath = true
    ```

    - **The empty `helper =` is deliberate.** `credential.helper` is a list that git accumulates across system, global and local config, and an empty value resets it. Without that line, whatever was configured earlier stays ahead of Sigil. If that's `gh auth git-credential`, it holds a valid token and answers successfully every time, so git keeps working and Sigil is never consulted.
    - **The `!` makes it a shell command**, so `PATH` applies. Without it git looks for an executable called `git-credential-sigil-helper` and finds nothing. An absolute path works too and needs no `!`.
    - **`useHttpPath = true` makes git send the repository path**, which Sigil needs for routing. Without it every request fails with `repoPath is empty`, an error that never mentions git config.

    The block only fires for HTTPS requests to `github.com`, since SSH remotes never touch git's credential system. It can go in your global config or in one repository's `.git/config`, which is how I wire mine, clone by clone.

12. **Verify.** `sigil-helper doctor` checks the config, that the service-account token is set, the key read and a JWT mint without contacting GitHub. After that, a successful push doesn't prove Sigil served it, because another helper may hold a valid token too. To check, empty `~/.cache/sigil`, push or fetch a private repository, and look for a new file there. A fetch from a public repository won't do, because git only asks for a credential when GitHub challenges it.

### Optional: the `gh` shim for agent sessions

`gh` on its own uses whatever login it holds. The shim is a replacement `gh` for agent sessions: it finds the repository the session is working in, takes a landing token for that repository only (the one it stored less than 50 minutes ago, or a new one from `sigil-helper token --landing <owner>/<repo>`), and runs the real `gh` with that token in that one process's environment. It is `shim/gh` in this repository, a POSIX `sh` script, and nothing installs it for you. A Claude Code `SessionStart` hook puts it first on `PATH`. This is task #4741 in the maintainer's tracker.

**What it can take down.** Once the hook entry below is in place, every Claude Code session on the Mac that runs it, in every repository, lead and dispatched alike, gets the shim first on `PATH` for its Bash calls, so `gh` found by name there is the shim (the exceptions are listed below). Outside a clone whose `origin` is an `https://github.com/<owner>/<repo>` URL that your App and config cover, `gh` fails with a `gh shim:` line. The same goes for any call that has to mint and can't. The shim runs `gh` with its own config directory (`~/.config/sigil/gh`) and data directory (`~/.local/share/sigil/gh-data`), so a call that goes through it never uses your stored `gh` login. A mint reads 1Password, and git shares that daily limit: once it is used up, `gh` stops when its stored tokens run out, and git when its cached ones do. The shim mints at most about once in 50 minutes for each repository in use, except that calls which start together with nothing stored can each mint, and that while storing the token keeps failing, every call mints. No hook runs at your own terminal and no shell start-up file is edited, so `gh` there is unchanged.

**What it does not do.** The shim is a default path, not a boundary: a session can still ask Sigil directly for a wider token ([What it protects and what it doesn't](#what-it-protects-and-what-it-doesnt)). A session or command that misses the shim runs the real `gh`, on your own login while you have one, and **nothing reports it**: no error, no warning and no line in the record. Once you have removed that login (`gh auth logout`), a missed call fails for want of a login instead. Known and possible ways to miss:

- A hook command gets the real `gh` (measured with a stand-in shim).
- A command that runs `gh` through a login shell (`bash -lc`, `zsh -lc`) gets the real `gh`: on my Mac the start-up files put Homebrew first, while a direct call, `sh -c`, `bash -c` and `zsh -c` got the shim.
- A status-line command and an MCP stdio server get the real `gh`.
- A session whose repository sets `disableAllHooks` in its own settings gets the real `gh`, because the hook is stopped. A cloned repository can carry that setting.
- A command that calls the real `gh` by its absolute path skips the shim.
- A shim that is not executable is passed over and the real `gh` runs (measured with mode 644). A renamed shim is passed over the same way (inferred).
- A session started before the entry was added keeps its old `PATH`.
- A `--bare` session skips hooks (from `claude --help`, not run).
- Not measured: a `--no-session-persistence` session, an entry lost from the settings file, a session that doesn't read your user-level settings (`--settings`, `--setting-sources`, `CLAUDE_CONFIG_DIR`), a Claude Code upgrade that changes how hooks or `CLAUDE_ENV_FILE` work, a later `PATH` change that puts another `gh` first, and a missing shim directory.

These do get the shim: `claude -p`, `-w`, `--bg` and `--resume` sessions, a session after `/clear` or `/compact`, `!` commands and slash-command shell blocks. A hook that exits 1 after writing its line still applies. Measured 2026-12-28 on Claude Code 2.1.358, apart from the items that say otherwise.

#### Setup

1. **Choose the shim directory.** It is a fixed absolute path outside every clone and worktree, holding nothing but `gh`, in a place nothing else installs into, updates or removes: not `~/.local/bin`, not a package manager's tree. It must also not be a directory already on `PATH`, or the shim would shadow `gh` for your terminal too. I use `~/.local/share/sigil/gh-shim-bin`. Run `mkdir -p ~/.local/share/sigil/gh-shim-bin` and `chmod 700` it.

2. **Write the real-`gh` path.** The shim needs the absolute path of the real `gh`, and it finds it in the first line of `~/.config/sigil/gh-real-path`. Setting `SIGIL_GH_REAL` in the environment overrides the file. Take the path from your own terminal, not from an agent session, and check what you wrote:

   ```bash
   command -v gh > ~/.config/sigil/gh-real-path
   cat ~/.config/sigil/gh-real-path    # one absolute path to the gh binary, not an alias or a function
   ```

   **It must be a real binary, not a wrapper that calls `gh` from `PATH`.** The shim refuses a path that is its own file, by path or by file identity. It can't see through a wrapper: a script that runs `gh` from `PATH` finds the shim again and never reaches `gh`, and any pass with no usable stored token mints another one and spends the 1Password rate limit. That limit is documented, not checked.

3. **Place the shim by a temporary name, then rename it onto `gh`.** The rename means a session never finds a half-written `gh`:

   ```bash
   install -m 755 shim/gh ~/.local/share/sigil/gh-shim-bin/.gh.new
   mv ~/.local/share/sigil/gh-shim-bin/.gh.new ~/.local/share/sigil/gh-shim-bin/gh
   ```

4. **Add the hook entry** to your user-level settings, `~/.claude/settings.json`, by the [guarded edit](#editing-the-settings-file) below. It goes in `hooks.SessionStart`, after any entries already there, with no `matcher`. This is the element to add:

   ```json
   {
     "hooks": [
       {
         "type": "command",
         "command": "printf 'export PATH=\"%s:$PATH\"\\n' \"$HOME/.local/share/sigil/gh-shim-bin\" >> \"$CLAUDE_ENV_FILE\""
       }
     ]
   }
   ```

   If you chose another directory, change that one path. The command appends one line to the file Claude Code names in `CLAUDE_ENV_FILE`, which each Bash call runs before its command. `$HOME` is expanded when the hook runs, and `$PATH` is written as it stands, so each call expands it. The command does nothing else: it runs no `gh` or Sigil, reads no secret and has no condition on the directory or repository.

5. **Verify**, from a newly started session, with no `PATH` set by hand.
   - As its first Bash command, `command -v gh` prints the shim path, and the session's env file, under `~/.claude/session-env/`, holds the line naming the shim directory. In your own terminal it prints the real `gh`.
   - `cmp shim/gh ~/.local/share/sigil/gh-shim-bin/gh` exits 0, so what is deployed is the tracked script.
   - `gh api repos/<owner>/<repo>` from inside a covered clone returns, and adds a line to today's record. A second call within 50 minutes adds a `reused` line.
   - `shim/check-gh-shim <owner>/<repo> <clone-path>` passes. Run it by its absolute path from inside a clone of a *different* repository: `<owner>/<repo>` is the session's own repository, and `<clone-path>` is that other clone. It deletes that repository's stored token first, so that the shim has to mint. Record the pass with the checkout's `git rev-parse HEAD`, which [a fault in the shim alone](#a-fault-in-the-shim-alone) needs.

#### Deploy order

Each step is a stop if it fails, and the next one waits.

1. **The `sigil` binary.** Keep the prior one first, outside every `PATH` directory so a second `sigil` never sits where a shell could find it: copy `~/.local/bin/sigil` to `~/.local/share/sigil/sigil.prev`, then record `shasum -a 256` of both files and check the two values are equal. Run `sigil-helper doctor` once and note it passes. Build the new binary to a temporary name, rename it onto `sigil`, and record its `shasum -a 256` and the `git rev-parse HEAD` of the commit it was built from. This replaces the binary every wired clone's `git` uses, so the credential-helper path is the one to watch.
2. **A landing mint, typed by hand at your terminal:** `sigil-helper token --landing <owner>/<repo>` against a throwaway repository. The token prints on your screen, so don't run it from an agent's tool call, where it would land in a transcript. A zero exit means GitHub's grant matched the request.
3. **The shim directory and the shim**, setup steps 1 to 3.
4. **The hook entry, last**, setup step 4, then step 5.

#### Editing the settings file

Every edit to `~/.claude/settings.json`, whether it adds the entry or removes it, changes that one entry and nothing else. **Never restore the whole file from a copy.** It also holds other hooks and your permission rules, deny rules included, and Claude Code writes to it too. If it stops parsing, a new session may run without those hooks and rules (not measured).

1. Take a copy of the file.
2. Build a candidate in the same directory, with the same file mode: the copy's contents with the one `SessionStart` element added or removed.
3. Check that the candidate parses as JSON, and that comparing the parsed candidate with the parsed copy shows exactly that one entry added or removed.
4. Read the settings file again. Rename the candidate over it only if that read is byte-identical to the copy. Otherwise discard the candidate and start again from a new copy.
5. After the rename, check three things: the file parses; the comparison with the copy shows exactly the one entry; and a newly started throwaway session shows the change, with `command -v gh` as its first Bash command. After an addition it prints the shim path, and the session's env file, under `~/.claude/session-env/`, holds the line naming the shim directory. After a removal it prints the real `gh` and no env file of that session holds the line.

If the parse or the comparison fails after the rename, make another one-entry edit the same way until both pass, ending either with the change you meant or with no change. If the new session doesn't show an addition, remove the entry the same way and stop. A write that Claude Code makes between the read in step 4 and the rename is lost, and nothing detects it.

#### Reversal order

1. **Remove the hook entry first**, by the guarded edit. New sessions get the real `gh`. An older session you resume may keep the shim until step 3 removes it (inferred, not run).
2. **Leave the shim directory in place** until every session started before the removal has ended. A running session keeps the `PATH` line, and there is no switch that reaches it. Read the running Claude Code processes' start times (for example `ps -axo pid,lstart,command | grep '[c]laude'`, which can also match things that aren't sessions), check none is earlier than the removal, and record that.
3. Remove the shim: `rm ~/.local/share/sigil/gh-shim-bin/gh`, then the directory. Then remove the stored tokens: `rm -r -- "$HOME/.cache/sigil/gh-shim"`.
4. If the binary is at fault, restore the prior one: check `shasum -a 256 ~/.local/share/sigil/sigil.prev` matches the value you recorded, copy it to a temporary name in `~/.local/bin` and rename that onto `~/.local/bin/sigil`, then check `shasum -a 256 ~/.local/bin/sigil` matches the recorded value again.
5. In a newly started session, confirm `command -v gh` prints the real `gh`.

**If you have removed your `gh` login**, that real `gh` fails for want of a login, and reversing does not include logging in again. Agent sessions then have no working `gh` until the shim is back.

`~/.config/sigil/gh-real-path` and the record directory are inert once the shim is gone, and you can delete them. The shim needs no Claude Code permission rule containing `sigil`, so reversal has none to remove.

#### A fault in the shim alone

Put back the last committed `shim/gh` that passed `check-gh-shim`, from the commit recorded with that pass. Check that commit out in a worktree (`git worktree add <dir> <commit>`), place `<dir>/shim/gh` as in setup step 3, then run `<dir>/shim/check-gh-shim` by its absolute path, because it compares the deployed shim with its own checkout's HEAD. Unlike a reversal, this reaches every running session at its next `gh` call. Before the first recorded pass there is no such commit, so use the reversal.

#### Where the token is kept

The shim keeps each repository's landing token in one file, `~/.cache/sigil/gh-shim/<owner>+<repo>`, mode `0600` in a `0700` directory: the mint time, the repository and the token. It reuses it for 50 minutes, then mints and replaces it. An expired file stays until the next mint for that repository, and a call killed while writing can leave a `.tmp.<pid>` file beside it. Either token is dead within an hour of its mint.

The shim checks the file's form, age and repository, not where it came from. Anything running as you can write a file it will use.

#### A token GitHub refuses

A refused token stays in use until it is 50 minutes old or its file is removed. That file holds a live token, so don't open or print it. After an HTTP 401 from `gh`, remove it and run the call again:

```bash
rm -f -- "$HOME/.cache/sigil/gh-shim/<owner>+<repo>"
```

Replace `<owner>+<repo>` with your repository (`octocat+hello-world`, for example): as written, the command removes nothing and exits 0. Use the double quotes: in single quotes `$HOME` doesn't expand, and the command removes nothing and reports success. A `gh auth` call through the shim is refused, and the refusal line gives the same command with the full path.

A call that waits, such as `gh run watch` or `gh pr checks --watch`, can start with as little as ten minutes left on its token. When it fails that way, run it again.

#### Reading the record

Every call that gets as far as finding the repository adds one tab-separated line to `~/.local/state/sigil/gh-shim/<UTC date>.log`: time, `<owner>/<repo>`, the grant class, the outcome (`minted`, `reused`, `mint-failed`, `no-repo` or `refused`) and the mint time in seconds, empty when nothing was minted. It holds no token. When a day's mint count nears 70% of an assumed daily read limit, the shim prints a volume warning once and leaves a `<UTC date>.warned` marker in the same directory. One command reads both:

```bash
tail -n +1 ~/.local/state/sigil/gh-shim/*.log ~/.local/state/sigil/gh-shim/*.warned
```

(`zsh` says `no matches found` for a pattern with no files, so with no marker yet, read the `.log` pattern alone.)

### Optional: a second remote for your own pushes

GitHub records a push against the credential that made it, so pushes through Sigil are recorded as the App. To keep some pushes under your own name, add a second remote over SSH with `git remote add ssh_origin git@github.com:<owner>/<repo>.git` and push to it by name, since SSH uses your own key and never consults git's credential system. Don't combine this with a `url.<base>.insteadOf` rewrite of `git@github.com:` to HTTPS, because `insteadOf` applies to remote names too and would send those pushes through Sigil as the App.

## Commands

Anything that reads the key needs `OP_SERVICE_ACCOUNT_TOKEN` in the environment, so run these through the wrapper.

| Command | What it does |
|---|---|
| `sigil-helper` or `sigil-helper get` | The credential-helper path. Reads a request on stdin and writes credentials to stdout |
| `sigil-helper token <owner>` | Prints a full-permission installation token for that owner, cached. Refuses a pipe or a file as stdout, though `> /dev/null` passes and still mints and caches |
| `sigil-helper token --rate-limit-only <owner>/<repo>` | Prints a token with `metadata:read` on exactly one public repository, which is enough to raise the REST rate limit and nothing else. GitHub's grant is verified first, and a mismatch revokes the token and errors. A private repository counts as a mismatch. Never cached, and it runs unattended |
| `sigil-helper token --landing <owner>/<repo>` | Prints a write-capable token for exactly one repository: `contents`, `pull_requests` and `workflows` write, `checks` and `metadata` read. GitHub's grant is verified first, and a mismatch revokes the token and errors. `sigil` never caches it, and it runs unattended. The `gh` shim calls it and keeps its own copy for 50 minutes |
| `sigil-helper doctor` | Checks the config, that the service-account token is set, the key read and a JWT mint without contacting GitHub. Prints the App ID, counts and sizes, and never key or token material |
| `sigil-helper store` or `erase` | No-ops, because git expects them to exist |

`--rate-limit-only` and `--landing` check what GitHub granted, because a grant can differ from the request. In a live run against the API, an empty `permissions` object was granted every permission the installation held, write included, and an empty `repositories` list came back as `repository_selection: all`. So these two forms compare the response with what they asked for before they print anything. Git's path asks for nothing narrower, so it has nothing to compare.

Any subcommand Sigil doesn't recognise, `--help` included, falls through to the credential-helper path and blocks reading stdin. There's no help output.

## Development

```
just check     # go vet, gofmt check, tests
just test      # tests only
just build     # writes ./sigil
```

The tests use Go's `testing` package with no assertion library, and `jwt_test.go` also uses `golang-jwt`. GitHub is mocked with `httptest` and RSA keypairs are generated in process. Three tests skip unless both `OP_SERVICE_ACCOUNT_TOKEN` and `SIGIL_TEST_OP_KEY_REF` are set: the end-to-end path, the whole-binary check that a token doesn't reach stderr, and the whole-binary check of `token --landing`, where a verified grant puts the token on stdout alone and caches nothing, and a widened grant prints no token and is revoked. The two CLI tests that drive the binary under `script` also skip off macOS. The default run does check stderr on `sigil get`'s cache-hit path through the real binary, and on the one function that writes credentials, but a run without real 1Password credentials hasn't exercised a live mint. A GitHub workflow runs `just ci` (vet, format, tests and `govulncheck`) on pull requests, on pushes to `main` and once a week; the three 1Password-gated tests do not run there. Run `just ci` yourself before opening a PR. The secret scan is separate and optional. `just hooks` installs a copy of that scan, which needs `gitleaks` on your `PATH`, into your clone. It covers `git commit` only, `--no-verify` skips it, and it's a convenience, not a boundary. `just secret-scan` runs the full history and tree scan by hand.

## License

Apache-2.0. See [`LICENSE`](LICENSE).
