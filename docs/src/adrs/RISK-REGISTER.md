# Risk register

Above-the-bar risks the maintainer accepted or deferred, one entry each, numbered `R-NNNN` from `R-0001`. Each entry is taken from the Frame named on its `Architecture session` line, which carries the full text; ratings are `likelihood/impact`. A field the Frame does not state reads "not stated in the Frame".

## R-0001: Indirect reach of a landing token

- **Status:** accepted
- **Date signed off:** 2026-11-11
- **Signed off by:** the maintainer. His choice, verbatim: "Accept, one signature (Recommended)". It covers the world after his `gh` login is revoked (the Frame's `ED-6`, answered yes).
- **Rating:** medium/high — above the bar
- **Actor:** ACTOR-1, or ACTOR-3 through it by attacker-written issue or pull-request text that a session reads through `gh`
- **DFD element:** DF-11, the path by which a session reads that text
- **STRIDE category:** not stated in the Frame
- **Architecture session:** `docs/intent/lead-session-gh-token-frame.md`, `## Accepted and deferred risks`, `RISK-A`
- **Rationale:** A token that can land can change any file on the default branch where nothing protects it, workflows included, and a workflow it changes can read any secret that workflow can reach, which may include a credential for another repository. "One repository" is the token's direct reach, not its indirect reach. No lens covers that steering, and narrowing does not change the route, only bounds its direct reach to the session's repository. Written to hold once his login is off: at that point the highest authority reachable in a session is `sigil get`'s full grant and the service account's reach (RR-4 to RR-6), and this token remains narrower than those.
- **Trigger (deferred only):** not applicable. Ending event: agent sandboxing, which is self-announcing, because someone has to provision it.
- **Compensating controls (if any):** the narrowing, which bounds the token's direct reach to the session's repository (the Frame's `FD-1` to `FD-3`, `FD-7`)
- **Review date:** not stated in the Frame

## R-0002: Wider routes left open to ACTOR-1

- **Status:** accepted
- **Date signed off:** 2026-11-11
- **Signed off by:** the maintainer. His choice, verbatim: "Accept (Recommended)".
- **Rating:** medium/high — above the bar
- **Actor:** ACTOR-1
- **DFD element:** not stated in the Frame as one element; the routes are the Frame's residual routes RR-1 to RR-7
- **STRIDE category:** not stated in the Frame
- **Architecture session:** `docs/intent/lead-session-gh-token-frame.md`, `## Accepted and deferred risks`, `RISK-B`
- **Rationale:** RR-1 and RR-2 end when his login is off; the rest remain, as the intake's Non-goals state. RR-4 is the one an ordinary command reaches: `git push https://github.com/<other-owner>/<other-repo>.git`, from the session's own clone, pushes with a full-grant token to any covered repository, workflow-bearing branches included. On a default branch nothing protects, that is a merge without a pull request, which the repository pin does not stop. If the Frame's `LT-9` fails, the extension route returns as one above the bar, this signature does not cover it, and it is put to him for signature before the run with nobody present.
- **Trigger (deferred only):** not applicable. RR-4's closing work, narrowing the credential helper's grant, is parked, human-noticed: read whenever he revokes his `gh` login from sessions. (Pointer, 2026-12-15: no separate login-revocation work exists; the removal is `FD-11` item 7, where the lead reads the parked narrowing work and records its state.) Ending event: agent sandboxing, as for `R-0001`.
- **Compensating controls (if any):** not stated in the Frame
- **Review date:** not stated in the Frame

## R-0003: 1Password daily limit exhausted by ordinary use

- **Status:** deferred
- **Date signed off:** 2026-11-11
- **Signed off by:** the maintainer. His choice, verbatim: "Defer to the rule (Recommended)".
- **Rating:** high/medium — above the bar; below it if `DEF-1`'s decision rule comes out below its line, or once his choice under it is in place
- **Actor:** ACTOR-1, through ordinary heavy use
- **DFD element:** not stated in the Frame
- **STRIDE category:** not stated in the Frame
- **Architecture session:** `docs/intent/lead-session-gh-token-frame.md`, `## Accepted and deferred risks`, `RISK-C`
- **Rationale:** Per-call minting raises what was a recoverable quota worry to something ordinary use can reach, at least on the lowest tiers. At the 1,000-a-day limit the Frame uses, on the measured peak day, the limit is reached above about 1.8 reads per mint, and that count is a floor [estimate]. Reaching it stops `gh` and, within 55 minutes, git on every lane until the limit resets. Mitigation: the Frame's `DEF-1`.
- **Trigger (deferred only):** `DEF-1`'s decision rule, evaluated before the run with nobody present, which does not start until the rule's result is recorded (the Frame's `FD-11`); in running, the `FD-9` warning, which fires on the mint count at the same line. (Pointer, 2026-12-28: the rule came out above its line, and the maintainer chose `DEF-1`(a), reuse of a stored token, on 2026-12-28; it takes effect when the shim that applies the Frame's `FD-8` is placed.)
- **Compensating controls (if any):** not stated in the Frame
- **Review date:** not stated in the Frame

## R-0004: `gh` falls through onto the maintainer's login when the hook route breaks in a Bash command

- **Status:** accepted
- **Date signed off:** 2026-12-22, as a whole; first signed off 2026-12-04
- **Signed off by:** the maintainer. The entry as a whole, without the transcript detector, signed 2026-12-22, his choice, verbatim, "Re-lock and sign (Recommended)". His choices of 2026-12-04, verbatim: "Accept it for now (Recommended)", "Trim my gh login (Recommended)" and "Remove login before unattended (Recommended)" (the Frame's `ED-13`). Not chosen: "Refusing gh in the hook".
- **Rating:** medium/high — above the bar
- **Actor:** ACTOR-1, misdriven, and ACTOR-3 through it
- **DFD element:** EE-1
- **STRIDE category:** S
- **Architecture session:** `docs/intent/lead-session-gh-token-frame.md`, `## Accepted and deferred risks`, `RISK-D`
- **Rationale:** The Frame's `KG-1` slice 1, its `ED-16` additions included. When the `SessionStart` hook route (the Frame's `FD-6`) stops applying to a Bash command in a session that writes a transcript, `gh` resolves to the real binary and runs on his keyring login, with no shim and no record line. Likelihood is medium, as he signed it on the Frame's `ED-12`. Impact is high because the login holds `admin:org`, `delete_repo`, `gist`, `repo` and `workflow` [inherited: the lead's `gh auth status`, 2026-12-04], and the signed bar's high-impact row names "organization admin" and "write to code others build". It supersedes slice 1's medium/medium signature of 2026-12-04, which the Frame keeps with the reason. His signatures of 2026-12-04 and 2026-12-15, and his re-lock of 2026-12-22 on the detector limits, were all given with the transcript check in the design; the second re-lock of 2026-12-22 signs the entry again as a whole, without it. Layer given up, in its windows, his choice, 2026-12-15, verbatim, "Name it in R-0004 (Recommended)", re-signed 2026-12-15, both windows included, his choice, verbatim, "Re-sign (Recommended)" [inherited from the lead: as given at the re-lock gate]; not chosen: "First window only": fail-closed delivery of the shim (the hook that puts the shim directory on `PATH`) and runtime detection of a fall-through, both from the hook entry's deployment to his login's removal, and again from any later login of his until the Frame's `FD-11` item 7 is met again. Until the Frame's review round 3 this read "for one window" and "from the hook entry's deployment to his login's removal only"; it lost because a later login re-opens the window. Whether P-SecurityLayered's fail-closed clause reaches a delivery route stays open, filed as task #5063 in the maintainer's tracker.
- **Trigger (deferred only):** not applicable. Ending event: he removes his `gh` login from the keyring, at his terminal, before the first run with nobody present; from then a fall-through fails for want of a login, as the Frame's `FD-11` item 7 measured reading shows in each run's session. Until the Frame's review round 3 this read "from then a fall-through refuses for want of a login", which rested on a measurement of a different configuration (a missing config directory). The Frame's `FD-11` item 7 gates that run on the removal being recorded, dated before it. Amended 2026-12-15: the removal is a plain `gh auth logout`, which revokes the token at GitHub and removes it locally, his choice, verbatim, "Revoke (Recommended)"; `--no-revoke` never as the revoking step, used only for the local clean-up in the Frame's `FD-11` item 7 branch (a), after the token is revoked at GitHub; item 7 also requires a measured reading, as the first step of every run with nobody present, that the real `gh` fails for want of a login (lead decision; until the Frame's review round 3 this read "a measured reading in the run's own session"). A later login is his own separate act; a run's first-step reading or the Frame's `MC-1` finds it, and the lead session that took the reading reports it to him. It re-opens this risk's window, which this entry covers, and no run with nobody present starts until the Frame's `FD-11` item 7 is met again; his choice, verbatim, "No re-login (Recommended)". Until the Frame's review round 3 this read "the Frame's `MC-1` flags it, and this acceptance then applies again". This ending event and the re-opened window were re-signed 2026-12-15, his choice, verbatim, "Re-sign (Recommended)" [inherited from the lead: as given at the re-lock gate].
- **Compensating controls (if any):** no signal within the hour. The transcript detector that carried this line, with its signed detector limits, was taken out of this delivery by the maintainer's ruling of 2026-12-22 (the Frame's `FD-6`, Rejected), so a `gh` call that falls through goes unreported. A `gh` call on a token the session supplied itself (the Frame's `RR-4`, `RR-7`) is also unreported.
  - **Window one, from the hook entry's deployment to his login's removal:** medium/high, above the bar. `MC-1` runs in it, but does not report a fall-through or the login; nothing in it reports a call that bypasses the shim. The removal, the ending event above, is what bounds it. Context: before the deployment every agent `gh` call already runs on his login, so this window is no worse than today's state.
  - **Window two, from any later login of his until the Frame's `FD-11` item 7 is met again:** medium/high, above the bar. The returned login, not the calls made on it, is noticed by the next unattended run's first-step reading or by the Frame's `MC-1` (parked, human-noticed, monthly), whichever comes first; no such run starts once a reading finds it. It can stand for a month or more when no such run starts, and both readings are lead-held prose: no mechanism makes either happen. A login of his found by either, whichever finds it, is the trigger to reconsider the detector.
  - **Ratings:** confirmed by Warden, 2026-12-22. After the removal, with no later login of his: medium/low, below the bar.
  - **Worst-case reduction:** trimming his `gh` login (dropping `admin:org`, `delete_repo` and `gist`) is superseded by the removal unless he wants it earlier; `repo` and `workflow` would stay, so the rating would not change.
- **Review date:** not stated in the Frame

## R-0005: Code planted under the maintainer's user reaches the helper's secrets

- **Status:** accepted
- **Date signed off:** 2026-12-24
- **Signed off by:** the maintainer. His choice, verbatim: "1", the option put as "Accept both as above-the-bar risks (recommended)." The answer covers this entry and `R-0006`. Not chosen: "Build protection first", a separate user account or sandbox for agents, which would hold up the live run [inherited from the lead].
- **Rating:** medium/high — above the bar
- **Actor:** ACTOR-1, and ACTOR-3 through it; ACTOR-2 as a reader of the transcript
- **DFD element:** P-1, P-2, DS-7
- **STRIDE category:** I
- **Architecture session:** `docs/intent/lead-session-gh-token-frame.md`, `## Accepted and deferred risks`, `RISK-E`
- **Rationale:** Code planted on purpose in the environment of the shim or the wrapper (an exported shell function, or a program placed earlier on `PATH`), named for a command either script runs, can read the landing token or the service-account token and put it in the session transcript [measured by Warden, 2026-12-24, on stand-in scripts with made-up secrets, not on the shim or the wrapper]. Likelihood is medium because it needs an adversary and the route is open today. Impact is high because it has the reach of the Frame's `RR-6`, and the service-account token does not expire after an hour. The same actor can already run `security` and print the same token into the same transcript (the Frame's `RR-6` and `RR-7`, accepted as `R-0002`), so no proposed control would stop anyone.
- **Trigger (deferred only):** not applicable. Ending event: agent sandboxing, as for `R-0001`.
- **Compensating controls (if any):** none
- **Review date:** not stated in the Frame

## R-0006: A session names the binary that holds the one-hour token

- **Status:** accepted
- **Date signed off:** 2026-12-24
- **Signed off by:** the maintainer. His choice, verbatim: "1", the option put as "Accept both as above-the-bar risks (recommended)." The answer covers this entry and `R-0005`, which records what was not chosen.
- **Rating:** medium/high — above the bar
- **Actor:** ACTOR-1, and ACTOR-3 through it
- **DFD element:** P-1
- **STRIDE category:** E
- **Architecture session:** `docs/intent/lead-session-gh-token-frame.md`, `## Accepted and deferred risks`, `RISK-F`
- **Rationale:** The Frame's `KG-9`, which he signed 2026-11-11 as a known gap at low/high; this entry replaces that signature. The real `gh` path is a standing environment input of the deployed shim, so a session that can only run `gh` can name a binary that then holds the narrowed token and can copy it out for its hour. Likelihood is medium because it needs an adversary and the route is open from the hook entry's placement. Impact is high because a landing token can write to code others build. Any process of this user can already ask for the same token directly (the Frame's `RR-7`, accepted as `R-0002`).
- **Trigger (deferred only):** not applicable. Ending event: agent sandboxing, as for `R-0001`.
- **Compensating controls (if any):** none
- **Review date:** not stated in the Frame

## R-0007: A landing token stored on disk for reuse

- **Status:** accepted
- **Date signed off:** 2026-12-28
- **Signed off by:** the maintainer. His answer, verbatim: "accept", to "Do you accept the stored-token risk as worded above?" The wording, shown to him in full with the rating: "Each repository in use keeps a token that can change that repository in a private file on my Mac, live for up to an hour. Anything running as me can read it, or swap it for another token, which may reach further than that repository, that other sessions in that repository then use for up to 50 minutes, recorded as a normal call. An agent can also print it into a transcript, or be talked into posting it in public, and whoever reads it can use it until it expires. Anything running as me could already ask for the same token, and read git's more powerful one." Not chosen: going back to a mint per call, with a larger 1Password plan (the Frame's `ED-18`(b)).
- **Rating:** medium/high — above the bar; confirmed by Warden, 2026-12-28
- **Actor:** ACTOR-1, and ACTOR-3 through it; ACTOR-2 as a reader of the transcript, the public post or a copy
- **DFD element:** DS-15, DF-33
- **STRIDE category:** I and T
- **Architecture session:** `docs/intent/lead-session-gh-token-frame.md`, `## Accepted and deferred risks`, `RISK-G`
- **Rationale:** The shim keeps the landing token it minted in one file per repository and reuses it for 50 minutes (the Frame's `FD-8`), because a mint per call projected above the 1Password daily limit (`DEF-1`, `R-0003`). Likelihood is medium because it needs an adversary or a specific mistake, and the route is open once the shim that does this is placed. Impact is high because a landing token can write to code others build. For ACTOR-1 it adds nothing: the same process can ask for the same token (`RR-7`) and read git's full-grant one from sigil's cache (`RR-5`), both accepted as `R-0002`. For ACTOR-2 it is one more place a copy can come from.
- **Trigger (deferred only):** not applicable. Ending event: agent sandboxing, as for `R-0001`.
- **Compensating controls (if any):** one owner-only file per repository, five permissions on one repository, one hour of life; a file is used only when it names the session's repository and is under 50 minutes old (the Frame's `FD-2`, `FD-8`)
- **Review date:** not stated in the Frame
