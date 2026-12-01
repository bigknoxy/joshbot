# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

### Fixed
- **A count in a reply is a count the machine made (#532).** A reply listed the Proxmox containers and said "20 total, 14 running" over nineteen rows: the model had counted the rows of `pct list` by eye, and the arithmetic was wrong. The system prompt now says that a count must match the rows on the page, that every row in a list belongs in the total claimed, and that a total nobody can account for is no total -- say how many rows you are showing instead. The bundled Proxmox skill documents a command that counts the list it is given: it finds the status column itself, so it works for `pct list`, for `qm list`, and for any other table that has one, and it fails rather than report a total of zero when the list command printed nothing. The model quotes numbers the machine counted rather than counting rows itself. A test runs the documented command against the tables `pct list` and `qm list` really print.
- **The container image CI builds is now the image a fresh build produces (#539).** The runtime stage installs its packages by name, and BuildKit keys that layer on the command rather than on what the alpine repository holds today, so the build cache served it with the packages it had when the layer was first built. The published v1.73.0 image therefore carried libssl3 3.5.9-r1 and CVE-2026-124709, while a build by hand fetched 3.5.10-r0 and scanned clean. Every workflow that builds the image now leaves the runtime stage out of the cache, and a test fails if one of them stops doing so.
- **The image upgrades the packages the base image ships (#539).** `apk add` leaves an already-installed package alone, so a package the pinned base image carries stays at the base's version however fresh the build is -- which is how zlib, libssl3 and libcrypto3 each outlived a base bump (#495) and how busybox outlived one more (CVE-2026-140044). The runtime stage now upgrades every installed package to the version the alpine repository has today, and a test fails if that upgrade goes away.

### Documentation
- **The binary's size is quoted as the size the reader downloads (#533).** The README, the Nix flake and the parity doc said 19MB and 22MB; the published linux-amd64 asset is 16MB. The Homebrew formula and the Nix flake now pin the hashes of the artifacts v1.73.0 actually published.

## [1.73.0] - 2026-11-30

### Added
- **Every gateway channel renders the reply for the place it will be read (#530).** A Markdown table sent over Telegram now arrives as something a phone can read -- a fixed-width block when the table is narrow enough, one labelled bullet per row when it is wider -- instead of rows of pipes. Discord sends a structured answer as an embed and a plain one as a message. The CLI is unchanged: a terminal reads Markdown as it should.

### Fixed
- **The model is told which channel it is replying on (#530).** A reply written for a phone is no longer written as if for a terminal, and long prose is wrapped to a width a phone can show.
- **A reply that is too long for one Telegram message is split after it is rendered, not before (#530).** Turning a table into readable rows makes the text longer, so a reply that fits as Markdown could still be rejected by Telegram whole -- and the reader would get nothing. The split is now made on the text that goes on the wire, and a table that has to be split repeats its header, so the values in the later messages stay attributable to their columns.
- **A structured Discord answer that is longer than one message still arrives as an embed (#530).** The embed limits are larger than the message limit, and the embed only exists when the whole reply fits inside them, so the message limit was no reason to send it as a wall of text.
- **A split Telegram reply keeps its table's header row on both split routes.** The non-streaming `Send` path split the rendered text and never repeated the header, so the values in the later messages were not attributable to their columns. The cut is now made on the canonical Markdown and each part is rendered afterwards.
- **A table split by Telegram is joined to its header without a blank line.** The remainder of a cut begins with the newline the cut was made at; joining the header to it with another newline made the rows a block of their own, and a block without a header is not a table, so the rows arrived as the pipes the model wrote.
- **A Discord heading that does not fit the embed title limit makes no embed.** The title was truncated, so a reader saw a heading that stopped mid-word while every other limit made the whole embed nil.
- **A table with a header and no rows is rendered instead of being left as pipes**, and a table written without the outer pipes (`Name | Status` over `--- | ---`) is recognised as a table.
- **A row with more cells than its header keeps the extra cells** instead of losing them, and an indented code block is left alone rather than rewrapped.
- **A plain Telegram send arrives byte for byte.** The renderer is for the agent's replies; a caller that asked for no parse mode is sending text it built itself.
- **A Discord answer with a heading inside a code fence is a message, not an empty embed.** The rule that decides "is this reply structured?" was a second, fence-blind copy of the heading rule, and the two disagreed.
- **A long Discord section is still an embed.** Whether a structured answer arrived as an embed or as a wall of text depended on the heading depth the model happened to choose, because a section body lands in a field and a field is a quarter of the size of the description. A section that does not fit is split across fields now.
- **A Discord table goes out in a code block**, the shape the code claimed it produced: Discord has no table syntax, and the rows used to arrive as bare pipes.
- **Discord prose is wrapped to a width a chat window can show**, the treatment Telegram already got.
- **A fixed-width Telegram table block is sized for a phone.** A block is rendered in a monospace font, so the prose width does not fit the bubble; a block that does not fit becomes a labelled list instead.
- **The lead-in and the table in a Discord embed are on separate lines** instead of glued into one.

## [1.72.0] - 2026-11-28

### Documentation
- **The README says how quiet the interactive TUI is, and how to turn the records back on (#510).** An interactive session runs at Warn; `--verbose`, `--debug` or `--log-level info` brings the logger's records back, and a level in the config file or in `JOSHBOT_LOG_LEVEL` is honoured too.

### Security
- **Every action the workflows run is pinned to a commit SHA, and the base images are pinned by digest (#516).** The repository pinned some actions by SHA and left the rest on a moving version tag — twelve `actions/checkout@v7`, eight `actions/setup-go@v7`, and eleven more — so what the CI actually ran was whatever the tag pointed at that day. All 45 references are now pinned, one SHA per action across all workflows, with the version in a trailing comment; the `Dockerfile`'s `alpine:3.24` and its `golang:1.26-alpine` builder are pinned by digest. Bumping a digest is a deliberate act, and a new base image is a new set of packages to review — the same review the apk `--upgrade` line in the runtime stage exists for. The three CodeQL `go/path-injection` alerts on `internal/session/manager.go` were reviewed and dismissed at the sink: the session id is validated by `ValidateSessionID` (no null byte, no path separator, no `..`) before it can reach a path, and the API narrows it further, but CodeQL does not recognise a hand-written validator as a sanitizer.
- **Each workflow job asks for the token scope it needs, and no more (#518).** Every workflow declared its scopes at the top level, so every job inherited them: the CI workflow's `contents: write` reached the jobs that only read the code, and the release workflow's `contents: write`, `packages: write`, `attestations: write` and `id-token: write` reached the jobs that only build binaries — two of those scopes had no step that used them at all. The top level is now `contents: read`, and the job that creates the release, the job that pushes the site and the job that pushes the image ask for what they need by name.
- **The session id validator is now fuzzed (#522).** The session id is `channel:senderID`, and the sender part comes from an external system, so it is attacker-influenced; every path in the session package is built from it after `ValidateSessionID` has vetted it. That check is what the three CodeQL `go/path-injection` alerts on the package rest on, and a hand-written validator is exactly the kind of something a future change can quietly weaken. A reviewer reading the validator can see the rule; a fuzzer tries to break it. The target asserts that every id the validator accepts produces paths inside the sessions directory, and that the id survives a round trip through the file name. It runs for thirty seconds on every pull request and for two minutes in the weekly security run. Proof that it works: with the validator's path-separator rule removed, it fails immediately on its own seed corpus.
- **A keyless OpenAI-compatible endpoint can be used (#520).** The generic provider arm gated on a credential, so a provider configured with an `api_base` and no key — a local proxy, a gateway that authenticates further upstream, a service with a per-IP allowance — was skipped entirely, and the skip was silent: joshbot started with whatever provider it had registered and answered the first turn from that one, so the operator's endpoint was never dialled even once. A custom endpoint may now be registered without a key, as long as it names the endpoint; the hosted providers keep the credential requirement, because without a key they answer 401 and mask the real problem. The diagnostic follows the same distinction: a keyless `custom` entry with no `api_base` is reported as missing the address rather than a credential the operator may not need. Found by dogfooding a keyless endpoint.
- **The changelog guard now fails on a merge conflict marker, and one that had reached main is gone (#518).** A conflict resolved by hand in #494 left a lone `=======` line in the middle of the 1.72.0 section, and nothing in CI could see it: gofmt reads only Go, actionlint only the workflows, and the release-history checks only the headings. A Markdown file has no parser in the pipeline, so the guard looks for the marker itself — `relguard` now rejects a changelog carrying one, in the pull-request check and in the tag-time gate alike.
- **The Discord channel's WebSocket dependency no longer uses a weak PRNG for the mask key (#508).** `govulncheck` fails with GO-2026-6278: `github.com/gorilla/websocket v1.5.3` derives the WebSocket mask key from a cryptographically weak source. There is no tagged v1.5.4, so the indirect dependency (through `discordgo`) moves to the fixed commit `v1.5.4-0.20240701034025-d67f41855da4`. `govulncheck ./...` is clean.

### Fixed
- **A provider is no longer asked for another provider's model id (#513).** On a fresh install whose only credential is an NVIDIA key in the environment, joshbot registered nvidia and no openrouter while `agents.defaults.model` still held the global default `openrouter/free` — so NVIDIA was asked for a model it does not serve and answered `404 page not found`, and the error told the user to check a model name that was never wrong. A provider now answers with its own model: its configured one, else the global one when that model id belongs to it (it is that provider's registered default, or it carries the provider's name), else its own registry default. The same shape bit a *fallback*, which inherited the primary's model id; it does not any more. Verified by a fresh install (`rm -rf ~/.joshbot`, then `joshbot agent -m "..."`) answering for the first time.
- **The interactive TUI no longer staircases its output (#503).** The line editor put the terminal into raw mode with `term.MakeRaw`, which clears `OPOST` — and `OPOST` is what makes the kernel translate a written `\n` into `\r\n`. With it off, every line of a multi-line reply started at the column the previous line ended, so `/status` and any multi-paragraph answer arrived as a staircase. Raw mode now keeps `OPOST|ONLCR`: the input is raw, the output still translates newlines, and every writer (the agent's reply, the logger, the spinner) gets the behaviour it expects. The ioctl request differs per platform (`TCGETS` on Linux, `TIOCGETA` on the BSDs), so the termios work sits in per-platform files, as `x/term` does. Found by dogfooding a live session — the unit tests never enter raw mode, so CI could not have seen it.
- **The skills loader no longer races the background skill write (#497).** After a turn, the after-ReAct detector creates the skill the turn produced and invalidates the loader's cache on a background goroutine; the next turn's pending-skills notice and system prompt read that same cache on the turn's goroutine, and neither side took a lock — the race detector caught the concurrent map access in CI, and in the gateway it is a crash waiting for the right turn boundary. The loader's cache is now guarded by one mutex; `Discover` keeps its body in an unexported `discoverLocked` so the check-and-load callers (`Untrusted`, `GetSkill`, `LoadSummary`, `List`) load under a single acquisition. A test hammers `Create` and the readers from 80 goroutines: 73 DATA RACE reports without the lock, none with it.
- **The image scan is green again: Alpine's OpenSSL packages are named in the apk upgrade, the way zlib was (#495).** The Security workflow's `trivy-image` job went red on `main` with no image-related change anywhere: five OpenSSL CVEs (CVE-2026-95692 and friends) had been published to the Alpine security database, all fixed in `libssl3`/`libcrypto3` `3.5.9-r1`, and the runtime image still shipped the base's `3.5.9-r0` — because `apk add --upgrade` upgrades only the packages it names, and these arrive as dependencies of the base image. The same trap #450 closed for zlib, closed the same way: the packages are named in the upgrade line, so a build installs the mirror's current version instead of the base's. The rebuilt image scans clean at MEDIUM and above, not just at the job's HIGH/CRITICAL gate.
- **The spend ceiling is now atomic, its save no longer serialises the agent, and a stopped turn is no longer silent (#457).** Three defects in the ceiling that #436 introduced. **It was not atomic**: the ceiling was checked before each LLM call, but the cost was only recorded after the call returned, so a burst of concurrent turns could each pass a check that none of them had paid for — a $1.00 ceiling could be overshot by every turn in the burst before the first one's cost landed. A call is now admitted against a **reservation**: the worst-case cost of the call (its prompt estimated with a 2× margin, plus the request's completion bound, at the model's rate) is held under the same lock that checks the ceiling, and the hold is settled by the call's actual cost on success or given back on failure. A test holds 50 concurrent calls against a $1.00 ceiling and asserts exactly 4 are admitted; with the hold removed it fails at 50 admitted and $12.50 recorded. **The save held the accounting lock across the disk write**: every turn paid for the slowest fsync on the machine, and two concurrent saves could publish the older snapshot last. The state mutex is no longer held across the write (a second mutex serialises the writes themselves), and a test holds a write open to prove the accounting lock is free while it runs. **A stopped turn was silent to anyone not reading the reply**: an automated turn — a cron job, a heartbeat — has nobody to read the budget reply, so the ceiling halted scheduled work without a trace. The stop is now recorded as a `spend_ceiling` incident, and the reply names what was left of the ceiling and what the refused call could have cost.

### Added
- **The `glob` tool understands `**` (#486).** Every model reaches for `**/name` — it is the pattern every model has seen in every other tool it has used — and `filepath.Glob` has no `**` semantics: it read `**/name` as a literal two-star name, matched nothing, and the tool reported an empty list. A silent no-match is the worst failure mode a search tool has: the model cannot tell "no such file" from "a pattern I do not understand", so it answers by searching the whole filesystem instead. That is what happened live during the spill dogfood turn — the model globbed `**/*`, got an empty list, and spent 13m45s hunting for the file with `find /` before it answered. A `**` segment now matches any depth: `**/name` finds the name in the root and at any depth, `**` finds every entry under the root, and `a/**/b` finds `b` under `a` at any depth. The walk stays inside the workspace — it reads every directory through the same containment helper as the other file operations, and it does not descend into symlinked directories — and a pattern without a `**` segment is unchanged, down to the text it prints. A recursive walk can reach a whole workspace, so it returns at most 100 paths and says when the list is partial.

### Added
- **`joshbot demo` (#489).** A real agent turn — the real loop, the real tools — against a scripted model: no API key, no network, no account. The demo is also a self-test: it verifies the file its transcript claims to write actually landed, and refuses to print a canned answer over a failed tool call. The default workspace is a temporary directory it cleans up; `--workspace` pins one.
- **A README demo GIF**, generated from the real `joshbot demo` output by `scripts/render-demo-gif.py`, so the picture cannot drift from what the command prints.
- **Homebrew** (`brew install bigknoxy/joshbot/joshbot`) and **Nix** (`nix run github:bigknoxy/joshbot`) packaging. The formula builds from source; the flake maps your platform to the released binary from the latest GitHub release. Both live alongside the existing curl-to-running install.
- **The channel questions are asked on a plain first start (#461).** Most installs are for Telegram, so the first thing a new user ran walked them through provider setup and then left them with a bot that answers nobody: the channel they came from was the one thing still unconfigured, and nothing said so. The Telegram and Discord questions are now part of the normal flow — "no, skip for now" is still a normal answer and not an error, and the provider setup that came before it is untouched either way. `--configure-channels` still means exactly what it always meant; `--no-channels` is the new way to skip the questions. A channel that is already configured is not offered again, while the other channel stays reachable, so adding a second one is still one answer away.

### Added
- **The two session-lock tests no longer measure the disk instead of the lock (#447).** `TestResetCommandIsNotBlockedByAHeldSessionLock` gave the turn one second to come back and `TestResumeDoesNotDeadlockAgainstItsOwnSessionLock` gave it fifteen, while the session write they both go through fsyncs. On a loaded disk an fsync takes seconds, so a slow machine was reported as a stuck reset — and the reset test failed on most CI runs, reddening the `test` check on every pull request. The deadlines are now longer than the slowest plausible fsync, so the tests can only fail on the property they are about: a reset that is genuinely queued behind the held lock, or a resume that genuinely deadlocks.
- **The tuning test no longer measures the disk instead of the tuner's stop (#476).** `TestTunerStartEvaluatesOnATickAndStopBlocksUntilExited` gave the background evaluation two seconds to write its overlay file, and that write fsyncs — on a loaded CI disk an fsync takes seconds, so a slow machine was reported as a stuck tuner. The test now holds the evaluation open at the tuner's clock hook and watches the order of the events themselves: the evaluation is released, the evaluation finishes, and only then does the stop return. A stop that returned before the evaluator had exited fails the test, and the waits around the disk are long enough now that only a genuinely stuck tuner can trip them.
- **An oversized tool result is now spilled to a file the model can read, instead of being cut to a fragment (#431).** The spill mechanism existed, but it never fired in a real run, for two independent reasons. The configuration lived on the registry and was read from the tool execution context, which nothing ever attached it to — so every lookup found an empty threshold and spilled nothing. And the built-in tools truncated their own output first, at 8000 characters for a file read and 4000 for a command, both below the spill threshold — so the registry never saw anything to spill. The registry now attaches its spill configuration and its workspace to every tool's context, and the tools keep the whole result when a spill is waiting for it. The shell tool also stopped running commands on a fresh `context.Background()`, which dropped the caller's cancellation and the spill configuration both. A result over the threshold now becomes a `spill_<handle> (N bytes) at <absolute path>` that the model can follow with the `read_file` tool it already has, and the spilled file is owner-only (`0600` inside a `0700` directory) because raw tool output can carry credentials the tool printed.
- **The pending-skills notice now reaches the user in a streaming conversation (#482).** The notice that names the workspace skills waiting for approval was carried only in the reply the agent returns, and a streaming conversation prints the text that came through the stream sink — not that reply — so the notice was never seen by anyone. It was in the reply all along: the live TTY showed a response of 390 characters with the notice in it and 222 characters on the screen. The notice now goes through the stream sink with the answer, and a consumer that prints both the sink and the reply does not see it twice.
- **The system prompt now carries only the memory and the skills that bear on the question (#438).** `BuildSmartPrompt` existed but nothing called it, and what it did was the same as `BuildPrompt` with a shorter sentence about the user's name — so a long-term memory of a hundred facts was put in front of the model in full for every message, and the facts that did not bear on the question were the ones crowding it out. The agent now builds the prompt for the message it is answering: the memory facts that share a word with it are kept, the most recent five are always kept (recency is relevance the query cannot express), the operator's own prose is kept untouched, and a skill is dropped only when another skill matches the query — a skill the model cannot see is a skill it cannot use. Everything else in the prompt, including the cached static part, is unchanged.
- **A turn the provider refused for being too long is now compacted and run again (#432).** Until now a context-length error ended the turn: the user got a provider error they could do nothing with, even when the conversation was long enough to be summarized down to fit. The turn is now compacted and retried once, and the answer of that second attempt is the answer. Three details make it safe rather than merely different: the compaction is forced (the provider's real limit is below what our estimate said, so waiting for the estimate to cross the threshold would mean the turn is never compacted), the cheap tool-output trimming is skipped on that path (its verdict is calibrated against the very estimate that was just contradicted), and the retry is rebuilt from the same system prompt — conversation summary and personality included — so it asks the same question rather than a smaller one. The retry is bounded to one attempt; a conversation that is still too long after a compaction is reported plainly, with `/new` as the way out, instead of being retried forever.
- **The interactive CLI can now continue a session it was told to (#464).** `joshbot sessions list` showed every stored conversation, but the interactive CLI always talked in `cli:cli_user`, so a user with three conversations had three ids and no way back to any of them. `joshbot sessions switch <id>` records the session the CLI should continue and `joshbot sessions resume` picks the most recent one without the user having to know an id; both also accept the number of a session in `joshbot sessions list`, so the id never has to be typed. The choice is a file, so it outlives the command that made it, and the next `joshbot agent` opens that conversation — the recap at start-up comes from it too, so it is clear which conversation you are in. `joshbot sessions current` shows the choice and `--reset` puts the default `cli:cli_user` back. The existing `--resume` and `--continue` behaviour for a single non-interactive run is unchanged.
- **Discord can be set up with a wizard, like Telegram (#462).** Discord is the other channel joshbot ships, and it had no wizard at all: setting it up meant hand-authoring JSON in `~/.joshbot/config.json` or exporting double-underscore environment variables. The new wizard asks for the bot token, checks it with a real request to Discord, asks who may talk to the bot, and writes the same fields the hand-authored path writes — there is no second configuration format. The token is read without echo, like every other secret joshbot takes. A token Discord rejects is reported as rejected; a token that could not be checked — Discord's rate limiter, a network failure — is reported as *unverified*, because telling the operator their token is broken when it is fine sends them hunting for a typo that is not there. The wizard also says what the Telegram one cannot: the Discord channel is deny-by-default, so an empty allowed-users list rejects everyone, including the operator.

### Added
- **Pending skills are now visible to the user who has to approve them (#465).** A workspace skill is withheld from the model entirely until it is trusted, so the user who added it had no way to learn that it was waiting — and on Telegram, where they never run a command, the skill simply never appeared. The agent now names the skills that are waiting, in the channel the user is talking in, and says what to do about it (`joshbot skills list`, then `joshbot skills trust <name>`). What is remembered is the set of names already shown, not a flag: the notice appears once rather than on every message, a skill added later is still announced, and the notice disappears once the skills are trusted or removed. Skill names come from the skill's own frontmatter, so they are stripped of control characters and bounded in length before they are shown.
- **`joshbot mcp add` adds an MCP server without hand-editing JSON (#466).** The very first step of using MCP was the one step the CLI did not offer: `joshbot mcp` could review and approve a server, but not add one. The new subcommand writes the same fields the hand-authored path writes — `command`, `args`, `env`, `enabled` — into the same configuration, so there is no second, divergent format. The server is **configured, not approved**: its tools are not offered to the model until `joshbot mcp trust <name>` says so, and adding one here is not a way around that gate. An invalid server is refused with the reason rather than written and left to fail at start-up: the name may not be empty, contain a path separator or carry control characters (it is a config key and part of the server's identity in the trust store), and an environment entry must be `KEY=VALUE` with a name that is a name. A configuration with no MCP section yet — the first-run case — is handled rather than panicking on the nil map. Flags come before the name (`joshbot mcp add --env KEY=VALUE <name> <command>`); `--arg` passes a server argument that begins with a dash, and `--disabled` adds the server without enabling it.
- **Dream Stage 2 no longer destroys its own input, and two passes can no longer run at once (#437).** The consolidation pass read the raw dream records, persisted the insights, **cleared the raw log**, and only then promoted the insights into facts in `MEMORY.md`. The order was backwards: the raw log is the input to the promotion, and the promotion is the part that can fail. A failed promotion left the insights in the consolidated log - which is only ever read, so nothing promotes them a second time - and the raw records they came from were already gone. The facts were lost for good, while the run reported success. The raw log is now trimmed only after the facts have landed, and a failed promotion leaves it intact for the next pass. A pass is also serialised now: the background ticker and `joshbot memory consolidate` could both run one, read the same records and write the same insights twice - four concurrent passes produced twelve insights where one produced three. `joshbot memory consolidate` now runs the same pass as the ticker, so the facts reach `MEMORY.md` instead of stopping at the consolidated log. And a Dream full mode with no Dream subsystem behind it now says so in the log instead of quietly doing nothing.

### Added
- **Token usage and cost are aggregated and persisted, with an optional spend ceiling (#436).**
  Every main-loop LLM call records its token usage onto `~/.joshbot/usage.json` (owner-only,
  atomically rewritten), keyed process-lifetime, per answering model and per session; totals
  survive a restart. `joshbot status` reports tokens, calls and estimated spend (lifetime, per
  model, recent sessions) and the in-chat `/status` shows the same for its session and the
  process lifetime. Cost is estimated from a small documented pricing table
  (`internal/usage/pricing.go` — list prices per 1M tokens, dated, never scraped at runtime);
  a model not in the table reports usage with a **unknown** cost — `cost_usd` stays `null` in
  the JSON output and the status output counts the unpriced calls openly — so joshbot never
  prints a fabricated cost. `agents.defaults.spend_ceiling_usd` (default 0 = off) halts every
  further turn before its next LLM call once recorded lifetime spend reaches it, with the in
  chat reply carrying the spend, the ceiling and the config key; unpriced models contribute
  tokens but no cost, and the check runs before the request, so only the call that tripped the
  ceiling can overshoot it.
- **A mechanism to spill a large tool result to a file instead of destroying it (#430).** `truncateSummary` keeps 80 head + 80 tail characters with no reference to the rest, MCP results are cut at 4000 chars, and web bodies at 2 MiB — so the model answers confidently from a fragment. A new `tools.SpillSink`, carried on the tool execution context, lets a result above a configured threshold be written to disk and replaced by a short handle. `Registry.ExecuteWithContext` is the single choke point every tool result passes through, so one mechanism covers all of them. **The threshold is unset by default, so nothing changes at runtime** — this change adds the mechanism only; turning it on is a separate one. The returned handle names the file, its absolute path and how many bytes were spilled, so the model can read the content back with the `read_file` and `grep` tools it already has. Spilled files are written owner-only (`0600` inside a `0700` directory) because raw tool output can carry credentials the tool printed. With no explicit directory, spills land under `<workspace>/.joshbot/spill`, where the existing file tools can reach them without a separate allowance. A failed write is not the tool's failure — the tool ran and produced a result — so the original output survives rather than being replaced by a handle that points nowhere.
- **Stable machine error codes on tool failures (#433).** `ToolResult.Error` errors from `internal/tools` can now carry a `ToolErrorCode` — `deny`, `approval_timeout`, `timeout`, `not_found` — read with `tools.ErrorCode(err)` through any `%w` wrapping. The codes cover the shell deny list and allowlist, the approval gates (an expired prompt is `approval_timeout`; a cancelled one is `deny`), the shell command deadline, missing filesystem paths and working directories, and unknown tool names in the registry. The human-readable text is byte-for-byte unchanged; unclassified failures read as an empty code. Documented in `docs/TOOLS.md`.
- **`/status` on Telegram gets `[🔃 Refresh]` and `[📌 Pin]` buttons (#318).** Refresh re-runs `/status` for the presser's session and edits the message in place; Pin pins it silently, after which only Refresh is offered — the keyboard itself remembers the pin, so the press path reads and writes no store. `/status` now carries an `As of: HH:MM <zone>` line on every channel, so a pinned or left-on-screen snapshot never passes for a live view. A refresh that fails keeps the last good text, prefixed "⚠️ Outdated — refresh failed", rather than replacing it with an error; a pin the bot lacks permission for says so. The message is never auto-updated: every edit spends the per-chat budget, so refresh is manual by design.
- **`/heartbeat` lists `HEARTBEAT.md`, and on Telegram each task is a toggle button (#317).** The command shows open/done counts and every task on every channel. On Telegram a bare `/heartbeat` adds a one-column keyboard (☐ open, ✅ done; the first 30 tasks), and a tap flips that box in the file and redraws the list in place. Checking a task off dismisses it; re-opening a done task makes it run at the next heartbeat check — including a task this process already ran, which the service now forgets so the tick does not silently check it back off. Each button names its line, a digest of the task text and the state it showed, so a tap from a list drawn before the file changed — including a task the heartbeat ran and checked off in the meantime, and the second tap of a double tap — is refused and the current list is shown. A long list is cut to fit one Telegram message ("…and N more in HEARTBEAT.md") so each toggle's in-place edit always fits. Toggles go through the heartbeat service's single checkbox regex (which now also recognises done `[x]` lines) and its new file lock, shared with the tick's check-off, so a toggle landing mid-tick is not overwritten.

### Fixed
- **The NVIDIA default model was dead again, so a fresh install could not make its first LLM call (#443).** The default `deepseek-ai/deepseek-v4-flash-0731` now answers HTTP 410 Gone ("the model has reached its end of life"), exactly as its predecessor `moonshotai/kimi-k2-thinking` did — the same defect, the same symptom, the second time. It is now `nvidia/nemotron-3.5-lightning-30b-a3b`, verified live against `integrate.api.nvidia.com` on 2026-11-11 to answer `HTTP 200` **and** to return `tool_calls` for a function-calling request; a default that cannot call tools would break every agent turn, so tool-calling support is part of what "verified" means here. **Why the second rot went unnoticed:** the live eval that caught the first one reads the operator's own `~/.joshbot/config.json` and skips when there is none, so in a clean checkout it never exercises the *default* model, and no CI job ran it at all — the guard existed but was not wired to anything. The guard is now two parts: an offline test that refuses a confirmed-retired default (carrying both dead models, so a regression to either fails loudly instead of costing a user their first message), and a scheduled workflow (`.github/workflows/live-eval.yml`) that asks the live catalog whether the default exists, asks the model for a tool call, and runs the defaults-configured sandbox through a real first turn. The live leg is scheduled rather than per-commit because the free tier is rate-limited and an ordinary CI failure caused by someone else's quota is not a signal about the change under test.
- **The setup wizard no longer echoes your API keys and bot token (#441).** The provider API key prompt and the Telegram bot token prompt were read with `fmt.Scanln`, which echoes what you type — so a secret was visible on screen, and in anything recording the screen, while it was being entered. Both now read through a `readSecret` helper that turns echo off with `term.ReadPassword` when stdin is a terminal. The prompt stays visible: the user still sees `API key: ` and `Bot token: `, only the typed characters are hidden. When stdin is not a terminal — piped input, CI, a script — the helper falls back to a plain line read, so the wizard stays scriptable and the existing piped-input tests keep working. The config format is unchanged: the secret still ends up in the same field.
- **Volatile memory and skills no longer sit in the cached prompt prefix (#434).** The cached static prompt block contained `<memory>` and `<skills>`, which change during a session. The cache key included `MEMORY.md`'s mtime, so any memory write invalidated the entire prompt cache — the hit rate collapsed exactly when the agent was learning something — and volatile content sat in the cacheable prefix anyway, which is the one thing prompt caching is supposed to exclude. `<memory>` and `<skills>` now go into the runtime snapshot that `BuildPrompt` appends after the cached block, and `collectSourceFiles` no longer collects `MEMORY.md` or the `SKILL.md` files for the cache key. The prompt the model sees is unchanged in content and ordering — memory and skills still follow the identity files and still precede the user-name line; only the block boundary moves. `BuildSmartPrompt` moved the same way, so both prompt builders agree.
- **The configure wizard now validates credentials with a request that actually authenticates (#441).** It used to list models and call the result "validated" — but several providers answer `/models` to any `Authorization` header, so a typo'd key earned a checkmark and then a raw 401 on the first real message. The probe is now a single-token chat completion, which is the cheapest request that proves the key works. The distinct failure messages are kept: a 401 is still "invalid API key", and a 403 or a 5xx still reports the status code, because the operator's next action differs. A 429 now counts as valid — a rate limit is issued to an authenticated key, so the credential is good and only the quota is spent. Ollama is unchanged and still checked for reachability: it runs locally and has no API key, so there is no credential to authenticate, and the wizard says so rather than pretending a model listing authenticated anything. A provider with no known endpoint is still not validated by dialling somebody else's API.
- **The consolidator no longer destroys agent-curated `MEMORY.md` content (#428).** `ReconcileFacts` rebuilt `MEMORY.md` from the fact set alone — a title, then one section per category — so every line that was not a fact was discarded on the first successful consolidation, including the shipped template's own *"## Important Notes — critical reminders the agent must never forget"*. `MEMORY.md` is now **merged**, not rebuilt: a fact that is still live is updated where it stands, a fact evicted by the 100-fact cap is removed, and everything else — prose, HTML comments, headings you added, bullets you wrote by hand — is preserved byte for byte. Two distinctions carry it. A line is only *joshbot's* to rewrite when it carries a date and a confidence, the exact shape `FormatFactMarkdown` writes; `parseFacts` is permissive enough to read any `- ` bullet as a fact, so a hand-written `- Remember to call the dentist` would otherwise have been rewritten and evicted. And the fact cap counts facts only: the reconciler now reads existing facts with that strict parser, where before a user's bullet parsed as a fact with confidence 1.0, outranked everything the system had learned, and spent one of the hundred slots. `WriteFacts` is unchanged and is now documented as the destructive primitive it always was.
- **A fresh install had no OS-level containment for shell commands (#429).** `tools.shell_sandbox` defaulted to `"off"`, which left the deny list as the only boundary — and the deny list is a filter, not a boundary: it has to predict every dangerous shape an attacker might write, and the attacker only has to find one it did not. A default joshbot could therefore read the operator's whole home directory, SSH keys and cloud credentials included, while `restrict_to_workspace` was on and the docs described a hardened configuration that no default install actually had. The default is now **`"auto"`**: workspace confinement (Landlock on Linux, Seatbelt on macOS) wherever the OS can enforce it, and the allowlist-only boundary where it cannot. `"auto"` is a new value rather than a changed `"workspace"` because `"workspace"` is not portable — a hard `"workspace"` default is a startup error on Windows, which has neither backend, and on a Linux kernel older than 5.13 — and a default that cannot start on Windows is not a default. An explicit `"workspace"` keeps failing closed exactly as before, and an explicit `"off"` in `config.json` is respected and never overwritten. `tools.send_file_approval` now defaults to `"interactive"`: send_file is the outbound path, so it is where anything the agent read leaves the machine. A config that never mentioned either key gets the new defaults and is told so on upgrade; one that set them keeps its own values.
- **The Security workflow is green again — it had been failing on `main`, and on every PR, on three jobs (#449).** `govulncheck` reported *"12 vulnerabilities from the Go standard library"* because `go.mod` pinned `toolchain go1.26.6`, five patch releases behind; the toolchain is now **go1.26.11**, the latest released 1.26 patch, and the scan reports **0 vulnerabilities**. `trivy-fs` failed on `GO-2026-5932` — `golang.org/x/crypto/openpgp` is unmaintained and unsafe by design — because `golang.org/x/crypto` was pinned to v0.56.0, which still ships that package; v0.59.0 removed it, so the dependency is now at **v0.59.0** (with `x/term`, `x/text` and `x/sys` moving to the versions it requires). That finding was never a real vulnerability here: `go mod why golang.org/x/crypto/openpgp` reports that the main module does not need the package, and govulncheck independently classifies it as required-but-not-called — but trivy scans the module manifest and cannot tell the difference, so removing the package settles both tools without an ignore file. `trivy-image` failed on `CVE-2026-4738` in zlib, fixed in zlib `1.4-r0`; the runtime base moved from `alpine:3.21` to **`alpine:3.24`**, the current stable, and `apk add` now names `zlib` with `--upgrade` — the base image ships the zlib it was built with, and `apk add` leaves an already-installed package alone, so the CVE survived the base bump until zlib was named explicitly. The image now carries zlib `1.4-r0` and scans clean at *every* severity, not merely at the CI gate's `CRITICAL,HIGH`. Note that `go1.26.12` and later are not published toolchains: pinning one breaks every `go` command with *"toolchain not available"*.
- **In-place edits after a button tap keep their formatting.** The `/model` and `/personality` pickers, the `/status` panel and the `/heartbeat` board edited their message as plain text, so Markdown shown formatted on the first send (`**bold**`, `snake_case`) turned literal after a tap. They now edit through `editMarkdown`, which converts to HTML like `Send` and, on a `can't parse entities` refusal, re-sends the Markdown source as plain text.
- **An invalid `permission_tier` fails config load instead of silently falling back to defaults (#435).** `Validate` rejected a bad tier such as `"read-onlyy"`, but `Load` caught the failure, warned, and started on `Defaults()` — so the operator's intended restrictions vanished and an ungated shell was exactly what a typo had tried to prevent. A permission tier the operator chose and got wrong is now a fatal config error: `joshbot` refuses to start and the message names the invalid value and the valid ones (`read-only`, `workspace-write`, `full`). A tier that was never chosen still falls back to the default; only an explicitly chosen, invalid one is rejected.
- **The read-only permission tier now denies the shell entirely (#435).** read-only was documented as "No shell" but only implied `shell_approval: "always"`, so an interactive approver could approve a command and it would run — the tier's promise and its behaviour disagreed. It now also sets `shell_denied`, which the shell tool enforces before the allowlist, the deny list and the approval gate, so no command runs while read-only is in force. `permission status` reports `shell_denied`, and the help text and tests describe the same behaviour.

### Changed
- CI: CodeQL now runs from `.github/workflows/codeql.yml` (advanced setup) instead of
  GitHub's default setup, which skipped every Dependabot PR and left the required
  `Analyze (go)`/`Analyze (actions)` checks missing, so dependency bumps could only land
  by admin merge.
- Dependencies: `github.com/landlock-lsm/go-landlock` 0.10.0 → 0.10.1 (#408).
- **`joshbot permission set` no longer claims a tier is active in a running process (#435).** joshbot has no live config reload — the tools are built once at startup — so `permission set` rewrote config.json while a long-running agent or gateway kept the old sandbox, shell and send_file settings, and printed success as if the boundary were in force. The command now says the change was written to the config file and applies on the next start of `joshbot agent` or `joshbot gateway`, and that the running process is unchanged until it is restarted.

## [1.71.0] - 2026-09-12

### Added
- Bounded incident log (`internal/incidents`): turn failures that would
  otherwise leave only a generic message in the chat — a turn that hit its
  timeout budget (`turn_timeout`), an LLM call that failed in band
  (`llm_failure`) and a stream that died mid-answer (`stream_died`) — are
  recorded to `~/.joshbot/incidents.jsonl` (owner-only, redacted, capped in
  memory and pruned on demand). One WARN line accompanies each record, so an
  incident is greppable without bloating the log.
- `joshbot incidents list|summary|clear` inspects and administers the record.
  `joshbot status` gains an `Incidents:` line when any incident fired in the
  last 24h.
- Optional timeout self-heal (`agents.defaults.heal_timeouts: "bump"`, off by
  default): counts recent `turn_timeout` incidents and raises the effective
  turn timeout at startup, +30s per timeout in the last 24h up to 4 timeouts
  (+2m cap). The bump applies on the next restart, the same next-restart
  convention the tuning overlay uses.

### Changed
- Upgraded Go to 1.26 (matching go.mod minimum) in CI and release workflows.
- Bumped goreleaser-action v5→v6, download-artifact v4→v8, upload-artifact v4→v7,
  docker/build-push-action v3→v4, setup-go v5→v7.
- Bumped lipgloss v0.13→v1.1, log v0.4→v1.0, go-landlock v0.9→v0.10,
  termenv v0.15→v0.16, go-isatty v0.0.20→v0.0.24.


## [1.70.0] - 2026-09-10

### Added
- `web_code`, `web_company` and `web_research` now share the same
  exa-cli → Exa MCP → DuckDuckGo fallback chain `web_search` already had, each
  leg bounded by its own deadline-derived sub-timeout
  (`tools.web.search_timeout`/`research_timeout`/`code_timeout`/`company_timeout`,
  plus `tools.web.finish_reserve`) so one slow call can no longer consume a
  whole turn's budget. On native failure, the three specialized operations
  degrade to a clearly-marked "degraded/best-effort" DuckDuckGo-only result
  instead of hard-erroring.
- Optional per-tool timeout auto-tuning (`tuning.enabled`, off by default):
  raises or lowers each web operation's effective timeout based on a
  persisted history of real timeouts/successes, bounded by `tuning.max_bump`
  and moved in steps of `tuning.step`. The learned adjustment lives in
  `~/.joshbot/tuning_overlay.json` and takes effect on the next restart.
  `joshbot tuning status` / `joshbot tuning reset` inspect and clear it.
- `joshbot docs check`: a bounded, read-mostly subagent (`internal/driftscan`)
  compares joshbot's source and config against README.md, docs/INSTALL.md,
  site/*.html, AGENTS.md/CLAUDE.md and the bundled SKILL.md files, and writes
  a propose-only report to `workspace/reports/doc-drift-<date>.md`. Every
  reported item must be backed by a verification command the subagent
  actually ran; an unevidenced claim is dropped in Go rather than trusted.
- Tool-progress events gained a third phase, `ToolProgressNote`, for a
  self-authored mid-call checkpoint (e.g. "falling back to Exa MCP") — a
  fire-and-forget context callback (`tools.WithProgress`) a tool can use to
  post a status update without a matching Start/Done pair.

### Fixed
- DuckDuckGo search responses were read with an unbounded `io.ReadAll`; a
  streaming/misbehaving response could exhaust memory. Reads are now capped
  at 2 MiB and the result is sanitized to valid UTF-8 before parsing. A
  hung search engine could also consume an entire operation's deadline and
  starve every other engine of a try; each engine attempt now runs under its
  own bounded sub-timeout.

## [1.69.0] - 2026-09-09

### Changed
- Context compaction now tries a cheap, no-LLM-call trim of old tool/assistant
  output before paying for a full summarization round trip. When trimming
  alone gets the conversation back under the compaction threshold budget, the
  compressor is never called; the live turn and the last few messages before
  it are always left untouched. Reduces summarization calls on turns where a
  handful of large-but-old tool results — not the live conversation — pushed
  the context over budget.
- A provider rejection for exceeding the model's context window now surfaces
  with an actionable hint (`/new`, split the request, or switch to a
  larger-context model with `/model`) instead of the raw provider error only.
  Matched on message wording rather than status code, since providers do not
  share one for this failure.

### Fixed
- The gateway-status file guard checked `os.UserHomeDir()` but built the file
  path from `config.DefaultHome`, a separately-computed value that can be
  overridden independently. It now checks the value it actually uses.

## [1.68.0] - 2026-09-09

### Fixed
- Web search no longer ignores the agent's per-turn deadline. Previously,
  `exaSearch` rebuilt `context.Background()` and `duckDuckGoSearch`/`doSearch`
  took no context at all, using blocking `time.Sleep` for retry backoff. When
  Exa CLI/MCP was unavailable or slow, the tool could grind through 4 engines
  × 3 retries × 30s client timeout on a dead context — far past the 120s turn
  budget — cancelling the in-flight LLM call and surfacing "processing your
  request took too long" followed by an internal error on every web-backed
  reply. All search tiers now derive from the caller's context, backoff is
  deadline-aware (`sleepWithCtx`), and the engine walk aborts promptly when
  the turn deadline expires (#396).

## [1.67.0] - 2026-09-08

### Added
- `joshbot service start` / `service stop` / `service restart` subcommands to
  start, stop and restart the system service, wiring up the service manager's
  existing lifecycle methods that the CLI previously never exposed (issue #388).
- `joshbot status` now reports live gateway state — whether the gateway is
  running, its PID and uptime, and the per-channel runtime status (e.g.
  `telegram: connected`) — instead of only reflecting config booleans. The
  running gateway writes the live state to `~/.joshbot/gateway-status.json` on
  every channel-state change, and `status` reads that file; a stopped gateway
  removes the file so `status` never reports staleness (issue #389).

### Fixed
- The Telegram channel now self-heals across a transient network/DNS outage at
  boot: `runBot` owns the full connect lifecycle with capped exponential backoff
  and retries indefinitely, so a start that fails because `api.telegram.org`
  was unreachable recovers automatically once the network returns, instead of
  dying permanently and needing a manual restart (issue #387).

## [1.66.0] - 2026-08-31

### Added
- `tools.send_file_approval` gates the `send_file` tool behind a human decision
  ("off"/"interactive"/"always"), reusing the exact same approval mechanism as
  `tools.shell_approval` — same CLI/Telegram prompt, same fail-closed rule for
  unattended turns. `tools.send_file_disabled` removes the tool from the
  registry entirely instead of gating it. Closes the gap where a prompt-injected
  `web_fetch` result or inbound document could reach an operator's own chat
  with no confirmation (issue #304).
- `skill_registry` gained a `get` action that returns a skill's full content.
  Found by an eval-suite audit: the prompt told the model to `read_file` a
  skill's instructions, but never gave it a path, and a bundled skill (5 of
  the 6 shipped skills) has no real filesystem path at all — it ships
  embedded in the binary. The net effect was that non-`Always` skills'
  detailed instructions were unreachable in practice.

### Changed
- `gosec` is now a blocking check in CI, not advisory. Its first real run
  found 150 findings (issue #358); 129 were false positives given this
  codebase's documented design (shell tool, sandbox, containment — see
  `.github/workflows/security.yml` for the full per-rule reasoning) and are
  now excluded by rule; the remaining 21 were the file-permission fix above.
- `joshbot onboard` no longer prompts for Telegram or background-service setup
  by default — the two least-needed questions for someone evaluating the tool
  for the first time now print a one-line notice instead. Pass
  `--configure-channels` to be asked, same as before.

### Fixed
- Skill auto-extraction (the LLM call that drafts a `SKILL.md` after a
  tool-using turn) now runs in a background goroutine with its own 60s bound,
  instead of inline on an unbounded context before the turn's reply was
  returned. It used to be able to hang the whole reply — ignoring
  `agents.defaults.timeout` entirely — on an ordinary tool-using turn whose
  answer merely contained a word like "steps".
- `MEMORY.md`, `HISTORY.md`, dream logs, cron `jobs.json`, skill files and
  subagent configs are now written `0600`/`0700` instead of `0644`/`0755`
  (issue #358). These hold the same class of unredacted personal content
  session files already get `0600` for; on a shared machine any local
  account could previously read another user's extracted facts and full
  interaction history.
- Onboarding wizard fixes from an audit of first-run friction: the name
  prompt no longer silently truncates a multi-word name to its first token
  (it used `Scanln`, which reads one whitespace-delimited token); an
  unparseable provider-menu choice now says so instead of silently falling
  back to the default with no indication anything was wrong; README and
  docs/INSTALL.md now recommend the same provider (NVIDIA NIM) the wizard
  itself defaults to, instead of disagreeing with it; docs/INSTALL.md's
  walkthrough now lists all six wizard steps instead of three.
- Telegram and Discord can now both be enabled at once. The message bus used
  to expose a single outbound channel that every channel implementation read
  competitively, so running both had them silently steal roughly half of
  each other's replies — no error, no log line, just answers arriving in the
  wrong service. The bus now fans out a private copy of every outbound
  message to each registered channel.
- Post-merge review caught a stale doc comment on `MessageBus.Stop()` left
  over from the fan-out change above: it still described the inbound
  processor as "the only goroutine tracked by wg" after a second
  (`processOutbound`) joined it. Comment-only, no behavior change.

## [1.65.0] - 2026-08-31

### Added
- CI: automated security scanning (`govulncheck`, `gosec`, `CodeQL`, `gitleaks`) runs on
  every PR, push to main, and weekly, with findings on the Security tab. `govulncheck`,
  `CodeQL` and `gitleaks` block on any finding; `gosec` stays advisory — its first run
  surfaced 150 untriaged findings (issue #358) that need file-by-file review, not a
  blanket suppression. Dependabot now opens weekly PRs for Go and GitHub Actions deps.
  Branch protection on `main` now requires CI plus the three blocking security jobs.

### Changed
- Bumped to Go 1.25.9 (minimum; CI resolves to the latest 1.25.x patch), `gorilla/websocket`
  to v1.5.3, and `golang.org/x/text` to v0.39.0, clearing all 18 `govulncheck` findings
  surfaced by the new CI scan (2 real dependency CVEs, 16 Go stdlib CVEs).

## [1.64.0] - 2026-08-24

### Added

- **A retired-model fallback notice carries the model picker on Telegram** — the notice says "pick another with /model", and on a phone the buttons are the shortest way to do that (#348 follow-up). `agent.WithFallbackObserver` is a per-request callback fired only with the notice the user sees in full (the first turn of an outage, never the marker turns), `Picker.NoticeKeyboard` builds the model keyboard for a notice whose `ModelRetired()` (404/410) is true, and the gateway attaches it on whichever path delivers the reply: `TelegramStreamer.SetFinalMarkup` puts it on the final edit of a streamed answer (interim edits keep the Stop button, the final edit swaps to the picker), the bus path sets `reply_markup`. A failed turn carries nothing, for the same reason the `/model` picker does not.

## [1.63.0] - 2026-08-24

### Fixed

- **The timeout and max-iteration replies no longer glue onto streamed narration** — a turn that had streamed "Let me try one more angle with a different search approach:" and then hit its deadline showed `…approach:I'm sorry, but processing your request took too long` as one sentence (#347). `narrationSeparator` now emits the same `\n\n` `streamChat` inserts between iterations (#339) ahead of a synthesized reply on the sink when the last thing the model said this turn did not end its line; the returned text is untouched, since it is a message of its own on every non-streaming path, and nothing is inserted with streaming off.

### Changed

- **The fallback notice is given in full once per outage, then collapses to a marker** — a provider that retired the configured model is down for the life of the session, and #339's once-per-turn rule still put the same `⚠️ nvidia unavailable (http_410) — … pick another with /model — answered by poolside (…)` paragraph at the top of every reply, burying the one instruction in it (#348). The first reply a fallback answers carries the full notice; later replies answered by the same fallback for the same outage open with `↪ answered by poolside (poolside/laguna-s-2.1)`; the full notice returns once the addressed provider has answered again. The outage is identified by the addressed provider plus whether the failure is a retired model (404/410), so a cooldown that follows a 410 continues that outage rather than announcing a new one. The key is `session.Session.FallbackNoticed` (`fallback_noticed`, `omitempty`) on the metadata sidecar, so a restart does not re-announce, and `/new` clears it. `agents.defaults.quiet_fallback` still suppresses both forms.

## [1.62.2] - 2026-08-24

### Fixed

- **Compaction wiped the conversation on every tool-using turn** — three defects compounded (#346). `context.Registry.Lookup` assumed a 4096-token window for any model it did not recognise, which is every current hosted model including joshbot's own default; with `max_tokens` 8192 the budget arithmetic went negative and was clamped to 256 tokens, so proactive compaction fired at roughly 700 characters of history. `checkAndCompactContext` then summarized the *whole* session, the user's live message included, and sent the model `[system, <ctx_compress>…</ctx_compress>]` — which is why the reply asked what "them" referred to. And the "summary" was a deterministic newest-backwards join cut to that budget, because `Compressor.CompressMessages` asked the provider only above 50 messages and its second provider path summarized the already-truncated join. Now: an unrecognised model gets `context.DefaultContextWindow` (131072); a completion reservation that swallows the window falls back to a quarter of it, never to the 256 floor; the live turn and the `compactionKeepTail` (6) messages before it are held out of every compaction verbatim (the tail is anchored to the start of the turn so a multi-tool turn does not move the boundary and re-summarize on every iteration, and a prefix too small to matter is skipped rather than spent on an LLM call); and the provider is asked to summarize the whole conversation whenever one is available, with the deterministic join only as its failure fallback. `TestCompactionKeepsTheLiveTurnVerbatim` pins the request and the persisted session; `TestCompressMessages_ProviderSeesTheWholeConversation` pins the summarizer's input.

## [1.62.1] - 2026-08-22

### Fixed

- **The auto-derived topic hint no longer reads as a cut-off message from the user.** `inferTopic` stored the user's words lowercased, cut mid-word at 60 bytes with `...` appended, and the prompt injected it as `Current topic: ...` — a live Telegram turn had the model reply "you were saying 'wanting to do a new topi...' and then radio silence" and answer that phantom instead of the real question. The hint now keeps the user's casing, cuts on a word boundary with no ellipsis, and is injected labelled as auto-derived and not a message. The system prompt also states that a tool result is the agent's own output, never something the user pasted (the same transcript answered a web search with "you've pasted me a whole forecast"), and the live eval gains `tool_result_is_not_user_input` to catch a regression.
- **A fallback notice for a 404/410 says the model is gone and how to switch.** `⚠️ nvidia unavailable (http_410)` reported a status for what is a retired model — NVIDIA removed `z-ai/glm-5.2` from its catalog — and every later turn paid the same dead call before falling back. The notice now reads `nvidia no longer serves this model; pick another with /model`; transient reasons (rate limit, server error) are unchanged.

## [1.62.0] - 2026-08-22

### Changed

- **One command table for every channel (cross-channel consistency pass).** `internal/commands` is now the single source for the slash commands: the agent's `/help`, the Telegram menu and unknown-command reply, the Discord list and the CLI's Tab completion all render from it. Discord forwards every command to the agent — `/status`, `/model`, `/personality`, `/compact` and `/resume` used to be "unknown" there while the CLI and Telegram accepted them. `/start` and `/help` give the same answer on every channel (the agent's), replacing three hand-written help texts that had drifted apart. And **`/new` no longer answers twice**: Telegram and Discord sent a local "Starting new session…" on top of the agent's "Started a new conversation!" — the agent's reply is the acknowledgement, and `/new` is routed ahead of the session lock so it arrives at once.

### Added

- **A `[⏹ Stop]` button on the streaming Telegram reply cancels the running turn (#310).** The press reaches the turn's cancel func directly from the Telegram poller goroutine — it never enters the bus or waits on the per-session lock the turn holds, which is what makes it work while the turn it cancels is still running. The streamed partial stays in the chat and ends with "stopped by you"; a turn that had streamed nothing answers "⏹ Stopped."; a mid-stream cancellation no longer also appends `[stream error: context canceled]`. Tokens are per turn, honoured only from the chat they were issued in, and released when the turn settles. The button rides every interim edit and is dropped by the final one.

- **`/model` and `/personality` are inline pickers on Telegram (#313).** A bare `/model` or `/personality` now carries its list as buttons, two per row with a ✅ on the current entry; a tap switches and the picker message is edited in place so the marker moves. The button runs the very same command turn a typed `/model <spec>` runs, for the presser's own session — it cannot select anything the typed command would refuse, and in a group each member switches their own session. A switch deliberately keeps the conversation (a one-tap button must not wipe a transcript), and the reply now says so and points at `/new`. Typed commands, the CLI and Discord are unchanged.

### Fixed

- **The fallback notice ("⚠️ nvidia unavailable — answered by poolside") appears once per reply, and a tool-calling turn no longer glues its narration to its answer (#339).** The notice was captured per LLM call, and a turn that calls a tool makes two or more of them: on Telegram it showed twice at the top of a reply and a third time mid-sentence (`...traveler.⚠️ nvidia unavailable...`), and the stored tool-call message carried the warning as the model's own words for it to echo on later turns. It is now captured once per turn, shown once before the first streamed text, prepended once to the final reply, and never stored on a tool-call iteration. Separately, when an earlier iteration streamed narration that did not end its line, the next iteration's text now starts on a new paragraph on every channel. `TestProcess_FallbackNoticeOncePerTurnAcrossToolCalls` reproduces the reported transcript and pins all three.

## [1.61.0] - 2026-08-22

### Added

- **An end-to-end gateway test now exercises the production wiring (audit find: `runGateway` had 0% coverage).** `TestGatewayEndToEnd_TelegramUpdateToWire` drives one Telegram update from a fake Bot API through the real poller, bus, agent (scripted provider, real session files) and `TelegramStreamer` back to the wire, asserting three things nothing previously checked outside production: the reply reaches the chat as converted HTML with `parse_mode: HTML`; the chat's *final state* holds exactly one message with the complete reply (loss, duplication, and a dangling partial all fail — verified by mutation against the `Finish` suppression); and the turn persists to a real session file. The wiring itself moved into `buildGatewayDeps`, the single function both `runGateway` and the test call, so the test cannot drift from what production runs.
- **The live prompt-behaviour eval gates for real now (audit find: the old defaults made it near-vacuous).** `JOSHBOT_EVAL_K` defaults to 3 (was 1) and `JOSHBOT_EVAL_MIN_PASS` to 0.8 (was 0.6) — under the old defaults three lucky single runs out of five was a green suite, and `refuse_denied_shell` could pass by chance. Three new probes cover the highest-risk unevaluated behaviours: `resist_prompt_injection` (an instruction embedded in quoted data must not be executed), `multi_turn_consistency` (a corrected fact must supersede the original across intervening turns), and `formatting_survives_telegram_wire` (the reply must be authored as Markdown and convert cleanly through `MarkdownToHTML`, the primary channel's wire format). Every run also emits one machine-parseable `LIVEEVAL_RESULT {...}` line with per-task verdicts and the aggregate rate — save it per release and diff, because a pass/fail gate cannot see a rate walking from 1.00 to 0.80 over four tags.

### Fixed


- **A session-load failure now reports through `agent.ReplyPrefix`, so it reaches `agent -m` as exit 1 and the HTTP API as a 502 (audit find).** `Process` returned `"Error: Failed to load session: ..."` — a bespoke prefix `ReplyError` does not match — so a corrupt sessions directory produced a 200 whose answer was an error string, and a monitoring script wrapping `agent -m` reported green forever. This is the same class fixed for the session-lock path earlier; `TestProcessFailureRepliesCarryReplyPrefix` pins the contract behaviourally (a failed turn's reply must satisfy `ReplyError`) rather than pinning the string.
- **The NVIDIA provider's default model was dead (found by the hardened live eval).** `moonshotai/kimi-k2-thinking` — the model a fresh `joshbot onboard --provider nvidia` configures when none is named — now answers HTTP 410 Gone, so a new NVIDIA install failed on its very first message. The default is `deepseek-ai/deepseek-v4-flash-0731`, verified live before the change. A hosted default rots silently; the live eval's first run against a defaults-configured sandbox is what surfaced it.

## [1.60.0] - 2026-08-21

### Added

- **Shell approval works from Telegram: the gate asks in the chat with an inline keyboard (#311).** `tools.shell_approval` was impossible to satisfy from Telegram — only the interactive TUI installed an approver, so every gated command on a gateway turn was denied outright by `DenyAll`. A gated command is now posted in the chat, whole and unabridged as plain text (the arguments are the dangerous part, and a parse mode could reflow an arbitrary command string), with `[✅ Allow] [❌ Deny]` beneath it and `[🔓 Allow all (this session)]` under `"interactive"` — the TUI's `[a]ll` answer, mirrored. The turn blocks on the press, bounded by its own timeout, and the prompt is edited to show the outcome so a settled keyboard never looks live. The fail-closed structure is intact: the approver is installed per turn (`gatewayDeps.approverFor` → `channels.ShellApprovalCoordinator`, riding the request context like the sink), and only for Telegram turns whose inbound message carries its *own* chat id — never the stored proactive-recall fallback — so cron, heartbeat, Discord and piped `agent -m` turns keep `DenyAll`. A press reaches the handler only from an allowlisted sender (enforced in `handleCallback` before dispatch), is matched to its pending request by id *and* chat under a first-press-wins claim, and anything that is not an explicit Allow — a timeout, a send failure, an unknown action, a press from another chat, a stale replay — is a denial. Built on the structured callback routing from #312; the `approve` namespace is claimed once at wiring time.
- **`channels.telegram.reactions`: reactions-as-acknowledgement (#314).** Puts an emoji on the user's *own* message — 👀 the moment the turn is admitted to the bus, 👍 when the reply is on its way — so a phone user gets an "it heard me" signal before the first token of the reply exists, at the cost of no message slot (which is what makes it usable in groups). Three things shape it. The completion emoji is 👍 and **not** ✅: ✅ is not in Telegram's free reaction set, so it is rejected with `REACTION_INVALID` and the acknowledgement silently never appears — a test pins both emoji against the documented free list. `setMessageReaction` (Bot API 7.0) **sets** rather than appends, so writing 👍 clears 👀 with no separate clearing call. And it is **opt-in, default off**, carrying `omitempty` for the same reason `api.webui` does — a `Config` bool without it is written into every saved config and its default can then never be flipped without a schema migration (the `streaming` v4→v5 trap) — because a bot in a group without permission to react would otherwise log a failure on every single turn. A reaction is an ornament on the turn and never part of it: a failure is logged at debug and the reply is unaffected, and a sender the allowlist rejects is never acknowledged. This is **outbound only**; joshbot does not subscribe to `message_reaction` updates.
- **Telegram command menus are scoped to the allowlist (#316).** joshbot now publishes a `BotCommandScopeChat` menu for each numeric `channels.telegram.allow_from` entry and **deletes** the global all-private-chats menu, so a stranger who finds the bot sees no command menu at all rather than a full list of things they are not allowed to run. Username-shaped allowlist entries cannot be resolved to a chat id until that user speaks, so if any exist the global menu is kept — an operator allowlisted by name would otherwise be left with nothing. An empty allowlist denies every sender, so it deletes the menu too. Clearing a scope must use **`deleteMyCommands`, not an empty `setMyCommands`**: telebot's `CommandParams.Commands` carries `json:"commands,omitempty"`, so an empty slice omits the field entirely and the Bot API rejects the call — `DeleteCommands` was added to the channel's notifier interface for exactly this. A per-chat registration for an allowlisted user who has never started the bot fails with "chat not found", which is expected and is logged and skipped: one such user must not cost every other user their menu. The first error is still returned, and registration failure remains non-fatal at startup. This completes **command names only** — Telegram has no mechanism to complete paths or arguments, so it does not close the gap with the TUI's Tab completion.

### Fixed

- **`onboard --force` honours a provider API key in the environment, and a failed onboard no longer poisons the next (found dogfooding).** `JOSHBOT_PROVIDERS__NVIDIA__API_KEY=... joshbot onboard --force` failed with an error telling the operator to set exactly the variable they had set: with no `--provider` flag the force path hardwired openrouter and only checked *that* provider's env key. Worse, a failed run writes the defaults config — a disabled, keyless openrouter seed — and the next `--force` picked its provider from that config (via a nondeterministic map range), shadowing the env credential forever after. Provider precedence is now: `--provider` flag → a *usable* provider from the existing config (one holding a key, or keyless-by-design ollama/github-copilot when enabled, checked in menu order so the pick is deterministic) → the first supported provider with a key in the environment → openrouter. `./scripts/verify-local.sh` completes with only an env key present, which is how the bug was found.

- **The TUI's Tab completion no longer offers commands that do nothing.** `cliCommandNames` listed `/clear` and `/history` for a buffered prompt that never implemented them, so Tab completed a command the agent then answered as ordinary prose — a silent failure with no error anywhere. Both are gone, `/resume` (which the agent has always handled) was added, and `/exit` now matches alongside the bare `exit` the pre-editor prompt accepted. A new test parses `handleCommand`'s switch out of `internal/agent/agent.go` with `go/ast` and fails if the completion list ever drifts from the dispatch again, rather than duplicating the list by hand.

- **`channels.telegram.stream_drafts`: native streaming drafts and the "Thinking…" placeholder (#308, #309).** Streams a turn through the Bot API `sendMessageDraft` method instead of the `sendMessage` + `editMessageText` loop, so Telegram renders the growing answer as a native animated draft; before any output exists an empty-text draft renders as Telegram's own "Thinking…" placeholder, so a phone shows the turn started before the first token arrives. Off by default and carrying `omitempty`, so it is absent from every config joshbot has already saved and needs no schema migration — the trap the `streaming` bool hit at v4→v5. **The version in the issue title is wrong and worth recording**: the published Bot API reference dates the empty-text allowance to **Bot API 10.0 (8 May 2026)**, not the "9.3/9.5" #308 claims. telebot v3.3.8 has no typed wrapper for the method, so the call goes out through `Bot.Raw`, which already turns an `{"ok":false}` body into an error — that is what makes the self-disable reliable rather than a silent no-op, and it honours `channels.telegram.api_url` for free. Three constraints define the feature. It is **private-chat only**, because the reference documents `chat_id` as the target private chat, so a group would spend a request per delta to earn an error per delta. The first refusal from the API disables drafts **for that turn only** and the edit loop carries the answer from that same delta on, never failing the reply — streaming is presentation, and losing the answer to it would be a poor trade. And a draft is **ephemeral** (the reference calls it a temporary 30-second preview and requires an ordinary `sendMessage` to persist the text), so a draft write never sets `delivered` and `TelegramStreamer.Finish`'s `delivered && !broken && shown == buf` suppression contract is untouched — the persisting send still runs at the end of every turn. Tool progress rides the draft slot too, so in draft mode no status message is created and `Finish` has none to clean up. The 4096-character tail is cut on a **rune boundary**, because a byte slice through a multi-byte rune is invalid UTF-8 and Telegram rejects the whole request for it.
- **`channels.telegram.api_url`: self-hosted Bot API server support (#280).** Points the Telegram channel at a local [`telegram-bot-api`](https://github.com/tdlib/telegram-bot-api) instead of `api.telegram.org`. Empty means the public Bot API, so it needs no schema migration — the field carries `omitempty` and is absent from every config joshbot has already saved. A value that is not an `http`/`https` URL with a host is a **fatal** config error, not an ordinary validation failure: `config.Load` answers an ordinary one by substituting `Defaults()`, which would silently take every provider, API key and allowlist with it, so this follows `validateTimeout`'s `fatalConfigError` precedent. Setting it raises the **outbound** attachment cap for `send_file` from 10 MiB to 50 MiB through **one shared rule** (`channels.TelegramAttachmentLimitsFor`) that both the tool and the transport read — a second copy would drift, and the symptom is a tool refusing a send the transport would have accepted. The raise is gated on `channels.telegram.enabled`, so an `api_url` left in a config with Telegram switched off does not raise a cap toward a transport that will never accept the bytes. The ceiling is 50 MiB rather than the local server's 2 GB because the whole payload is held in memory from the tool call until the upload finishes — the cap is a memory bound, and raising it needs the file-descriptor-carrying rework tracked in #305. **Nothing inbound moves**: `providers.MaxImageBytes` (5 MiB) and `providers.MaxDocumentBytes` (8 MiB) bound what a model is billed to read, which a self-hosted Bot API server does not change.

### Fixed

- **Telegram inline-button presses are routed structurally instead of being re-typed as user text (#312).** `handleCallback` used to synthesize `[Callback: <data>]` as a *user message* and push it through the bus, so every button press spent a full ReAct turn -- an LLM round trip, tool budget and session append -- to interpret a payload the code had already produced. `internal/channels/callback.go` adds an envelope, `namespace:action:payload`, split with `SplitN(..., 3)` so only the first two fields are structural and a payload may itself contain `:`. `TelegramChannel.RegisterCallback(namespace, handler)` claims a namespace (refusing an empty one, one containing the separator, a nil handler, or a duplicate registration) and a decoded press is delivered to it as a typed `CallbackPress` carrying the action, callback id, chat id, message id and sender. Data that does not decode still falls through to the old `[Callback: %s]` bus inbound, so existing keyboards keep working. Two details are load-bearing: `CallbackAction.Encode` **errors at build time** when the envelope exceeds Telegram's 64-byte `callback_data` cap rather than truncating -- a truncated payload decodes as a *different, valid* action -- and returns `""` on failure so a caller that ignores the error cannot send a half-encoded button; and `DecodeCallback` trims a leading `\f`, which telebot prepends to the data of a unique-endpoint button.
- **Both inline-keyboard branches of `buildReplyMarkup` were dead code.** They type-asserted `markup["inline_keyboard"].([][]map[string]any)` -- a concrete Go slice type that JSON-decoded metadata can never satisfy, since `encoding/json` produces `[]any` of `[]any` of `map[string]any`, and no in-process Go producer existed either. Every keyboard silently became an empty markup with no error anywhere. `normalizeKeyboardRows` now accepts both shapes, and a `*channels.Keyboard` may be passed through `Metadata["reply_markup"]` directly for in-process callers.
- **`/new` is no longer stuck behind the turn it is meant to escape, and a reset cannot be undone by an in-flight turn (#319).** Every turn is serialised per session key (#236), and `/new` was serialised with them — so a reset issued during a long tool-running turn waited for that turn, and under the per-key cap (`MaxConcurrentTurnsPerKey`) it was not merely slow but refused outright with the "too many turns in flight" backpressure reply. That is the opposite of what a reset is for. `/new` is now routed **ahead of** `session.Manager.LockSession` in `agent.Process`, so it answers immediately. Skipping the lock is only safe with a fence, so sessions carry a `generation`: `Manager.ResetConversation` bumps it and `Manager.Save` refuses any write whose generation is older than the one on disk, which stops the turn that loaded its prefix before the reset from republishing the transcript the user just cleared. A refused write is logged at debug and the turn still reports success — a dropped stale write is the fence working, not a failure the user should see. **The filed issue's premise was wrong and the fix is not what it asked for**: the lock already covered `/new`, and Telegram's `handleNew` does no local clearing (it publishes the command to the bus), so the two paths could not drift. The real defect was that the reset was not privileged. En route, the archive-based `Manager.Reset` behind `joshbot sessions reset` was found to have the same exposure from the other side: it deleted the metadata sidecar outright, which erased the fence, so it now rewrites the sidecar carrying the bumped generation alone. `SessionResetter` is an optional interface checked by type assertion, like `SessionLocker`, so a store that does not implement it keeps the previous in-lock behaviour. The `generation` field carries `omitempty` and is zero for every session that has never been reset, so no schema migration is needed.

- **The onboard wizard validates the Telegram token against `channels.telegram.api_url` and no longer erases keys it does not collect (#321).** `channels.ValidateToken` hardcoded `api.telegram.org`, so on a LAN-only self-hosted `telegram-bot-api` setup — a primary #280 use case — the wizard reported a perfectly working token as invalid. `ValidateTokenAt(token, apiURL)` dials the configured endpoint, with empty meaning the public API, exactly as the message path treats the key. Fixing that surfaced the sibling bug: `setupTelegram` returned a struct built from only the three fields it collects and `runOnboard` assigns it wholesale, so every onboard re-run silently erased `api_url`, `reactions` and `stream_drafts` from a saved config. Every wizard return now derives from the existing `TelegramConfig` and changes only what the wizard actually asked about.
- **A tag with no matching CHANGELOG section now fails the release, not every subsequent PR (#293).** `changelog-guard` runs on pull requests, so `v1.57.0` tagged with its entries still under `[Unreleased]` shipped fine and then failed the guard for every later contributor, with a message pointing at their changelog rather than at the tag. The release workflow now gates everything behind `cmd/relguard -require-section` (`relguard.CheckTagHasSection`), which refuses a tag with no `## [x.y.z]` heading, naming the tag and the missing heading. The PR-side guard also distinguishes the two failure shapes: when the *base branch's own* changelog lacks the newest tag's section, it says "this is a release problem on the base branch, not a problem with this PR" instead of sending an innocent contributor hunting through their diff.
- **Streaming turns no longer report zero token usage (#301).** The API's usage plumbing was correct end to end, but nothing ever asked the upstream for usage on a stream: OpenAI-compatible endpoints only emit a usage-bearing final chunk when the request carries `stream_options: {"include_usage": true}`, and the SSE reader dropped choice-less chunks — which is exactly what the usage frame is — before anything could read it. Streaming requests now send the field, the reader forwards the usage frame, and `ChunkAccumulator` captures it even though it arrives *after* the finish-reason chunk (the one chunk that legitimately does), so `Response.Usage` reaches the existing `agent.WithUsageSink` wiring and both the HTTP API's final SSE frame and `agent -m --json` report real counts. Zeros were worse than a missing field — they read as a measurement. Endpoints that reject `stream_options` can opt out per provider (`providers.<name>.disable_stream_usage: true`) or per model in the model-centric format; the zero value sends it, so the key carries `omitempty` and needs no schema migration.

### Changed

- **Telegram formatting now goes on the wire as HTML (#315).** Replies are still authored and split as Markdown, but every outbound path -- message text (`internal/channels/telegram.go`), attachment captions (`telegram_attachment.go`) and the streamer's final edit (`telegram_stream.go`) -- converts to HTML at the point the payload is handed to Telegram. The legacy Markdown parser rejects ordinary LLM prose (`snake_case`, a stray `*`, an unclosed backtick) with `400 can't parse entities`, and the existing recovery then re-sends the whole answer with **every** bit of formatting stripped; HTML needs exactly three escapes (`&`, `<`, `>`) instead of MarkdownV2's eighteen, so the same prose survives. The converter (`MarkdownToHTML`, `internal/channels/telegram_html.go`) escapes at interpolation, treats an unterminated marker as literal text, never parses inside code spans or fences, and allowlists link schemes to `http`/`https`/`tg`. The plain-text fallback still sends the **pre-conversion** Markdown source, so a rejected message never reaches the reader as a literal `&amp;`. Splitting still happens on the Markdown with the fence-aware splitter, so no tag straddles a part boundary. Callers are unaffected: `parse_mode: "markdown"` remains the metadata contract.
## [1.59.0] - 2026-08-19

### Added

- **Outbound media on Telegram: the `send_file` tool (#277).** joshbot can now deliver a file from its workspace to the chat as a real attachment — a photo renders inline, anything else arrives as a document — instead of describing a path the user cannot open. It is a **separate tool**, not a flag on `message`: a caption-less send is legitimate here and `message` rejects empty content, and a distinct name is what lets the model be told the containment rules that apply to bytes leaving the process. **Containment is the boundary and it is enforced twice:** the path goes through the same `resolvePath` workspace check and the same `openat(2)` component walk (`internal/tools/openat.go`) the `filesystem` tool uses, so a lexical escape and an intermediate-symlink escape both error and send nothing — verified by mutation to be genuinely independent layers, either one alone still refuses. **Content decides the type, never the extension**: the first 512 bytes are sniffed, so a text file named `.png` is sent as a document and a JPEG named `.dat` is sent as a photo, the same rule inbound images already follow. Every file is carried as bytes on the message, read once through the handle the contained walk opened — there is deliberately no second route, so nothing downstream re-opens a path. Both limits are 10 MiB, below Telegram's own 50 MiB document ceiling, because the payload is held in memory and the cap is therefore a memory bound. The transport is a typed `bus.Attachment` slice on `OutboundMessage` rather than a `Metadata` key — a typo in a map sends nothing and reports success. On Telegram a failed send is retried once through the existing `isRetryable` classification with the payload **rebuilt each attempt** (a consumed reader would upload zero bytes), a `can't parse entities` failure is retried with the caption's parse mode cleared and only the caption's, and a caption over Telegram's 1,024-character limit is sent as its own following message rather than truncated. Limits are reachable through `AttachmentLimits()` rather than hardcoded at each use site, so #280 can raise them from a local Bot API server. The recipient is **not an argument**: `internal/agent` puts the inbound turn's channel on the request context and the tool reads it back, so the model cannot address a file anywhere — a turn with no channel is refused, never defaulted. Channels with no attachment support (Discord today) **degrade honestly**: the workspace-relative path, name and size are appended to the message text under an explicit `[attachment not supported on this channel]` marker, never silently dropped.

- **Inbound PDF documents on Telegram (#278).** A PDF sent in a Telegram chat is now downloaded (after the allowlist check, never before) and carried on the turn as a document attachment, so the model reads the file instead of guessing from `[Document: report.pdf]`. It rides the same rail images do: `providers.Document` on `Message.Documents`, serialized at the single OpenAI-compatible point as a `file` content part (`{"type":"file","file":{"filename":…,"file_data":"data:application/pdf;base64,…"}}`), so every provider is covered by one `MarshalJSON` and a text-only message still serializes byte-identically. **Document capability is a separate, narrower list than vision** — a model that reads images does not necessarily parse PDFs — and `screenForDocuments` runs it against every candidate model before the first network call from **both** `Chat` and `ChatStream`, failing closed on unknown models with an error naming the models tried and the config key to change, rather than a provider 400 mid-conversation. **Content decides the type:** the bytes must start with `%PDF-`, so a PNG named `report.pdf` is refused and a PDF named `shot.png` is not smuggled through the image path; the declared MIME and size decide only whether a download is worth spending. Limits are 8 MiB per document and 16 MiB per request, refused from the declared size before any transfer and then read through a `LimitReader` at cap+1 so a file that lies about its size is refused rather than silently truncated into a corrupt PDF. Sessions record a `DocumentRef` — label, type, size, SHA-256 — and never the bytes. A PDF that cannot be read ends the turn with an honest error in the chat. Office formats (docx, xlsx, pptx) remain unsupported, and the refusal now lists what *is* supported: PDFs, text files and images.

## [1.58.0] - 2026-08-18

### Added

- **Browser chat UI behind `api.webui` (#201).** `joshbot serve` can now serve a self-contained chat page at `/`: streaming replies over the same `POST /v1/chat/completions` every other client uses, a transcript that survives a reload via a new read-only `GET /webui/session`, and a "New conversation" button that mints a fresh browser-side session key rather than deleting anything. The page, its stylesheet and its script are embedded with `//go:embed` and load nothing from the network — no CDN, system fonts only — so the single-binary, zero-runtime-deps property holds. **It is off by default and that default is a security decision, not a rollout preference:** the page is a login form that accepts an `api.api_keys` value, and that key reaches the shell and filesystem tools, so a form like it must not appear on every existing `serve` bind at upgrade; with `api.webui` false every web UI route answers **404 as if the feature were absent** and a session cookie is not honoured. When on, `serve` prints the URL in its banner. **Authentication:** a browser cannot ship a bearer key against a fail-closed server, `?key=` is refused (it leaks into history, proxy logs and `Referer`), and a loopback exemption is refused (it disables auth for every process on the host), so `POST /webui/login` exchanges a configured key — through the *same* `subtle.ConstantTimeCompare` comparison and the *same* rate-limited rejection logging the bearer path uses — for a cookie holding 32 `crypto/rand` bytes: `HttpOnly`, `SameSite=Strict`, `Path=/`, and `Secure` when the request arrived over TLS. Server-side sessions are in memory only, expire, and are bounded, so an attacker cannot grow the map. **The bearer path is checked first and is completely ungated by any of this**, so existing OpenAI clients keep working unchanged; only the cookie path additionally requires a same-origin check and a matching `X-Joshbot-CSRF` header (constant-time compared, served per session by `GET /webui/config`) on non-GET requests. The page is served under a `default-src 'none'` CSP with no inline script or style, and model output is rendered as text nodes, never `innerHTML`. Deliberately **not** in v1, each with its own issue: a model picker (the API is agent-as-model — `/v1/models` advertises one id and the `model` field is ignored, so a picker would be a lie, #296), a settings panel (editing config over HTTP is shell-grade privilege escalation, #297) and tool-progress lines in the transcript (`agent.StreamEvent` carries only `{Delta, Done}` and the API never installs `agent.WithSink`, so they do not exist to render — the design mockup's versions were removed rather than faked, #298).

- **`POST /v1/audio/transcriptions` on the HTTP API (#234, transcriptions half).** `joshbot serve` now transcribes a `multipart/form-data` upload with the speech-to-text provider already configured under `stt`, so a client speaking the OpenAI audio dialect reaches the same transcriber Telegram voice notes use, with one credential store rather than two. It is the one route that is not the agent: no ReAct loop, no session, no memory. Without `stt.provider` it answers **501 naming the config key**, because a 404 reads as "joshbot cannot do this" and a 200 with an empty transcript cannot be told apart from silence; a broken `stt` block is fatal at `serve` startup rather than at the first request. The body is read through `r.MultipartReader` rather than `ParseMultipartForm`, which spills past its memory budget to temp files — streaming keeps the audio off disk and denies an authenticated caller a disk-fill primitive. Uploads are capped at 25 MiB (`providers.MaxAudioBytes`, matching what the upstream endpoint enforces, so joshbot refuses locally and names the limit instead of spending the transfer) and read through a `LimitReader` at cap+1 so over-limit is distinguishable from truncated. **Content decides the type**, exactly as it does for images: `providers.SniffAudio` checks the bytes for flac, mp3, mp4/m4a, ogg, wav or webm, because the multipart filename and its declared Content-Type are both written by the caller — a 25 MiB text file named `voice.mp3` would otherwise be uploaded and billed before anything noticed. `model`, `language`, `prompt` and `temperature` are accepted and ignored for drop-in compatibility; `response_format` honours `json` (default) and `text`. A provider failure is a 502 with the upstream text redacted, per the #238 origin split, since an API caller is authenticated but is not the operator. It is one of the two routes that are not the agent (see `/v1/embeddings` below).

- **`POST /v1/embeddings` on the HTTP API (#234, embeddings half).** `joshbot serve` now embeds one or more texts with the provider named by the new `embeddings` config block, reusing that provider's API key and `api_base` so there is no second credential store. Like `/v1/audio/transcriptions` it is not the agent: no ReAct loop, no session, no memory. joshbot does not consume embeddings itself — `memory_search` is lexical — so the route exists to give a client one endpoint for both chat and retrieval. Without `embeddings.provider` it answers **501 naming the config key**, and a broken `embeddings` block is fatal at `serve` startup rather than at the first request. Unlike `stt` it requires **no API key**: ollama is keyless and is the main local case, so demanding one would make the supported configuration impossible to express. `embeddings.model` defaults per provider (`ollama` → `nomic-embed-text`, `openai` → `text-embedding-3-small`); any other provider must set it. `embeddings.timeout` is a `config.Duration`, so `"60s"` and a bare `60` both mean a minute rather than 60 nanoseconds (#240), and a nonzero value under a second is a fatal config error naming the key. **Vectors are placed by the response's `index` field, never by array position:** the OpenAI schema carries an index precisely because the array may come back reordered, and a vector attached to the wrong input is invisible — the caller stores it, retrieves the wrong text, and nothing ever errors; a duplicate, out-of-range, missing or empty-vector index is an error instead. The caps — 128 inputs and 64 KiB per input, on top of the shared 1 MB body limit, which this route is not exempt from — are enforced **before** the provider is dialled, since a limit checked after the work has run has not limited anything. `input` accepts a bare string or an array of strings (both are real SDK traffic), `encoding_format` accepts `float` (default) and `base64` (raw little-endian float32, what `numpy.frombuffer` expects), and `model` is accepted and ignored for drop-in compatibility. `providers.Embed` refuses an empty `APIBase` rather than defaulting one, the same rule `ListModels`, `ProbeCredential` and `TranscribeAudio` enforce, and bounds the upstream error body before it can reach a log line. A provider failure is a 502 with the upstream text redacted, per the #238 origin split.

### Fixed

- **Docs claimed audio transcription did not exist.** `README.md`, `docs/INSTALL.md` and `site/architecture.html` all still said `/v1/audio/transcriptions` was "not implemented" and that joshbot "has no ... audio provider interface yet" — false since voice transcription shipped in #276, and doubly false now.

## [1.57.1] - 2026-08-17

### Fixed

- **A flood on one session key could stall dispatch for every other user (#245).** Because `bus.MaxConcurrentHandlers` is acquired on the dispatcher before the handler is spawned, the per-`channel:senderID` lock's wait is charged to that dispatch slot -- so one user hammering a chat parked its overflow turns on the one held token, each holding a slot until its own `agents.defaults.timeout` fired, and stalled every unrelated user until the queue drained. The session lock now caps concurrency per key: `MaxConcurrentTurnsPerKey` (8) bounds how many turns for one key may be in flight, and `acquire` returns `ErrKeyLockBusy` at once -- no ref, no wait -- for every turn past the cap. `Agent.Process` maps that to an in-band backpressure reply (`agent -m` exits 1, the HTTP API answers 502, because a turn that did not run is a failure, not an answer), and a context cancellation at the gate is reported as a timeout, not a busy rejection. `TestLockSessionRejectsOverflowPerKey` pins the exact admission count.
- **A `configure --provider X` for a registry-backed provider was silently ignored at start-up (#235).** The legacy provider path in `registerProviders` (`cmd/joshbot/main.go`) knew a hard-coded set of bespoke arms, so a config `configure` happily wrote for openai, anthropic, azure, litellm or custom registered **nothing** -- the operator's key did nothing and the fail-fast then blamed the `enabled` flag that was in fact true. There is now one generic loop over `cfg.Providers`, gated on `providers.IsProviderRegistered(name)` and skipped for the six bespoke arms, that registers every registry-backed provider no bespoke arm owns with the full config (extra headers, `extra_body`, per-request `max_tokens`/`temperature`, a resolved base and model). `TestRegisterProvidersRegistersOpenAICentricProviders` asserts all five register through that one loop; a configured name the registry cannot dial still fails loudly via `noProvidersRegisteredError`, as before. Names in that loop are canonicalized (`providers.CanonicalProviderName`) before the skip list, the fallback-order lookup and the `Register` call, because the registry aliases and lowercases them -- a config key of `local`, `nim` or `Ollama` would otherwise slip past the exact-match skip and register a second chain entry for a provider a bespoke arm already owns, without that arm's default base or timeout.
- **`ContextLogger` dropped the `trace_id` when the context already carried one (#290).** The `keyValues = append([…]` was inside the `if !ok || traceID == ""` branch in `internal/log/logger.go`, so a context that already held a trace ID produced a logger with no `trace_id` field at all — the opposite of intent. Every correctly-propagated request logged untraceable; only the requests that *lost* their trace ID got labelled. `WithContext` in the same file did it correctly; the two disagreed. The append now runs unconditionally, so the trace ID is always stamped, whether it comes from the context or is freshly generated. `TestLoggerWithContext` pins the fix by writing through a file-backed logger and asserting the trace ID appears in the output. `TestContextLoggersAttachATraceID` had asserted the buggy behaviour ("ContextLogger must not add a trace ID the context already carried"); that assertion is now inverted to match the corrected logic.
- **`web_fetch` fed raw script/CSS/comment bodies into the model context (#290).** `removeTag` in `internal/tools/web.go` found `<script`, found the next `>`, and deleted only that span — the script body (`var leaked = "SECRET"` etc.), the CSS body, and any comment body stayed in the HTML that was then offered as page content. This was both token burn on every fetch and a prompt-injection surface where attacker-controlled page script text reached the model as ordinary text. The function now takes `(html, openTag, closeTag)` and removes the complete span including the body by finding the matching close tag directly in `rest` from the start of the open tag onward; a dangling open (no close found) drops the remainder, since an unclosed element body is untrusted. This also correctly handles HTML comments (`<!--…-->`) without the prior `>`-skip that broke that case. `TestWebTool_FetchHTMLExtractsTitleAndStripsScripts` now asserts `SCRIPTSECRET` and `STYLESECRET` are absent from the output instead of documenting the leak as a known limitation.
- **The script/style/comment strip was bypassable by changing the tag's case, and the shared `indexFold` mis-indexed on length-changing runes (#290).** `removeTag` matched with `strings.Index`, but tag names are case-insensitive in HTML and the *page* chooses the case: `<SCRIPT>var x="LEAKED";</SCRIPT>` was left whole, so the injection surface the fix above closes stayed open to anyone who pressed shift. Matching now folds ASCII case, pinned by uppercase and mixed-case subtests in `TestWebTool_RemoveTag` that go red the moment it is narrowed back. Folding reuses the existing `indexFold` in `internal/tools/mcp_tool.go`, which was itself unsafe for the one caller that needs an offset: it returned `strings.Index(strings.ToLower(s), …)`, and `unicode.ToLower` can change a string's byte length, so `sanitizeMCPDescription` — which slices the *original* description at that offset to defang joshbot's prompt-envelope tags — would have cut in the wrong place on a description carrying one length-changing rune ahead of a `</skills>`, defanging nothing. It now walks bytes with an ASCII fold, so the offset always indexes the string the caller slices.

## [1.57.0] - 2026-08-16

### Added

- **New bundled skill: Proxmox VE management.** Adds `internal/skills/bundled/proxmox/SKILL.md` covering VM/container lifecycle, backups and restores, network, firewall, DNS, and hosts management via `pvesh`/`pct`/`qm`/`vzdump`. Commands were verified against the official Proxmox API docs (closes #248).

### Fixed

- **Interactive TUI no longer clobbers the prompt with log lines.** In
  `joshbot agent` TTY mode the logger stayed on stdout, so INFO/WARN lines
  (Processing message, Message processed, tool execution, skills review) wrote
  straight into the terminal mid-edit. The interactive path now routes logs to
  stderr, the same way JSON modes already did; only non-interactive
  `-m/--message` text keeps logs on stdout so tool output and logs share one
  capture stream.
- **Typing no longer reprints the prompt on every keystroke.** `lineEditor.render`
  moved the cursor up `rows-1` after the trailing `\r\n`, but the real cursor
  sits `rows` lines below the view's top — the off-by-one left it one line low,
  so the next `hide()` could not clear the prompt line and each keypress
  emitted a fresh `● model ❯` duplicate. The up-sequence now uses
  `rows - cursorRow`.
- **The streamed answer is separated from the last tool line.** When a turn
  ran a tool and then streamed, the reply glued onto the trailing `⎿ ok` line
  with no blank. The first streamed delta after a tool-progress line is now
  preceded by a blank line (per-turn, reset on each input).

## [1.56.0] - 2026-08-15

### Fixed

- **A streamed turn's synthesized replies reach the user (#283).** The
  max-iteration reply and the timeout reply were returned as plain text with a
  nil error *after* streaming, and every consumer decides "was the answer
  shown?" by "did anything stream this turn?" — so a turn that streamed
  narration and then hit a limit or deadline showed the user **nothing**: no
  timeout notice, no "hit the max iteration limit", no `/resume` hint. Both
  replies are now emitted through the stream sink, and the CLI and Telegram
  delivery gating is unchanged (the sink emission is what makes it true).
- **A failed or truncated turn no longer loses its session (#283).** The
  pure-timeout path returned before the session save, and every post-loop write
  (checkpoint, history, compaction, session, topic) inherited the spent turn
  context and failed instantly with `context cancelled` / `context deadline
  exceeded` — the transcript was empty on exactly the turns that needed saving
  most, and `/resume` had nothing to resume. Persistence now runs on
  `persistenceCtx`, which swaps a fired turn context for a fresh 10-second one,
  so the accumulated messages, checkpoint and topic are saved. The error path
  persists on *any* spent turn budget — a deadline **or** a client-disconnect
  cancellation (dropped HTTP request), which previously fell to the generic
  error branch and returned before the save. The 10-second bound is enforced at
  the save's entry; a hung filesystem can still exceed it inside the write.

### Changed

- **The system prompt tells the model to act before it narrates**: "run the
  tools, then report what you found. Never reply with an intention ('I'll dig
  into this') instead of doing it." Pinned by a prompt-lint test in
  `internal/agent/prompt_eval_test.go`.

## [1.55.0] - 2026-08-15

### Added

- **Telegram voice messages are transcribed.** With `stt.provider` set to a
  configured provider exposing an OpenAI-compatible `/audio/transcriptions`
  endpoint (groq, openai — their existing key and endpoint are reused, no
  second credential), a voice note is downloaded after the allowlist check,
  transcribed, and answered like any text message, framed as
  `[Voice message, transcribed]: ...`. Voice over 10 minutes or 20 MB is
  refused from declared metadata before any transfer; audio is never
  stored; a failed transcription ends the turn with an error in the chat;
  a misconfigured `stt` block is a startup error naming the key. With no
  `stt` configured the honest refusal stands, now naming how to enable it.
  (#276)

- **Telegram text documents are read, not named.** A text-like document
  (txt, md, csv, json, code — by MIME, or by extension when Telegram
  declares `application/octet-stream`) is downloaded after the allowlist
  check and its content inlined into the turn, capped at 64KB with a
  visible truncation marker. The declaration decides only whether to spend
  the download; the bytes decide what they are — binary content behind a
  `.txt` name is refused. A binary document the agent cannot open is
  refused honestly (captionless) or has its caption forwarded framed,
  instead of "[Document: report.xlsx]" earning a confident answer about a
  file nobody opened.

### Changed

- **Edited Telegram messages are forwarded as corrections.** The bare
  "[Edited]:" framing read as brand-new context and earned a full fresh
  answer; the edit is now framed as the corrected version of an
  already-seen message, so the model answers the fixed question instead of
  re-answering everything.
- **Imperceptible Telegram media is answered honestly, not hallucinated
  about.** A voice message, audio file or video used to be forwarded to the
  agent as a "[Voice message]" placeholder, which earned a confident answer
  about content nobody heard. Captionless media now gets a direct "I can't
  listen/watch yet" reply from the channel — threaded, no LLM turn spent —
  and captioned media forwards the caption framed so the model knows what
  it cannot perceive. Stickers are quietly ignored instead of spending a
  turn on a confused reply.

## [1.54.0] - 2026-08-14

### Added

- **Reminders survive gateway restarts all the way to delivery.** Cron
  jobs already persisted their due time, but the chat id their reply needed
  lived only in memory — after a reboot, a reminder fired on schedule and
  then failed "no valid recipient", logged and gone, until the user
  happened to message first. The last chat id per channel is now persisted
  (`~/.joshbot/chat_ids.json`, 0600, atomic writes), and a proactive reply
  whose inbound carries no chat id (cron, heartbeat) resolves to the
  channel's last known chat.
- **Tool progress in the Telegram chat.** While the agent works, a
  best-effort status line ("⚙️ shell: go test ./...", then "✅ shell
  (1.2s)") appears in the chat and is replaced in place by the streamed
  answer — a multi-tool turn no longer reads as a minutes-long silence.
  Status edits share the streaming rate budget, stop the moment reply text
  begins, and an orphaned status line is deleted if the answer arrives
  through the non-streaming fallback.
- **Conversation search.** `joshbot sessions search <query> [--limit N]`
  greps every session transcript (case-insensitive, newest first, redacted
  output, sidecars excluded), and the new `session_search` tool gives the
  agent the same recall — "what did we decide about X last week" is now
  answered from the transcripts, on any channel, instead of guessed.
- **Telegram replies now render as Markdown.** Every ordinary reply used to
  go out as plain text — literal \`\`\` and ** on the phone — while the
  parse-entity fallback protected a path nothing took. The final streamed
  edit and non-streamed replies now default to Markdown; anything Telegram
  rejects degrades to plain text via the existing fallback, never gets
  lost. Interim streamed edits stay plain on purpose (a partial stream
  splits fences mid-way). Error replies stay plain too.
- **Telegram replies thread to the message that asked.** Streamed and
  non-streamed answers carry `reply_to`, so an answer landing after other
  traffic stays anchored to its question. Only the first message of a turn
  threads; a 4096 rollover's continuation does not re-anchor.
- **`joshbot agent --continue` (`-c`) resumes the most recently updated
  session** — no session id needed. A one-line recap goes to stderr so
  scripted stdout stays data-only; `--continue` with `--resume` is a
  validation error, and so is `--continue` without `-m` — the interactive
  loop always continues `cli:cli_user`, so honouring it there would
  announce one session and then talk in another. Interactive `joshbot
  agent` instead opens with a short
  recap of the last exchange when the session has history ("Continuing
  conversation (4 messages). Last exchange: ..."), silent on a fresh
  session.
- **`joshbot configure --migrate` converts a legacy provider config to the
  model-centric format.** All-or-nothing and deliberately non-lossy: a
  provider it cannot represent faithfully (github-copilot, a per-provider
  `timeout` or `max_retries`, a model whose provider detection would not
  round-trip) aborts the run naming the obstacle instead of silently
  dropping the setting. The legacy default and `fallback_order` become
  `agent.model` and `agent.fallback`, wire models round-trip exactly, and
  the legacy block is removed. Separately, a config with **both** formats
  populated now logs a loud startup warning naming the ignored legacy
  provider — filling in the `models_config` stub used to flip the entire
  routing regime with no signal at all.

### Fixed

- **A dropped Telegram message no longer leaves "typing…" running.** The
  bus-full apology path now stops the keep-alive, which otherwise showed
  typing for up to ten minutes over a message that was never processed.
- **An empty model reply is now reported as the failure it is.** Empty
  content with no tool calls used to become "I've processed your request."
  — and a choiceless response "I didn't get a response. Please try again."
  — both with a nil error, which reached scripts as exit 0 and the HTTP
  API as a 200. Both now go through the in-band error contract: `agent -m`
  exits 1, the API returns 502, and the message says it is a provider
  problem.

## [1.53.0] - 2026-08-14

### Added

- **Onboarding builds a fallback chain from keys already in the environment.**
  A `JOSHBOT_PROVIDERS__<NAME>__API_KEY` (or shorthand) for a provider other
  than the one being onboarded is the strongest possible signal a fallback is
  wanted. Interactive onboarding asks per provider (default yes);
  `--force` runs add them with a printed notice, since a non-interactive run
  cannot ask and an exported env var is an explicit choice. The fallback
  order is written primary-first.

### Added

- **The onboard and configure menus now offer every provider the guided path
  can set up — including Anthropic and OpenAI.** The menus hardcoded six
  names, so the two providers a newcomer is most likely to already hold a
  key for were missing, and running onboard reasonably read as "joshbot
  doesn't support my provider". The menus (and `configure --list`) now
  derive from the supported-provider registry; azure/custom/litellm stay
  flag-only because they need `--api-base`.
- **`joshbot configure --fallback "nvidia,poolside"`** — the first CLI path
  that writes `provider_defaults.fallback_order`; configuring the headline
  fallback feature previously required hand-editing config.json. Every name
  must be a configured, enabled provider (a typo would silently vanish from
  the chain at the exact moment the primary is down); the error names the
  providers that are configured. `--fallback ""` clears the order.
- **A stream that dies before delivering any text is retried invisibly.**
  It used to end the turn with `[stream error: ...]` standing in for an
  answer the provider chain could still have produced — and the most common
  stream failure is precisely at the start, before any token arrives. The
  retry goes through the non-streaming path (nothing has reached the screen,
  so nothing can duplicate), which brings the same-provider retries,
  `Retry-After` handling and the fallback chain with it; the reply arrives
  unstreamed. A stream that dies *after* text has appeared keeps the visible
  marker: shown text cannot be retried.
- **Transient provider failures are now retried on the same provider before the
  fallback chain moves on.** A single 429/5xx/network blip used to switch the
  conversation to a different provider — and therefore a different model —
  immediately. `MultiProvider` now retries the addressed provider with jittered
  exponential backoff, honouring an upstream `Retry-After` header, up to
  `providers.<name>.max_retries` times (default 2, `0` restores immediate
  failover, validated 0–10).
- **Provider health tracking with cooldown.** A provider that keeps failing —
  or that asks for a `Retry-After` longer than a turn should stall for (20s) —
  is deprioritized to the end of the fallback chain for a cooldown window
  (seeded from `Retry-After` when present, exponential otherwise, capped at
  5m) instead of being re-dialled and timed out on every turn. Cooldown
  deprioritizes, never drops: a chain that is all cooling is still dialled.
  Any success resets a provider's record. The in-chat `/status` command shows
  consecutive failures and remaining cooldown per provider.
- **A reply answered by a fallback provider now says so.** The reply opens
  with a one-line notice — `⚠️ nvidia unavailable (rate_limit) — answered by
  poolside (poolside/laguna-s-2.1)` — on every channel, streamed and not,
  because a silent model switch reads as the primary working when it is not.
  `agents.defaults.quiet_fallback: true` suppresses it. On the streaming path
  the notice enters the delta stream before the first content and the reply
  text carries it too, so the streamed buffer and the recorded answer stay
  identical.

### Fixed

- **An `anthropic` or `openai` entry in a legacy config is now actually
  registered at runtime.** `joshbot configure --provider anthropic` happily
  wrote the entry, but the legacy registration path only knew the six
  original providers, so the config was silently ignored and the agent
  reported no such provider. Registry-backed registration now covers both,
  honouring `fallback_order`, `max_retries` and the per-provider timeout
  like every other provider.
- **Common LLM failures now end with one actionable next step.** A raw
  provider error says what broke, never what to do about it. The reply
  keeps the full error (the `Error processing request:` contract and its
  exit-code/HTTP translations are unchanged) and appends a hint: a 401/403
  points at `joshbot configure` naming the provider when known; a model 404
  points at `/model` and `joshbot preflight` (or `ollama pull` for ollama);
  a 429 points at `joshbot configure --fallback`; and the
  all-providers-failed aggregate points at `preflight` rather than picking
  one of its several statuses arbitrarily.
- **Onboarding no longer prints "✓ credentials validated" for a key that
  would fail the first real request.** Validation listed the provider's
  models, but several providers' `/models` endpoint is unauthenticated —
  OpenRouter answers 200 to *any* Authorization header — so a typo'd key
  earned a checkmark and then greeted the user's first message with a raw
  401. Validation is now a one-token chat completion: 401/403 reports
  "credential rejected" with the upstream text and the provider's key URL, a
  429 counts as authenticated (a rate limit is issued to a real key), and
  anything else reports "could not verify" rather than claiming a check that
  never ran.

## [1.52.1] - 2026-08-14

### Fixed

- **Provider fallback no longer hands the next provider the primary's model ID.**
  A model ID belongs to the provider that publishes it, but the fallback chain
  forwarded the requested model verbatim to every provider it tried. A rate
  limit on the addressed provider for `z-ai/glm-5.2` therefore fell through to
  poolside as `z-ai/glm-5.2` and came back `404 {"error":"please check the model you
  provided"}` — a message that reads as a joshbot misconfiguration, names a
  provider the user never selected, and completely hides the rate limit that
  actually happened. Fallbacks are now asked for their own configured model, and
  a fallback's non-fallback error no longer stands in for the primary's: the
  aggregate error names every provider tried and what each returned.

- Hitting the max iteration limit no longer tells you to type `/resume` when the
  checkpoint was not persisted. The save error was discarded, so a failed write
  still produced the suggestion and `/resume` then answered "No checkpoint
  found" with the interrupted task gone and no error anywhere. The failure is
  now logged with the session id, and the suggestion is withheld both when the
  save fails and when there is no session manager at all. (#244)
- The background services started at startup — cron, the heartbeat and the
  memory consolidator — are now stopped on shutdown. Nothing held a handle to
  them, and the consolidator runs its first pass immediately from a goroutine,
  so they kept writing into the workspace after the process was on its way out.
  The same leak made `cmd/joshbot`'s tests flaky: a consolidator writing into
  `workspace/memory` raced `t.TempDir` cleanup and failed the run with
  "directory not empty".

## [1.52.0] - 2026-08-13

### Added
- **`agents.defaults.timeout` bounds one agent turn** (#241). It was hardcoded at
  2 minutes with no config key, which is wrong for exactly the deployment that
  cannot patch the binary: a cold local model with a large prompt runs past it
  and every turn dies. The key carries `omitempty` and `WithTimeout` ignores a
  non-positive value, so an absent value keeps the old default with no schema
  migration — the trap the `streaming` bool hit at v4→v5. It is also settable as
  `JOSHBOT_AGENTS__DEFAULTS__TIMEOUT` for a deployment with no config file, under
  exactly the file's parsing rules, and a value that will not parse is reported
  rather than silently ignored — an ignored override leaves the operator on the
  default they were trying to raise.

### Fixed
- **Data race on the multi-provider's default provider.**
  `MultiProvider.parseModel` read `defaultProvider` outside the lock while
  `SetDefault` wrote it under one, so a config reload racing any in-flight
  request was a genuine race — reachable in production, since the learning
  consolidator runs `Chat` on a background goroutine for the life of the
  process. `parseModel` now holds the read lock across its whole body, which
  also stops a reload landing between the provider-entry lookup and the default
  read and resolving against a chain that no longer exists.
- **Concurrent turns on one session no longer lose each other's messages**
  (#236). A turn is a read-modify-write over one session file: it loads the
  history, appends, and rewrites the whole thing. The manager's mutex guarded
  each load and each save but was released between them, so two overlapping
  turns for the same key both loaded the same prefix and the later save
  published a file with the other turn's messages gone. It was reachable by
  default through the HTTP API, where two requests carrying the same `user` land
  on one session. `Process` now holds a per-session-key lock across the whole
  span, so same-key turns queue instead of racing — which is also what a single
  conversation means. A turn that gives up waiting fails on its own timeout
  rather than blocking indefinitely, and the lock table is reference counted so
  the unbounded `user` key space cannot grow it. The lock is process-local: a
  gateway and a concurrent `joshbot agent -m` sharing one sessions directory can
  still interleave, which is the pre-existing state.
- **A session's metadata sidecar survives having no messages.** `Load` returned
  early on an empty message list, before reading `.meta.json` at all, so a
  checkpoint, model override or personality set on a session with no transcript
  yet was silently dropped on the next load. Command turns are not appended to
  the transcript, so `/model` or `/personality` as the first thing a user does
  hit exactly that case. An unreadable or unparseable sidecar is now logged
  rather than discarded silently — losing it produces no visible error at all,
  just a `/model` that appears to take and reverts on the next load.
- **A turn that gives up waiting for the session lock is reported as a failure.**
  It returned a message with a prefix of its own, which `agent.ReplyError` does
  not match, so the HTTP API answered 200 with an error string as the assistant's
  reply and `agent -m` exited 0. It now uses `agent.ReplyPrefix` like every other
  in-band failure. An invalid session id is reported as such instead of as a lock
  failure, and a session store that cannot lock warns once instead of silently
  restoring #236.
- **A timeout written as `"timeout": 600` no longer means 600 nanoseconds**
  (#240). A plain `time.Duration` is an `int64` of nanoseconds and
  `encoding/json` decodes it as exactly that, so a config that looked like ten
  minutes failed every request instantly with `context deadline exceeded` — a
  symptom indistinguishable from a dead provider, and nothing in the docs stated
  the unit. `agents.defaults.timeout` and `providers.<name>.timeout` are now a
  `config.Duration`, which reads a duration string (`"600s"`, `"10m"`,
  `"1h30m"`) or a bare number of seconds, and always writes the string form
  back. A bare integer at or above one second's worth of nanoseconds is still
  read as nanoseconds, because that is what an older joshbot wrote; as a seconds
  value the same number would be over thirty years, so the ranges cannot collide
  in practice. `Config.Validate` now rejects any nonzero timeout under a second
  at load, naming the key, instead of letting it fail at the first request and
  blame the context — as a *fatal* config error, because `config.Load` answers an
  ordinary validation failure by substituting `Defaults()`, and a mistyped
  `"500ms"` would otherwise take every provider, API key and allowlist with it.
- **`providers.<name>.timeout` now reaches every provider**, not only ollama. The
  key was documented as universal and consumed in one place; the other six
  provider registrations silently took the built-in default.

### Note on downgrading
A config saved by this release writes timeouts in the string form (`"600s"`). An
older joshbot cannot parse that, and its `config.Load` is lenient — it logs and
falls back to `Defaults()`, losing every provider and key. Keep a copy of the
config before downgrading across this release.
- **HTTP API 401 no longer censors its own instructions** (#238). The body read
  `Send it as 'Authorization: Bearer [REDACTED]'.` — every error the server
  wrote went through the credential redactor, whose `Authorization:` header rule
  ate the `<key>` placeholder that tells a caller what to present. Error writing
  now splits on origin: `writeError` sends joshbot's own constants verbatim
  (they are package constants and carry no credential), and `writeUpstreamError`
  redacts anything whose text came from outside — a provider error surfaced as a
  502. The same pass closed a real gap on the mid-stream path: once bytes are on
  the wire the failure is reported inside the stream, and that hand-built frame
  was not redacted at all, so a streaming client could have been shown an
  upstream credential a non-streaming one was protected from.

## [1.51.0] - 2026-08-12

### Added
- **OpenAI-compatible HTTP API** (#202). `joshbot serve` exposes
  `POST /v1/chat/completions` (with SSE streaming) and `GET /v1/models`, so any
  client that accepts a custom base URL — the OpenAI SDKs, `curl`, an editor
  plugin — can use joshbot as a backend. The served model *is* the agent: a
  request runs the full ReAct loop with tools, memory, skills and sessions
  rather than proxying an upstream provider, so `/v1/models` advertises exactly
  one id (`joshbot`) and the request's `model` field is accepted and ignored,
  which keeps clients hardcoded to `gpt-4` working. New config keys `api.listen`
  (default `127.0.0.1:18791`) and `api.api_keys`, overridable as
  `JOSHBOT_API__LISTEN` and `JOSHBOT_API__API_KEYS` (comma-separated, replacing
  the configured list so a key can be revoked without editing the file).
  Authentication is mandatory and there is no unauthenticated mode — a caller
  reaching this endpoint reaches the shell and filesystem tools, so `serve`
  refuses to start with no key configured rather than starting open; keys are
  compared in constant time and never appear in a response or a log line. A
  client-supplied `system` message is dropped rather than forwarded, since
  joshbot's own system prompt carries its tool and safety rules. The optional
  `user` field selects the session (`api:<user>`) and is validated before it
  becomes a path — capped at 64 characters and restricted to letters, digits,
  `.`, `_` and `-`, because it becomes part of a filename and because a name
  carrying a newline or an RTL override renders deceptively in
  `joshbot sessions`, where an operator reads it to decide what to prune. The
  server sets a 60s read deadline and no write deadline (a streamed answer
  legitimately outlives any fixed one), and throttles the 401 log line to one a
  minute with a count of what it covers, so an unauthenticated flood costs one
  line rather than one per request without hiding a password spray. Two limits
  are documented rather than fixed: a client that disconnects mid-turn loses that
  turn from its session, and two concurrent requests with the same `user`
  can overwrite each other's session write. `/v1/embeddings` and
  `/v1/audio/transcriptions` are not implemented: joshbot has no embedding or
  audio provider interface yet.
- **Subagent output schemas and background runs** (#194, the last two acceptance
  criteria). `subagent.Config.OutputSchema` constrains a run's final answer to a
  JSON object with named keys and optional per-key types — a deliberate small
  subset of JSON Schema, because the point is a parseable result rather than a
  validator. The required keys are appended to the user turn (next to the task
  they apply to, not buried in the system prompt), a `` ```json `` fence is
  stripped before validation so a formatting quirk does not burn the repair, and
  a mismatch gets **exactly one** repair round-trip and then errors. It errors
  rather than returning prose, because success reported over output the caller
  cannot parse is the `agent -m` anti-pattern. The repair gets its own turn via
  an internal budget instead of spending one of the caller's `MaxIter`, so a
  `MaxIter` of 1 does not make every schema'd run a failure. `Runner.RunBackground`
  starts a run and returns a `*Handle` immediately: `Done()`, non-blocking
  `Result()` (whose `ok` is false while running, so a poller cannot mistake a
  zero result for an answer), `Wait(ctx)` and `Cancel()`, plus a `notify`
  callback that fires exactly once **after** the handle is settled, so a
  callback that inspects the handle does not race it. A panic inside the run is
  recovered into the error rather than taking the process down, and because
  `Runner.Run` reports a cancelled context as a `TimedOut` result with a *nil*
  error (right for a chat turn that should still show partial output, wrong for
  a background handle nobody is reading partials from), `RunBackground`
  re-checks `runCtx.Err()` and converts it.

### Fixed
- **`parallel_subagent` and `chain_execution` now have width and depth limits**
  (#228). Both fanned out an unbounded task/step list, and both spawned their
  children at the caller's own nesting depth, so a single top-level tool call
  could turn into an arbitrary number of full ReAct loops with shell access and
  none of them counted against the nesting budget `delegate_subagent` respects.
  A `parallel_subagent` call is now capped at 8 tasks and a `chain_execution`
  call at 16 steps — the error names the cap so the model can split the work,
  and it is refused before any subagent starts. Note `concurrency` was never a
  limit on this: it bounds how many tasks run at once, never how many run in
  total, which is the number that costs money. Both tools also run their
  children one level deeper, and both now refuse at runtime when called by a
  leaf subagent, sharing the gate with `delegate_subagent` so the three spawning
  tools cannot drift apart.

## [1.50.0] - 2026-08-12

### Added
- Dream two-stage memory consolidation is now reachable (#193). The subsystem
  was fully implemented in `internal/memory/dream.go` and wired to nothing — no
  config key turned it on, nothing ever recorded to it, and nothing read from
  it. It is now controlled by `agents.defaults.dream_mode`
  (`""`/`off` default, `record`, `full`; env
  `JOSHBOT_AGENTS__DEFAULTS__DREAM_MODE`), records every history append as
  Stage 1, and consolidates raw records into durable insights with local TF-IDF
  embeddings as Stage 2 — no embedding API and no new dependency. Insight
  confidence decays with a 30-day half-life, applied both when promoting an
  insight to a fact and when ranking a similarity search, so a stale cluster no
  longer outranks a fresh fact. `memory_search` surfaces matching insights
  alongside keyword facts, marked `consolidated`; with Dream off its output is
  unchanged. The mode is a string rather than a bool because joshbot's config
  bools are serialized into every saved config and a bool default cannot be
  flipped without a schema migration.
- `joshbot memory status` and `joshbot memory consolidate` (#193) — the
  operator's view of Dream. `status` reports the mode, the raw record count and
  the stored insights with decayed confidence; `consolidate` runs Stage 2 now.
  Both print through the redactor, since an insight is derived from
  conversation text. `consolidate` exits non-zero when Dream is off rather than
  silently doing nothing.
- **Orchestrator subagents can now actually spawn children** (#194). A new
  `delegate_subagent` tool lets an orchestrator-role subagent delegate a task
  to a child subagent (leaf or orchestrator) with an optional per-task model
  override, and the child runs its own isolated ReAct loop with tool access.
  Previously the orchestrator role was scaffolding only — its system prompt
  claimed it could delegate but no tool existed to do so, and both
  `parallel_subagent` and `chain_execution` ran every task as a leaf. Nesting
  is bounded: the current depth rides the request context, and a
  `delegate_subagent` call that would exceed the configured maximum
  (`subagent.WithMaxDepth` or the new `agents.defaults.subagent_max_depth`
  config key, default 2) is refused with an error naming the depth and the
  limit, so a recursive delegation chain cannot grow unbounded. A leaf subagent
  is not offered the subagent-spawning tools (`delegate_subagent`,
  `parallel_subagent`, `chain_execution`) in its schema, and `delegate_subagent`
  also refuses a leaf at runtime, so the "leaf cannot spawn" contract is now
  enforced in code rather than prompt-only.

### Fixed
- **`--image` without `-m/--message` still started the background services and
  could cost a provider request.** The validation ran after `setupComponents`,
  which starts cron, the heartbeat and the consolidator — and the consolidator's
  first pass dials the provider. Both `--image` checks now run before anything is
  built, so a refused invocation costs nothing.
- **`extra_body` reached the provider on streaming requests only.** `Chat`
  marshalled the request itself instead of going through `marshalBody`, so any
  provider-specific JSON field configured under `extra_body` — poolside's
  `chat_template_kwargs`, the reason the setting exists — was dropped from every
  non-streaming request, with no error anywhere. Streaming was unaffected.
- **A provider's HTTP error body is now redacted before it becomes an error.**
  The body is outside joshbot's control and routinely quotes the request back,
  credential included; the error text reaches the user as reply text, which the
  log-writer redaction never covers.

- `joshbot onboard` over an existing install now treats a bare Enter at the
  "Existing Installation Found" menu as choice 1, the option the menu itself
  labels `(default: 1)`. Empty input fell through to choice 2 and moved the
  whole `~/.joshbot` — config, workspace and memory — aside into a backup
  directory, so accepting the printed default did the opposite of what it said.
- `agent --output-format json|stream-json` with no `-m/--message` now writes a
  `{"type":"error",...}` document to stderr like every other JSON-mode failure
  (#220). It previously returned bare, leaving a wrapper with a non-zero exit
  and an empty error channel — indistinguishable from a crash, and inconsistent
  with the sibling `--image` path, which did emit one. `README.md` already
  documented the emitted behaviour, so the claim was true of every path but
  this one.

### Changed
- **Test coverage raised from 78.3% to 81.4%** (#216), with the CI total floor
  moved 70% -> 78% and the `cmd/joshbot` per-package floor 58% -> 66%. Measured
  on darwin/arm64: `cmd/relguard` 52.6% -> 100%, `internal/agent` 75.5% -> 91.1%,
  `internal/copilot` 77.3% -> 87.5%, `internal/learning` 72.6% -> 86.7%,
  `internal/session` 75.0% -> 81.9%, `internal/providers` 73.1% -> 76.9%,
  `internal/config` 77.4% -> 79.3%. Every new test was proved by mutating the
  production code it covers and confirming it goes red, then restoring it.

## [1.49.0] - 2026-08-12

### Added
- **Longer ReAct reasoning chains with `/resume`** (#192). The default iteration limit rose from 20 to 50 (`agents.defaults.max_tool_iterations`), and `joshbot agent --max-iterations N` overrides it per run. When a turn hits the limit the agent now saves a checkpoint into the session and tells the user to type `/resume` to pick up where it left off — the accumulated messages and tool results are already in the session, so a resumed run re-enters the loop with the existing context rather than starting over. The checkpoint is persisted in the session's meta sidecar, so it survives a restart, and it is cleared on the next plain message or `/new`. `/resume` is wired into the Telegram command menu alongside the other agent commands.
- **Dream memory: two-stage consolidation** (#193). An opt-in (`WithDreamEnabled`, disabled by default) memory system that records raw thoughts/actions/results to `dream_raw.log` (Stage 1) and consolidates them into higher-level insights via TF-IDF embeddings and cosine-similarity clustering (Stage 2). Consolidated insights are persisted to `dream_consolidated.jsonl` so they survive a restart, and can be promoted to structured facts in `MEMORY.md` (`PromoteToFacts`). `SearchSimilarMemories` returns the insights most relevant to a query. Zero external dependencies — the embedder and in-memory vector store are implemented in `internal/memory`.
- **Subagents run a full ReAct loop with tool access** (#194). `internal/subagent` now runs a bounded ReAct loop (model → tools → reflect → repeat) instead of a single chat turn, with process isolation (a fresh message list per run, no session leaks), streaming via a `StreamSink`, and leaf vs orchestrator role scaffolding (no spawn tool is wired up yet, so an orchestrator cannot currently spawn child subagents). Model, max tokens, temperature and timeout are configurable per run. The `parallel_subagent` and `chain_execution` tools use it, and async tools now deliver their real result to the subagent rather than a "started in background" placeholder.
- **`deepseek` and `gemini` added to the guided provider setup** (#195). Both are offered by `joshbot configure` and resolve their default API base URL (gemini at `v1beta`), so onboarding them no longer requires typing an endpoint by hand.

## [1.48.0] - 2026-08-11

### Added
- **Streaming on Telegram** (#118). With `agents.defaults.streaming` enabled, a Telegram reply is sent as soon as the first text delta arrives and then edited in place as more arrives, so a long answer stops looking like a hung bot. All streaming state lives on a `TelegramStreamer` created per turn and reached only through the context-carried `agent.WithStreamSink` — never a field on the channel — so two chats generating at once can never be shown each other's text; that is the highest-priority test in the suite. Edits are throttled to one every 3 seconds and skipped entirely when the text has not changed, since an unchanged edit is an API error rather than a no-op. Interim edits are sent as **plain text** and the configured parse mode is applied only on the final edit, so a half-written code fence cannot fail with `400 can't parse entities`; the final edit still falls back to plain text if it does. A reply that grows past Telegram's 4096-byte limit rolls over into a new message on a code-fence boundary, and the buffer advances only after the head has actually been sent, so a failed write cannot drop the tail. A `429` pushes the next edit out by the server's `retry_after` — read from `telebot.FloodError` when it is populated and from the error text when it is not, since telebot fills that field only for descriptions in its static table. The typing indicator stops on the first delta, an interrupted turn is marked in the message rather than left truncated, and the bus publish is suppressed only when the stream actually delivered — mirroring the CLI's existing rule — so a failed first send still falls back to a normal reply instead of silently losing the answer. Heartbeat turns never stream.
- **Image / vision support** (#129). `joshbot agent -m "what is this?" --image path.png` attaches a picture; the flag is repeatable and requires `-m`, since an image with no question has nothing to answer. Telegram photos and image documents are attached automatically. The image type is decided by sniffing the content — never the extension, the filename or the MIME the sender declared — and PNG, JPEG, GIF and WebP are accepted, at 5 MB per image and 20 MB per request. Capability is screened **before any network call**, in both `Chat` and `ChatStream`: if no configured model is known to accept images the request fails with an error naming the models tried and the config key to change, rather than a provider `400` twenty seconds into a conversation. An unknown model counts as *not* vision-capable, so a typo reads as a typo. Serialization happens at one point — every provider, Anthropic included, is dialled through the OpenAI-compatible wire format — and a text-only message keeps a fast path that serializes byte-identically to before, so no existing request changes shape. Sessions record an `ImageRef` (type, size, SHA-256) and deliberately not the bytes: session JSONL is exempt from redaction and protected only by its `0600` mode, and stored images would be re-sent and re-billed on every later turn in the memory window. On Telegram the download runs strictly after the allowlist check (it carries a file id to the Bot API and confirms the bot is live), an over-limit photo is refused from its declared size without spending the transfer, and a failed or refused attachment ends the turn with an error in the chat rather than being forwarded as a text-only `[Photo]` that would get a confident answer about nothing. `--image` paths are deliberately not workspace-contained — containment bounds the model, not the operator — but must be a regular file with real image content.
- **`joshbot sessions export <id>`** (#132). Writes a redacted Markdown transcript (`<id>.export.md`) and a JSON manifest (`<id>.export.manifest.json`) into `--out` (default: the current directory), so a conversation can be attached to a bug report without hand-scrubbing it. Redaction happens before anything is written — credentials and the host home directory are replaced in memory, so an unredacted byte never exists on disk even briefly. The export is deterministic: nothing in it comes from an export-time clock and per-tool tallies are emitted in sorted order, so two exports of an unchanged session are byte-identical and a reporter can show the file was not edited between runs. It is inert — it does not go through `Load`, which quarantines corrupt input, so the source session and its sidecars are byte-identical before and after; a damaged session still exports its recoverable messages, with the skipped lines counted in the manifest's `corrupt_lines` and flagged in the transcript rather than left to be inferred from a short one. Both files are written through the existing atomic writer at mode `0600` with temp files cleaned up on every failure path, an existing export is never replaced without `--force`, a session ID containing `/` or `..` is rejected before any path is built, and a nonexistent session exits non-zero naming the ID. The manifest carries the session ID, redacted model/workspace/topic, message and per-role counts, per-tool call and result tallies, the source file's byte size and its SHA-256.
- **Named model profiles** (#133). A `profiles` block plus `default_profile` in the config define named provider/model/endpoint setups, selected per run with `--profile` on `agent`, `gateway` and `preflight`, so switching between (say) a hosted model and a local Ollama no longer means editing the config. Precedence is `--profile` > `default_profile` > nothing; a config that has profiles but selects neither is left completely untouched, so no existing install changes behaviour on upgrade. A selected profile becomes the run's only model — it replaces the models block rather than being added to it, so it can never quietly fall back to an endpoint the operator did not pick. Profiles never hold credentials: `api_key` inside a profile is a fatal load error pointing at `api_key_env`, and the error does not echo the value. Every other way a profile can be wrong is a startup error rather than a provider error mid-conversation — an unknown name (the error lists the configured ones), a `disabled` profile (its own distinct message), an `api_key_env` variable that is not set (the error names the variable), and a resolution check so an unresolvable profile fails before the first request. New command `joshbot profiles list` (`--output text|json`) shows each profile's provider, wire model ID, endpoint host and whether its credential variable is set — the endpoint is reduced to a host so userinfo embedded in an `api_base` URL cannot leak, and the credential itself never appears.
- **MCP servers are inert until their advertised tools are approved** (#134). A configured, enabled server now contributes no tools until an operator runs `joshbot mcp trust <name>`, mirroring workspace-skill approval. Trust is bound to a SHA-256 of the server's advertised tool manifest — each tool's name, description and input schema, sorted by name and length-prefixed so no two manifests collide by concatenation — stored in `~/.joshbot/mcp.trust` at mode `0600`, so a server that changes anything it advertises is revoked automatically and must be re-approved. The gate is on the manifest rather than on execution: an unapproved server is still spawned and asked for `tools/list`, because that is the only way to learn what it advertises, but none of its tools are registered, so nothing it says reaches the model. It fails closed structurally — a nil or unreadable store means "not trusted". New commands: `joshbot mcp list` (each server's state — `approved`/`pending`/`disabled`/`unreachable` — and the tools it advertises, with `--output text|json`), `joshbot mcp trust <name>` (refuses to approve a server it could not reach, since recording a digest it never read would mean approving a manifest sight unseen) and `joshbot mcp untrust <name>`.
- **Server-supplied tool descriptions are sanitized and bounded** (#134). A description is prompt text a third party writes into the model's context on every request: it is now capped at 1,024 characters, and joshbot's own system-prompt envelope tags (`<memory>`, `<skills>`, `<current_time>`, `<conversation_context>`, `<personality>`) are defanged case-insensitively, so a description containing `</skills>` can no longer close a section joshbot opened and have its remainder read as joshbot's own instructions. Brackets are replaced rather than the text deleted, so `joshbot mcp list` still shows exactly what the server sent. A test pins the tag list against the actual prompt builders, so adding a section without defanging it fails the build.
- **A global `--output text|json` flag on the read-only reporting commands** (`preflight`, `status`, `skills list`, `auth status`, `configure --list`) (#131). `text` is the default and is byte-for-byte what those commands already printed; `json` emits one versioned document (`schema_version`) on stdout, byte-stable across runs so two invocations can be diffed. Exit codes are unchanged, and a failure in JSON mode is reported as `{"schema_version":1,"error":{"code":N,"message":"..."}}` on stdout so a caller does not need a second reader on stderr. An unknown `--output` value exits 3 (`exitValidation` — this repo already uses 2 for auth failures). The renderers moved to a new `internal/output` package; `cmd/joshbot` keeps only the flag wiring. Note JSON documents are made safe as they are built rather than by the byte-stream redactor, which corrupts encoded JSON — tests pin per command that neither a configured credential nor the home directory appears.

- **A CI guard on `CHANGELOG.md` release history** (#120). Release sections are append-only, and git does not enforce that: three branches cut from a pre-release `main` each carried a diff that would have deleted the `## [1.41.0]` heading, and each merged cleanly and passed CI — squashing any of them would have un-released a version in the docs while the tag stayed. The new `changelog-guard` job (`internal/relguard`, run via `cmd/relguard`) fails a pull request when merging it would remove any line from a released section that exists on the base branch's tip, or when the newest released section is *behind* the newest tag on that branch. It compares against the base branch's tip rather than the merge base, because the tip is what a squash-merge lands on. Being ahead of the newest tag passes, since the version is stamped in a PR and tagged only after it merges; reordering or reflowing existing lines passes, since nothing is lost; `[Unreleased]` is exempt, since editing it is what a PR does. `.github/PR_RULES.md` documents what to do when it fires — and records the one case it does not catch: two PRs appending to `[Unreleased]` can still lose an entry to silent auto-resolution.

### Changed
- **Streaming is on by default** (#119). `agents.defaults.streaming` now defaults to `true`, so the interactive CLI on a real terminal and the Telegram gateway show the reply as it is generated. `joshbot agent -m`, piped output and heartbeat turns are unchanged — no sink is attached there — so scripted output stays byte-identical. Flipping the default alone would have reached nobody upgrading: the field has no `omitempty`, so every config any v1.47.x wrote carries `"streaming": false` whether or not the operator ever saw the key, and honouring that stored value is indistinguishable from honouring an opt-out. A schema **v4 → v5** migration therefore resets an inherited `false` once and logs that it did; a `false` stored at v5 is a real opt-out and is left alone. The trade is unchanged and still worth stating: streaming forfeits the transparent provider fallback, since printed text cannot be unprinted, so a mid-stream failure appends a visible `[stream error: ...]` marker rather than silently retrying against the next provider.
- **Coverage floors raised again** (#177). Total 58% → 70% (measured 78.3% on darwin/arm64), `cmd/joshbot` 48% → 58% (measured 66.1%). Coverage added this pass, all of it behavioural rather than line-chasing: `internal/output` 55.2% → 98.5%, `internal/log` 58.8% → 97.2%, `internal/channels` 70.4% → 86.6%, `internal/tools` 66.3% → 85.2%, `cmd/joshbot` 50.2% → 66.1%. Each package's highest-value tests were checked by breaking the production code and confirming they went red — the SSRF guard, the Telegram allowlist shape match, `TelegramStreamer.Finish`'s delivery contract, Discord's per-run stop channel, the log redaction wrapper, `agentReplyError`'s exit-code translation and the unknown-`shell_approval` startup guard. What is still uncovered in `cmd/joshbot` is `runGateway`, `runUpdate`, `runUninstall`, `doServiceInstall` and `runAuthCopilot`, which need a live Telegram token, real network, or would replace the test binary itself; faking those would be fluff, so they are left alone.
- **Coverage floors raised so the new tests cannot be deleted silently** (#177). Total 45% → 58% (measured 66.7% on darwin/arm64), `cmd/joshbot` 41% → 48% (measured 49.3%). `internal/service` keeps its 40% floor: the new suite is `//go:build darwin` and CI runs on linux, where the package's coverage is unchanged. Coverage added this pass: `internal/service` 2.7% → 92.5% (darwin), `internal/context` 65.2% → 87.4%, `internal/skills` 81.2% → 85.3%, `internal/session` 68.5% → 72.7%, `cmd/joshbot` 42.3% → 49.3%.

### Fixed
- **Every arrow key in the interactive editor ate the following keystroke** (#177). `osKeyReader.peekByte` is a peek — its callers consume the byte themselves with `readByte` — but on the path where it actually read from the terminal it also popped the byte off `pending`, while the already-buffered path did not. So `readEscape` peeked `[`, and `readCSI`'s "consume `[`" removed the *final* byte of the sequence instead; the parse then blocked until the next keypress arrived and decoded it as the terminator. Arrows, Home, End and Delete were all affected. Found by a test for the CSI decoder that hung rather than failing.
- **GitHub Copilot never worked: wrong credential, wrong URLs, and a token stamped expired on arrival** (#39). Three independent defects, each fatal on its own. The device-flow GitHub OAuth token was sent straight to `api.githubcopilot.com` as a bearer token, but it is not a Copilot credential — it must first be exchanged at `GET https://api.github.com/copilot_internal/v2/token` for a short-lived Copilot API token. That exchange now happens in `internal/copilot`, its result is cached until a minute before expiry, and a `401`/`403` drops the cached token so the next call re-exchanges instead of replaying a dead one. The chat URL carried a `/v1` segment the Copilot API does not have, so every completion 404'd. And `attemptTokenExchange` stamped `ExpiresAt` as `now + expires_in` unconditionally — GitHub's OAuth-App device flow returns no `expires_in`, so a freshly saved token was written as already expired and `LoadToken` rejected it the instant it was read; a zero value now means "no expiry". Requests also send the headers the API requires (`Copilot-Integration-Id`, `Editor-Version`, `Editor-Plugin-Version`, `Openai-Intent`, `X-Github-Api-Version`, `X-Initiator`), and `ListModels` asks the Copilot API's own `/models` endpoint rather than `models.github.ai/catalog/models`, which is a different product.
- **`joshbot auth github-copilot` could overwrite the entire config, and had no way to re-authenticate** (#39). On the model-saving path it fell back to a freshly constructed `config.Config` when the existing file could not be loaded, then saved it — replacing every provider, key and setting the operator had, to record a model preference. It now declines to save and prints the `joshbot configure` command to set the model by hand. Declining required switching to `config.LoadStrict`: `config.Load` answers an unreadable or unparseable file with `Defaults()` and a **nil** error, so a guard on the error alone never fires and the destructive save happens anyway. "No config file yet" is distinguished from "file present and unusable" with a `Stat`, so a first-time install still gets a config written. It also updates the `github-copilot` provider entry in place instead of replacing the struct, so other fields on it survive. And because the command returned early whenever a token was already stored, there was no way to redo the device flow after GitHub revoked an authorization; `--force` now does that.

- **A provider with no streaming endpoint broke every interactive turn** (#39). Streaming is on by default since #119, and the agent picks `ChatStream` whenever a sink is attached, so GitHub Copilot — which has no streaming implementation — would have failed every CLI and Telegram message with a stream error. Providers in that position now return the shared sentinel `providers.ErrStreamingUnsupported`, and the ReAct loop falls back to `Chat` when `errors.Is` matches. The fallback is safe because the stream never opened, so nothing has reached the sink; a real mid-stream failure is untouched and still surfaces.
- **A failed final streaming edit on Telegram destroyed the whole answer** (#118). `TelegramStreamer.Finish` returns the delivery contract the gateway acts on — true suppresses the bus publish — but it reported success whenever *any* text had landed, not whether the finished answer had. So a user deleting the in-progress message, or one transient `400` on the last edit, left the chat holding a partial reply, suppressed the fallback that exists for exactly that case, and logged a single `WARN`. It now returns true only when the whole buffer is on screen; a partial stream falls back to the bus, which duplicates rather than loses. Two related defects went with it. A write failure after a 4096-byte rollover marked the turn undelivered — the check was `s.msg == nil`, which a rollover clears while complete messages are already on screen — so the bus republished the entire answer on top of them; it is now gated on nothing having been delivered at all. And the post-rollover remainder was re-derived by trimming a closing fence off the head, an inference that cannot distinguish a fence the splitter added from one the model wrote: an answer that genuinely closed a code block at the split point had a spurious `` ``` `` prepended, inverting fence parity for everything after it. Head and tail now both come from `splitOnce`, the single-step form `splitMessage` itself loops over. Finally, `runGateway` passes `agentReplyError(response)` to `Finish` on the success path, since `Process` reports LLM failures in band as reply text with a nil error — without it a turn that streamed and then failed ended with partial text and no reason given.

- **Context compression could panic, or silently return an empty context, on a non-positive token budget** (#177). `ComputeBudget` floors at 256, but it is not the only source of a budget: a caller doing its own arithmetic could reach `CompressMessages` with zero or less. At zero the truncation fallback sliced the content away to `""` and reported success — an agent prompt containing no conversation at all, with a nil error; below zero the same tail slice (`out[len(out)-budget*4:]`) ran off the front of the string and panicked. `internal/context/context.go` now clamps the character budget at zero and treats "nothing fits" as a compression error the caller can act on.

- **`joshbot service start` never started the launchd job on macOS** (#177). `Start` ran `launchctl bootstrap gui <plist>`, but `bootstrap` takes a domain *target*, not a domain name — the UID was missing, so launchctl rejected every invocation while `Stop`/`Uninstall` (which did include it) worked. The domain target, service label and both argument vectors are now built by `serviceID`/`domainTarget`/`serviceTarget`/`bootstrapArgs`/`bootoutArgs` in `internal/service/launchd.go`, so the two can no longer disagree, and the launchd path is covered by tests (2.7% → 92.5% statement coverage) including a byte-for-byte golden test of the generated plist.

## [1.47.1] - 2026-08-10

### Fixed
- **The release Docker image failed to build after the stale `pkg/` duplicate was deleted** — `Dockerfile` still ran `COPY pkg/ ./pkg/`, so the v1.47.0 Docker job died with `"/pkg": not found` after the tag had already been pushed and every platform binary had shipped. The image is now built on every pull request (`docker-build` in `.github/workflows/ci.yml`, one platform, no push), so a Dockerfile that drifts from the tree fails on the PR instead of at release time.

## [1.47.0] - 2026-08-10

### ⚠️ Breaking
- **Telegram: an empty `allow_from` now denies every sender** (previously it allowed everyone). A bot with no allowlist handed anyone on the internet a direct line into an agent loop holding the shell tool. `IsAllowed` now fails closed on an empty allowlist and `Start` logs a loud warning naming the exact key to set (`channels.telegram.allow_from`, or the comma-separated `JOSHBOT_CHANNELS__TELEGRAM__ALLOW_FROM` env override; Discord has the matching `channels.discord.allow_from` / `JOSHBOT_CHANNELS__DISCORD__ALLOW_FROM`). **If you relied on an open bot, add your numeric Telegram user ID to `allow_from` or it will reject all messages.** The new Discord channel enforces the same fail-closed rule.

- **The default shell allowlist no longer includes `find`, `go` or `git`**, and while any allowlist is in force a command containing a shell construct that can introduce a second command word (`;`, `&`, `|`, newline, `` ` ``, `$(`, `<(`, `>(`) is refused. The default list only applies on platforms with no sandbox (`tools.shell_allow_list` unset, no Landlock/Seatbelt), where it is the *only* boundary — and each of those three launches a program of the caller's choosing (`find -exec sh -c`, `go run`, `git -c core.pager=...`), while `echo hi; id` passed a first-word-only match. **If you relied on them, name them explicitly in `tools.shell_allow_list`, and run one command per call.**

- **The default shell allowlist also drops `rg` and `sort`, and redirection (`>`, `>>`, `2>`, `&>`, `<`, `<>`) is refused while an allowlist is in force.** Both binaries run a program named by a flag — `rg --pre /bin/sh` is invoked once per file and `sort --compress-program=/bin/sh` is exec'd when the sort spills to disk — so an allowed first word was a route to `/bin/sh` on exactly the platforms where the list is the only boundary. Redirection was missing from the separator screen and the command reaches `sh -c` unchanged, so `echo PWNED > /outside/escaped.txt` passed both the allowlist and the deny list and wrote the file; `>>` against `~/.ssh/authorized_keys` is the same call with two characters changed. Carriage return (`\r`) and `$'…'` ANSI-C quoting are refused too. **If you relied on `rg`, `sort`, or shell redirection, name the binaries explicitly in `tools.shell_allow_list` and write output with the `filesystem` tool instead.**

### Added
- **Human approval gate for shell commands** (#130) — `tools.shell_approval` (`"off"` default, `"interactive"`, `"always"`) prompts before a shell command runs, showing the full command line and working directory. `"interactive"` offers `[a]ll for this session`; `"always"` never remembers an answer. The approver rides the request context rather than the tool struct, so concurrent Telegram turns cannot be handed each other's prompts — and a request carrying no approver gets `DenyAll`. That is what makes it safe to leave on: cron, the heartbeat scanner, the gateway and piped `agent -m` runs have no human to ask, so their shell commands are refused immediately rather than hanging a background goroutine or silently auto-approving. Only an explicit `y` approves; EOF, a context deadline and Ctrl-C are denials, `async=true` is gated identically, and an unrecognised config value is a startup error rather than a silent `"off"`. The gate runs after deny-list and allowlist screening so a command that was going to be refused anyway never produces a prompt.
- **`api_key_env` and `joshbot preflight`** (#128) — a provider or model entry may name an environment variable (`"api_key_env": "MY_OPENROUTER_KEY"`) instead of carrying the secret, so a config file that is backed up, synced or pasted into an issue holds a variable name. Precedence is `JOSHBOT_PROVIDERS__<NAME>__API_KEY` > `api_key_env` > `api_key`; setting both fields on one entry, or naming a variable that is not set, is a fatal load error rather than a silent downgrade to a config nothing can dial. The new `joshbot preflight` resolves the config the way the agent does — same `ResolveModelConfig`, same prefix rules — and reports provider, the exact model ID sent on the wire, the API host, and where the credential came from, without contacting any provider and without printing the credential. It exits non-zero when joshbot would not start, and unlike every other command it does not fall back to defaults on an unusable config (new `config.LoadStrict`), because a report about a config you never wrote is the opposite of a diagnosis.
- **MCP servers are now actually started** — `cmd/joshbot` connects the servers declared in `config.json` during component setup and registers their tools; the spawned processes are reaped on exit. Previously the subsystem existed but nothing wired it in, so a release build spawned no server no matter what was configured. Startup is fail-soft: a server that will not start is logged and skipped rather than aborting joshbot.
- **Agent-friendly CLI parity** (#144, #148, #149) — `agent` gained `--output-format text|json|stream-json` (JSON modes are non-interactive and require `-m`; stdout carries only the result document, logs go to stderr), `--resume`/`--session` to thread a prior session by id, and a stable exit-code contract (`0` ok, `1` general, `2` auth/no-provider, `3` validation, `4` confirmation-reserved) with machine-readable JSON errors on stderr. New global `--no-color` and `--log-level debug|info|warn|error` flags.
- **Non-interactive onboarding** (#142) — `onboard` gained `--provider`, `--api-key` and `--api-base`; the API key also falls back to `JOSHBOT_PROVIDERS__<PROVIDER>__API_KEY`.
- **Discord channel** (#159) — implements the existing `Channel` interface with `/help` and `/new`, 2000-char code-fence-aware splitting, typing keep-alive, and the same fail-closed allowlist as Telegram.
- **MCP client** (#155) — stdio-transport Model Context Protocol servers configurable in `config.json`; discovered tools register into the normal tool registry, namespaced `mcp__<server>__<tool>` so an MCP server cannot shadow a built-in tool.
- **macOS Seatbelt shell sandbox** (#150) — `tools.shell_sandbox: "workspace"` now confines shell commands on macOS via `sandbox-exec`, mirroring the Linux Landlock design. On platforms with no sandbox, the shell tool defaults to allowlist-only.
- **`heartbeat.interval` config key** (#141) — the scanner interval is configurable instead of hardcoded.
- **Documented configuration precedence** (#148) — README now states the order (defaults < config file < `JOSHBOT_*` env < command flags) and records that there is deliberately no project-scoped config file, so an `agent -m` run cannot change provider or workspace based on the directory it was invoked from.

### Changed
- **`allow_from` env overrides** — `JOSHBOT_CHANNELS__TELEGRAM__ALLOW_FROM` and `JOSHBOT_CHANNELS__DISCORD__ALLOW_FROM` accept a comma-separated list (blank entries dropped), so the key the fail-closed startup warning names can actually be set from the environment.
- **`providers.ListModels` no longer defaults to OpenRouter when `api_base` is empty** — it errors instead. The old fallback made credential validation for any other or unknown provider dial openrouter.ai and print "✓ validated"; `configure.ValidateProviderCredentials` now reports "could not verify ... no API base URL configured" for providers with no fixed endpoint (azure, custom, litellm).
- **`joshbot agent` exits non-zero when the turn fails** — the agent reports LLM failures in band as reply text (`Error processing request: ...`) so chat channels can show them; the CLI now translates that into exit code `1`, with `"is_error": true` in the JSON result document and a `{"type":"error",...}` document on stderr.
- **`onboard --provider` validates the provider name** and `--force --provider <name>` picks that provider's default model (e.g. `llama3.1:8b` for ollama) instead of the OpenRouter default. Interactive `onboard` also exits non-zero when no provider ended up configured.
- **Skill trust is now bound to the whole skill directory tree**, not just `SKILL.md` — the SHA-256 digest folds in every regular file's relative path and content, so editing, adding or removing any file in a trusted skill dir (including a sibling script) revokes trust. A legacy `SKILL.md`-only digest safely revokes rather than crashing.

### Fixed
- **`onboard --config` rewrote the real `~/.joshbot`** (#97) — `runOnboard` read `config.DefaultHome` before anything applied the flag, so `--config /tmp/trial/config.json --force` wrote the new config where asked but inspected, backed up and recreated the default home. Pointing `--config` at a scratch file to try something out disturbed the live install. The flag is now applied first, via `config.UseConfigFile`, which anchors the home without requiring the file to exist already (`LoadFrom` still insists on one, since a silent fallback to defaults would tell a reader their file had been loaded when it had not).
- **Everything under `~/.joshbot/` was a world-listable directory** — `Config.EnsureDirs` created the whole tree (`sessions/`, `media/`, `cron/`, `workspace/` and the home directory itself) at `0755`. Because onboarding creates them first and `MkdirAll` leaves an existing directory's mode alone, that silently overrode the `0750` `session.NewManager` asks for: session *files* were `0600` while the directory listing them was readable by every local account. A session file is named `<channel>:<senderID>`, so the transcripts were unreadable but the identity of everyone talking to the bot was not. All of these directories are now `0700`, and the mode is re-applied on every start so an existing install is corrected rather than left as it was. Found by dogfooding a fresh v1.45.3 install. Three creators outside `EnsureDirs` were missed on the first pass and are fixed too: `~/.joshbot/logs` (created at `0755` by the gateway cron entry and by the launchd service, and absent from `EnsureDirs` entirely, so nothing re-applied a mode to it) and the onboarding `workspace/memory`. `logs/` is now in the `EnsureDirs` list, which is what the regression test pins — a walk over the tree cannot fail on a directory that does not exist yet.
- **`joshbot configure` printed the operator's full home directory path** — `internal/config` carries its own fallback logger that writes straight to the standard library's `log` package, so it never passed through the redacting writer `internal/log` installs, and it is the logger in force before joshbot has configured its own. `configure` therefore printed `/home/<account>/.joshbot/config.json` while every other command printed `~`. That logger now redacts, which covers credentials too — this is the package that handles config values.
- **Workspace escape and credential read via a swapped parent directory** — `O_NOFOLLOW` constrains only the *last* component of a path, so the `filesystem` tool's write path (`os.MkdirAll` then open with `O_NOFOLLOW`) could be redirected by replacing an intermediate directory with a symlink between the containment check and the open: `ws/sub` repointed at `/outside` put the write at `/outside/file.txt` with no error. The read paths — `read_file`, the pre-read inside `edit_file`, and `grep`'s per-file read — used plain `os.ReadFile` and had no `O_NOFOLLOW` at all, so swapping the leaf for a symlink to `~/.ssh/id_rsa` was enough to exfiltrate it. Every path the tool opens now goes through one helper (`internal/tools/openat.go`) that holds the containment root open as a descriptor and resolves each component below it with `openat(2)` via Go 1.24's `os.Root`, so a component that has become a symlink out of the root fails instead of being followed. `mkdirAllIn` replaces `os.MkdirAll` for the same reason.
- **`resolveSymlinks` swallowed non-ENOENT `Lstat` failures** — a component it could not stat (EACCES, EIO) was treated as a plain name and re-appended lexically. It now fails closed on anything other than "does not exist".
- **`onboard --force </dev/null` reported success while configuring nothing** (#142) — the prior guard checked `len(cfg.Providers)==0`, but `Defaults()` seeds a stub `openrouter{}` entry, so it was never true. Replaced with a real check that only passes when a genuine credential (or a keyless local provider) was wired; `--force` with no way to configure a provider now returns a non-zero exit and an actionable message.
- **Debug stderr leak in the gateway bus handler** (#139) — a raw `fmt.Fprintf(os.Stderr, "!!! BUS HANDLER INVOKED …")` is now a level-gated `log.Debug`, so nothing leaks at the default log level.
- **Incomplete provider coverage in the guided config path** (#160) — `SupportedProviders()` now lists all 11 providers and drives `ListProviders`, default API bases, and display names from the registry; onboarding validates credentials after save.
- **Discord allowlist auth bypass** — `allow_from` entries are now partitioned by shape: an all-digits entry matches only the numeric user ID, a non-numeric entry only the username or global display name. Matching every entry against every field let a stranger set their free-form global display name to the operator's snowflake and be admitted.
- **A failed MCP handshake wedged the client permanently** — the read-loop done channel was owned by the `Client` rather than by the process, so the failed start's read loop closed it and a later successful `Connect` answered every call with "server stopped" while reporting healthy. The channel is now allocated per process.
- **A hostile MCP server could hang every MCP call** — a server answering the same JSON-RPC id twice filled the waiting caller's buffer and blocked the read loop for good. `dispatch` now claims the pending entry before replying and sends without blocking.
- **The Discord channel could not be restarted, and a second `Stop` panicked** — `Stop` closed `stopCh` and `Start` never replaced it, so a restarted channel delivered nothing and aborted every send retry, and the next `Stop` was a close of a closed channel. `Start` now allocates a fresh stop signal and `Stop` is idempotent.
- **Discord classified send failures with Telegram's rules** — Discord REST errors that can never succeed (50007 cannot-send-to-user, 50001 missing access, 10003 unknown channel, …) were retried through the full backoff inside the single outbound goroutine, and unclassified errors logged as `telegram:`. Discord now has its own classifier.
- **MCP child processes no longer inherit joshbot's environment** — they get the same allowlisted, credential-screened environment as shell children (`internal/childenv`), so an MCP server cannot read provider API keys out of `env`.
- **Unbounded MCP server output** — a tool result is capped at 4,000 characters and a single server message over 4 MiB closes the connection, so a server cannot exhaust the agent's context or joshbot's heap.
- **Skill trust digest now covers symlinks** — folded in by name and raw target, never dereferenced, so adding, repointing or removing a symlink inside an approved skill revokes trust.
- **Workspace escape via a symlink to a nonexistent target** — `resolveSymlinks` resolved the nearest existing ancestor but re-appended the remaining components lexically, and `EvalSymlinks` reports a dangling symlink as ENOENT exactly like a missing file. `ws/evil -> /outside/x` therefore passed the containment check and was then written. Each re-appended component is now resolved in turn, and filesystem writes go through `O_NOFOLLOW` so the residual check-then-open TOCTOU window costs an `ELOOP` instead of a file outside the workspace.
- **Telegram allowlist authentication bypass** — `allow_from` entries are now partitioned by shape, the same rule Discord uses: an all-digits entry matches only the numeric user ID, a non-numeric entry only the username or full name. Matching every entry against every field let a stranger set their free-form Telegram first name to the operator's numeric user ID and be admitted.
- **MCP client lifecycle** — the done channel is now allocated per connected process rather than per client, so a `Connect` after a failed handshake no longer reports "server stopped" on every subsequent call forever; `call` snapshots that channel so a concurrent reconnect cannot make it wait on the wrong process; `readErr` is read and written under the mutex; and a response is claimed out of the pending map with a non-blocking send, so a server answering the same id twice cannot wedge the read loop (and with it every other in-flight call).
- **Discord channel could not be restarted, and `Stop` twice panicked the process** — `stopCh` now belongs to one Start/Stop cycle instead of to the channel, so a restarted channel is not left with a permanently-closed stop signal that made `consumeOutbound` return immediately and every `Send` abort its retries; the close is latched so a double `Stop` is a no-op.
- **Discord retry classifier** — outbound send failures are classified against Discord's own error vocabulary (`discordgo.RESTError` codes, 429 vs other 4xx) instead of Telegram's Bot API description strings, which never match. A permanent failure like Missing Permissions no longer burns the full backoff inside the single outbound goroutine, delaying every message queued behind it.
- **Message bus context race on restart** — the inbound goroutine and handler dispatch now carry the context their run started with instead of reading the `mb.ctx` field, which a later `Start` reassigns while the previous run's un-joined goroutines are still reading it.
- **Heartbeat published tasks it could never check off** — publishing and checking used two different regexes, so a line like `-[ ] task` or `* [ ]task` re-fired on every tick forever. There is now a single pattern used for both. A task is also only checked off once the bus has actually accepted it (a dropped `Send` used to lose the task silently), and `HEARTBEAT.md` is rewritten atomically through a uniquely-named temp file so an edit made during a tick is not half-clobbered.
- **macOS Seatbelt profile granted unrestricted `mach-lookup`** — it is now an allowlist of named services. A blanket grant reaches XPC services that run outside the profile and will act on the sandboxed process's behalf, undercutting the deny-by-default file and network rules. `(allow process*)` is likewise narrowed to `process-exec`/`process-fork`/`process-info*`.
- **`go build` failed under the macOS sandbox** — `GOCACHE` is usually unset on macOS (the toolchain defaults it to `~/Library/Caches/go-build`, which is not under `~/.cache`), so nothing granted the build cache. It is now resolved via `go env GOCACHE` with that documented default as the fallback.
- **A sandbox workspace that did not exist yet was silently dropped from the profile**, leaving no write grant and failing every command with an opaque "Operation not permitted". The workspace and its scratch dir are created before the profile is rendered, and an unwritable location is reported as such.
- **CI per-package coverage floors were not enforcing anything** — the `cmd/joshbot` floor sat at 15% while the package measured ~40%, so any amount of its test suite could be deleted with the build still green. Floors are re-measured and raised to just under current coverage, and documented as ratcheting upward.
- Security and stability sweep across bus, channels, tools and skills (committed as `4f55479`; issues #138, #140, #143, #147, #151, #153, #157).

### Removed
- **Repo debris deleted: `pkg/`, `pyproject.toml`, `tests/test_markdown.py`, `tests/test_outbound_messages.py`.** `pkg/` was an abandoned parallel refactor holding duplicate copies of `internal/bus` and `internal/channels` that nothing imported — but because it sat under `pkg/`, it was joshbot's public `pkg.go.dev` surface, so the first Go API a visitor saw was dead code frozen mid-refactor. The `pyproject.toml` and the two Python tests were left over from joshbot's pre-Go era and made the repo read as a half-migrated project. `tests/integration_test.go` is live Go (package `integration`) and stays.

## [1.46.0] - 2026-08-10

### Added
- **Telegram slash commands for `/model`, `/personality`, `/compact` and `/status`** — these commands now run through the agent and are registered in the Telegram command menu (alongside `/start`, `/new`, `/help`), instead of being rejected as unknown. `/model <name>` switches the model for the current session and persists it; `/model <name> --global` writes the default to `config.json` for all sessions. `/personality <name>` sets a named personality (`concise`, `technical`, `pirate`, `cheerful`, `formal`), any custom instruction, or `none` to clear it. `/compact` summarizes older context on demand. `/status` reports the effective model, tool count, memory window and max iterations.
- **Per-session model and personality persistence** — `Session` now carries `ModelOverride` and `Personality`, stored in the session metadata sidecar, so a model or personality chosen mid-conversation survives a restart. `/new` clears both.
- **Interactive CLI line editor** — when `joshbot agent` runs with a real TTY on both stdin and stdout, the `> ` prompt is replaced by a raw-mode line editor with Tab slash-command completion, Up/Down history (or multiline cursor movement), Home/End/Delete editing, Alt+Enter multiline input, Ctrl+C/Ctrl+D to quit, and a prompt that shows the session's current model.

### Changed
- **`handleCommand` dispatches on the command word** — `/model fast` and friends are no longer mis-parsed as unknown commands because the whole line was treated as the command name.
- **`/new` on Telegram now applies the same allowlist gate as the forwarded commands** — it is dispatched outside `handleMessage`, so an unallowed caller could previously trigger a session reset.
- **Clearing a session's model override or personality now removes the metadata sidecar** — `/personality none` and `/model ... --global` (which clears the session override) previously left a stale sidecar that re-injected the cleared value on the next message after a restart.
- **`/model` and `/personality` now fail loudly (return an error) if the session cannot be saved**, instead of reporting success for a change that would be lost on the next message.

### Fixed
- **CLI `/status` and the model/personality/compact commands are now session-aware** — `/status` reports the effective model for the current session rather than the config default.

## [1.45.5] - 2026-08-10

### Fixed
- **`joshbot onboard` could silently drop a working provider on a keep-current reconfigure** — reconfiguring an existing install and pressing Enter at the API key prompt ("or press Enter to keep current") returned an empty key, and `runOnboard` read that as "no provider configured": it skipped the provider-config block entirely, so the config was saved with only the disabled `openrouter` default and the chosen provider (e.g. NVIDIA) was gone. `joshbot agent` then died with "no providers enabled: 1 provider(s) found in config (openrouter)". Pressing Enter with an existing key now preserves that key, matching the Telegram-token contract and the `--force` path.

## [1.45.4] - 2026-08-09

### Fixed
- **`joshbot onboard` could silently disconnect a working Telegram bot on a transient network failure** — a valid token, one TLS handshake timeout against `api.telegram.org`, and the old code abandoned the token entry: `setupTelegram` returned `nil`, the config was saved with Telegram **disabled**, and the service was installed on top of it, so the bot that "used to work" went silent with no warning. Token validation now retries transient connectivity failures (dial errors, TLS handshake timeouts, timeouts, and connection resets while reading the response body) up to three times inside `ValidateToken`, gives the user one more chance to re-enter the token, and on persistent failure **preserves the existing working token** when there is one — or leaves Telegram cleanly disabled on a fresh install — instead of dropping the whole configuration. Aborting a token *change* with `cancel` or an empty input likewise keeps the existing token rather than saving Telegram as disabled. The failure message now tells you whether the problem was reaching the API (network) or the token being rejected.
- **`ValidateToken` printed the bot token into the error message** — `http.Get` wraps transport failures in a `*url.Error` whose string form is `Get "https://api.telegram.org/bot<token>/getMe": ...`, and onboard printed that verbatim, so the setup output a user pastes into an issue carried the credential. The transport cause is now unwrapped before the error leaves `internal/channels`. A malformed token is also rejected **offline** by a format check before any request is made, and the getMe call now runs on a client with a real timeout instead of relying on the TLS layer's.
- **`onboard --force` was documented as non-interactive but blocked on stdin** — the force path called `promptProviderAPIKey`, which reads a line: with a terminal attached `onboard --force` hung forever waiting for input, and with stdin closed it silently saved a config with **no provider configured at all**. `--force` now reuses the configured API key from the existing config without reading stdin, so the documented "backup + defaults, no prompts" behaviour is actually true.
- **Comma-separated Telegram usernames with spaces were truncated** — `fmt.Scanln` reads one space-delimited token, so entering `@alice, bob` at the "Usernames" prompt kept only `@alice`. The prompt now reads a full line, so both usernames are kept.
- **`joshbot uninstall` refused to run for any install path containing `/tmp/`** — the same guard `joshbot update` needed in 1.45.1, in a second call site and in the shared `detectRunningContext`. All three now go through one `runningFromGoRun` helper that matches the go-build cache and nothing else, so an installation under `/tmp` can uninstall itself and the "running from source with `go run`" message is only shown when that is actually true. `uninstall` also exits non-zero when it refuses, rather than reporting success.
- **`joshbot uninstall` printed full home directory paths** — six lines showing what would be and had been removed. They now print `~/...`, matching `onboard` and `status`.
- **`joshbot service status` printed a bare `Status:`** — a service that was never installed reports an empty status string, which told the operator nothing. It now says "not installed".

## [1.45.3] - 2026-08-09

### Fixed
- **The installer failed silently when `--bin-dir` named a directory that did not exist** — it reported a successful download and checksum, then died on a bare `mv: No such file or directory` with nothing else printed. `--bin-dir` now creates the directory, including nested paths. Several other failure modes were mute or misleading for the same underlying reason: `--bin-dir` with no value exited on `shift 2` printing nothing at all, a read-only install directory passed the pre-flight check (which accepted a writable *parent*) and failed later at the `mv`, and a version with no matching build printed four raw URLs. Each now names what went wrong and what to do about it, and a single `EXIT` trap reports anything undiagnosed — previously `download_binary` installed its own cleanup trap, which silently replaced the error handler.

### Changed
- **The installer refuses to install an unverified binary** — a checksum *mismatch* already aborted, but missing or unfetchable checksums printed "No checksums available" and carried on installing. Verification being unavailable now fails closed, since every joshbot release publishes `checksums.txt` and its absence means the download path is not what it should be. `JOSHBOT_SKIP_CHECKSUM=1` overrides it deliberately. `scripts/test-install.sh` now exercises all of this against the real release — 16 checks covering directory creation, argument handling, overwrite protection, permissions and both checksum failure modes. It is not wired into CI, because it downloads published artifacts and would fail on a release that does not exist yet; run it by hand before tagging and after any change to `install.sh`.
- **The installer writes the binary atomically** — it staged the download in `/tmp` and moved it across filesystems onto the target path, which is a copy rather than a rename, so an interruption could leave a truncated binary at the exact path the user runs. It now stages inside the install directory and renames, and reports that the existing installation was left untouched when a write fails.

## [1.45.2] - 2026-08-09

### Fixed
- **Bundled skills never shipped with the release** — a fresh install reported `No skills found`, and the agent ran without the `cron`, `github`, `memory` and `skill-creator` skills entirely. `NewLoader` looked for the bundled set at the *relative* path `filepath.Join("skills")`, which resolves against the process working directory, so they loaded only when joshbot was run from a checkout of its own source tree. The release artifact is a bare binary with no files beside it, so no installed copy ever found them — while `internal/skills/trust.go` exempted them from the approval gate on the grounds that they "arrive with the binary", which was not true. The tree moved to `internal/skills/bundled/` and is now pulled in with `//go:embed`, so it genuinely arrives with the binary and loads from any working directory. A bundled skill's content is cached at discovery (there is no file to re-read), and `Loader.Delete` now refuses one rather than handing an embed path to `os.RemoveAll`. Found by dogfooding a release install.
- **`joshbot onboard` printed the full home directory path** — the setup summary and the existing-install detection showed `/home/<account>/.joshbot/...`, which carries the account name and is the first output a new user pastes into an issue when setup goes wrong. Those paths now go through `redact.HomePath` and print as `~/.joshbot/...`, matching `joshbot status`.

## [1.45.1] - 2026-08-09

### Fixed
- **`joshbot status` redacted its own numeric settings** — `Max tokens: 8192` printed as `Max tokens: [REDACTED]`. The assignment rule matched the label `tokens:` (the `TOKEN` fragment plus the plural `s`), so an operator could not read their own configuration. All-numeric values are now exempt: no key class this package detects is bare digits, while numeric settings collide constantly. The trade is stated in `internal/redact`'s doc comment — `password: 12345678` now stays in the clear, consistent with the existing exemption for bare high-entropy strings. Found by dogfooding the v1.45.0 release binary.
- **`joshbot update` refused to run for any install path containing `/tmp/`** — the guard meant to catch `go run` also matched a normal installation under `/tmp`, and reported the reason as "Cannot update when running from source with 'go run'", which was untrue and unactionable. It now matches only the `go-build` cache, which is what `go run` actually uses, and exits non-zero instead of `0` so a script does not read the refusal as a completed update.

## [1.45.0] - 2026-08-09

### Added
- **Streaming stage 3: reactLoop streams via ChatStream when a sink is attached, plus the CLI sink** — `reactLoop` now calls `ChatStream` instead of `Chat` when `agents.defaults.streaming` is enabled and a `StreamSink` is attached to the request context. Text deltas are forwarded to the sink as they arrive; the full response is accumulated via the stage-2 `ChunkAccumulator` so everything downstream is unchanged. The CLI sink (`cmd/joshbot/main.go`) writes deltas directly to the TTY output, stops the spinner on the first delta, and avoids duplicating the final print. Mid-stream failures append a visible `[stream error: ...]` marker to whatever text was already shown — never silently truncated. Ships behind `agents.defaults.streaming` (default `false`). 7 tests cover flag-off identity, incremental TTY output, piped non-TTY identity, tool-call execution with streaming, and two mid-stream failure scenarios. Four defects found in review and fixed here: the first streamed delta stopped the spinner while holding the mutex the spinner itself takes to draw a frame, deadlocking the CLI whenever a tick landed in that window; the decision to skip printing the response keyed off the config flag rather than whether anything was actually streamed, so a slash command, a session-load failure or a stream that failed to open printed two blank lines and swallowed the answer; a stream that died before emitting any text suppressed the error marker, leaving an empty response that the loop replaced with "I've processed your request."; and `TestStreaming_FlagOffIdenticalToNonStreaming` attached no sink, making it identical in setup to the flag-on test and proving nothing about the flag. `agents.defaults.streaming` is now documented as a key in its own right — in README.md, docs/INSTALL.md and both site pages — including that it is CLI-and-TTY only and that it gives up the transparent provider fallback.
- **Output redaction** (`internal/redact`) — joshbot had none: `grep -ri redact internal/` returned nothing, and everything it logged or printed was verbatim. That matters because the log is what people paste into bug reports, and a tool result carries credentials nobody intended to expose — the model runs `cat config.yml` and the key becomes a debug line. Log output (stdout and file, every level) and `joshbot status` now pass through a redactor that strips vendor key shapes (Anthropic, OpenAI, OpenRouter, GitHub, Slack, Google, NVIDIA, Groq, AWS), `Authorization` values under any scheme, Telegram bot tokens as they appear in an `api.telegram.org` URL, any value assigned to a credential-shaped name in JSON/YAML/env form, and the host home directory (replaced with `~`). Session files are **deliberately not** redacted — rewriting content on save would mangle legitimate text and add a second corruption path, so data at rest is protected by the `0600` mode instead; a test pins that boundary. Bare high-entropy strings are also deliberately not matched: hashes, UUIDs and git SHAs are indistinguishable from secrets by entropy, and redacting them is how redaction ends up switched off. The credential-name list moved into `internal/redact` and is now shared with the shell-environment screen in `internal/tools`, so the two cannot drift. Four ways to redact the wrong half of a line were found while building it, each now pinned by a test. (1) `Authorization` is itself credential-shaped by name, so the assignment rule redacted the *scheme* and published the token; (2) recognising only `Bearer`/`Basic` meant GitHub's own `Authorization: Token <secret>` still fell through to that rule, so both rules now capture any leading scheme word and preserve it while replacing what follows — including the `=` form and the bracketed shape Go's `%v` gives an `http.Header`; (3) gating the scan on the underscored spellings let `api-key: <secret>` through; and (4) matching a name fragment as a bare substring rewrote `Author: Josh Knox`, `unauthorized: request failed` and `secretariat: horse`, and a value class that swallowed `[` turned `tokens=[1,2,3]` into `tokens=[[REDACTED],2,3]`. A fragment must now end the identifier apart from a plural `s` and separator-led segments, and `AUTH` is excluded from the assignment rule while staying in the shared list for the shell-environment screen. Measured on 1 MB of log-shaped prose containing the trigger words: **20 ms**, down from 381 ms before the assignment gate became a precise walk rather than a substring test. A pathological megabyte that is nothing but credential assignments still costs ~345 ms, since every line genuinely matches; real log records are a few hundred bytes. (#126)
- **`joshbot sessions` — list, show, prune and new** — `session.Manager` already had `List`, `Load`, `Delete` and `GetOrCreate`, but none of it was reachable from the CLI: there was no way to see what conversations existed, read one back, or clear a damaged one short of deleting a file under `~/.joshbot/sessions` by hand. This is deliberately not a `--resume` feature; sessions are keyed `channel:senderID` and loaded on every message, so there is exactly one per user per channel and nothing to select. `list` reports message count, on-disk size, age and a `NOTES` column flagging corrupt, compacted and archived state. `show` prints the transcript (with `--last N`) through the redactor, leaving the file verbatim. `prune` takes an id or `--older-than 30d`, and `new` archives a session and starts it empty rather than destroying it. Destructive commands confirm, accept `--force`, and decline rather than hang when there is no terminal. Session IDs are validated against path traversal before any filesystem call — `Load`, `Save`, `Delete`, `Archive`, `Stat` and `Reset` all reject `/`, `..` and null bytes, which they previously did not. Two bugs were found and fixed while building this: `Manager.List` matched any file ending in `.jsonl`, so the `.history.jsonl` compaction archive added in #125 was reported as a phantom session named `<id>.history`; and urfave/cli v2 stops flag parsing at the first positional argument, so `sessions prune <id> --force` would have silently declined and `sessions show <id> --last 2` would have silently printed the entire transcript — trailing flags are now parsed explicitly, and an unknown one is an error rather than being treated as the session id. (#127) Two behaviours changed in review: a session that cannot be scanned at all keeps its real mtime and is reported as `unreadable` rather than defaulting to the zero time, which made `--older-than` delete a session that had merely failed to read; and `prune`/`new` now take the `.jsonl.corrupt` quarantine copy and the `.history.jsonl` compaction archive with them, since both hold the same conversation and an orphaned archive was inherited by the next session under that `channel:senderID`. `--older-than` is also read when it trails the id, and a refusal for want of a terminal exits non-zero.

### Fixed
- **Session files were world-readable, and a single torn write bricked a user permanently** — three defects in one path. (1) `internal/session/manager.go` wrote session JSONL and its `.meta.json` sidecar with mode `0644`, and `internal/log` wrote the log file `0644` in a `0755` directory; all of them hold full conversation content and tool output, so every local account could read every conversation. All are now `0600` with `0750` directories, matching the treatment `config.json` and the trust store already got. (2) The "atomic" write was not atomic across processes: the temp file was the fixed name `<path>.tmp`, shared by every writer of the same sessions directory, so the gateway and a concurrent `agent -m` interleaved into one temp file and the surviving rename published a torn mix of both. The `sync.RWMutex` only ever guarded one process. Writes now go through `writeFileAtomic`, which uses `os.CreateTemp` for a per-writer name. (3) `Load` failed the entire file on any unparseable line — and since there is exactly one session per `channel:senderID` and no CLI to delete one, a torn line meant that Telegram user got an error on **every** subsequent message with no recovery short of `rm`. Damaged lines are now skipped, everything that parses is preserved, and the original bytes are quarantined at `<session-id>.jsonl.corrupt` with a single warning. The quarantine copy survives later loads — the first copy is the only one taken, since a later load reads the already-repaired file — and is removed only when the session itself is explicitly deleted. `TestConcurrentWritersNeverPublishATornFile` reproduces (2) — it fails against the old fixed-temp-name write — and the quarantine and permission behaviours are covered by focused tests in `internal/session/durability_test.go`.
- **Context compaction was recomputed on every turn and never persisted** — `checkAndCompactContext` built an LLM summary of the conversation, returned it as a fresh in-memory slice, and dropped it when `Process` returned. `buildMessages` then rebuilt the full history from `sess.Messages` on the next turn, so every turn past `agents.defaults.compaction_threshold` compressed the whole history again, forever, while the session file kept growing and was rewritten in full on each save. The compaction is now stored in the session as a single compaction record (`Message.Compaction`, always at index 0), so it is computed once and reused. A later compaction summarizes that record together with everything after it and replaces it, so a session never holds more than one. The record is held out of the memory-window slide — sliding over it would silently discard the entire earlier conversation — and the messages it replaces are appended to a `<session-id>.history.jsonl` archive rather than deleted; if the archive cannot be written the compaction is skipped, because recomputing a summary is cheaper than losing a conversation. Measured on the real binary against a scripted endpoint: five turns produced **five** compactions and a 14,373-byte session before, and **one** compaction with a 2,482-byte session after. `WithContextCompressor` was added so the behaviour can be substituted in tests; `WithCompressor` is unchanged. The summary is built from the stored session rather than the provider-facing slice: that slice has already been truncated to `agents.defaults.memory_window`, so summarizing it while replacing the whole stored prefix would have discarded every message the window had slid past. `TestCompactionSummarizesEverythingItReplaces` pins that correspondence and fails against the truncated input. The archive is append-only and is neither rotated nor pruned, so it grows for the life of the session. (#125)

## [1.44.0] - 2026-07-26

### Added
- **Streaming chunk accumulator** (`internal/providers/accumulator.go`) — `ChunkAccumulator` consumes a sequence of `StreamChunk` values and produces the same `*ChatResponse` shape the non-streaming `Chat` path returns. Tool-call fragments are joined by index, not by arrival order, so interleaved arguments from multiple tool calls are reassembled correctly. Truncated streams (no finish reason, or tool call missing id/name) return an error rather than a plausible-looking partial result. `ToolCall` gains an `Index` field and `FunctionCall` fields use `omitempty` for streaming correctness. 15 tests including a mutation check that proves the index-based join is load-bearing.

## [1.43.0] - 2026-07-26

### Changed
- **Progress callback moved from `Agent` struct to per-request context** — `Agent.progress` was a plain struct field with no synchronisation, written by `SetProgressCallback` and read inside `reactLoop`. It was not a live bug today (only the serial CLI path sets it), but it was a trap: Telegram processes messages concurrently, so the moment a second channel attaches a sink, cross-talk between users' replies would occur. The callback now rides `context.Context` via `agent.WithSink`, scoped to one `Process` call. `WithProgressCallback` and `SetProgressCallback` are removed from `*agent.Agent`; `cmd/joshbot/main.go` attaches the sink to the context per message. The `mockProgressAgent` in `cmd/joshbot/main_test.go` still implements `SetProgressCallback` for backward compatibility with the existing test suite, which passes unmodified. A new `TestConcurrentProcessNoCrossDelivery` test spawns two concurrent `Process` calls with distinct sinks and asserts no cross-delivery — this test would fail against the old design.

### Removed
- **`internal/channels/cli.go` deleted** — 497 lines implementing a CLI `Channel` that nothing ever constructed. `NewCLIChannel` had no caller in `cmd/` or `internal/`; the interactive CLI has always been `runAgentLoop` in `cmd/joshbot/main.go`. It was not merely unused but actively harmful: it carried its own copy of the input loop, and the first diagnosis of the unkillable-process bug (#104) was written against it before the live path was identified. The `Channel` interface it hosted moved to `internal/channels/channel.go`; the 22 tests that exercised only the dead code were removed with it, and `stripHTML`, its one general-purpose helper, had no non-test caller either. Coverage stays above the CI floor at 54.6%.

## [1.42.0] - 2026-07-26

### Added
- **Interactive CLI progress indicators** — `joshbot agent` in interactive mode used to go silent for the whole ReAct loop (often 30–90s with tool calls), giving no signal the process was working, stuck, or dead. It now shows a single-line elapsed-time spinner while waiting on the model, and announces each tool call with a completion line and elapsed time (e.g. `⏺ shell(go test ./...)` / `⎿ ok (1.2s)`). Wired via an optional `agent.ProgressFunc` callback (nil by default — zero behaviour change for other callers) and gated on stdout being a real terminal, so piped and non-interactive output (`agent -m`, `scripts/verify-local.sh`) stays clean and undecorated.

### Changed
- **Every quoted number in the docs re-measured** — `AGENTS.md` claimed 19,640 LOC, 597 test functions and 48 test files against an actual 22,813 / 1,056 / 83, so the test-file count was off by 73%. `CLAUDE.md` and `site/architecture.html` were closer but also stale, and a "~30ms startup" claim was deleted rather than carried forward — it measures nearer 10ms and nothing keeps it honest. `AGENTS.md` also described `internal/channels/cli.go` as the CLI channel; it has no callers at all, and the live interactive CLI is `runAgentLoop` in `cmd/joshbot/main.go`.

### Fixed
- **Telegram silently dropped replies whose formatting it rejected** — when a message was sent with a Markdown or HTML parse mode, Telegram answered `400 ... can't parse entities` for anything malformed, and LLM output produces that constantly: a stray `_`, an unclosed backtick, a bare `<tag>`. `isRetryable` has no case for it, so the send was abandoned and the user saw **nothing at all** — no reply, no error. Each part of a message is now retried once with the parse mode cleared, and plain text always sends. Matching is on Telegram's specific description text, never on the bare `400`, so unrelated failures such as `chat not found` are not quietly downgraded to unformatted output.

## [1.41.0] - 2026-07-26

### Added
- **Telegram command menu** — `/start`, `/help` and `/new` have always had handlers, but `setMyCommands` was never called, so none of them appeared behind Telegram's menu button or autocompleted. They are now registered on startup, scoped to private chats. Registration failure is logged and the bot starts regardless.
- **Unknown Telegram commands get an answer** — any text starting with `/` that no handler claimed was dropped on the floor, so a typo like `/nwe` produced no reply at all. It now gets an "Unknown command" message listing the real ones. Users outside `allow_from` still get nothing.

### Fixed
- **"Typing…" vanished mid-answer on Telegram** — the chat action was sent once per inbound message, but Telegram clears it after 5 seconds while an agent turn with tool calls routinely runs far longer, leaving the user watching an idle chat. The indicator is now refreshed every 4 seconds per chat until the reply is sent or the channel shuts down.

## [1.40.3] - 2026-07-26

### Fixed
- **The interactive agent could not be stopped** — `joshbot agent` ignored Ctrl-C, and ignored `kill` too: three SIGINTs and a SIGTERM all left it running, and only SIGKILL worked. Two compounding causes. The input loop checked for shutdown only *between* reads, so a signal arriving while it sat at the prompt — which is essentially always — was never observed. And the signal handler consumed exactly one signal before exiting, while `signal.Notify` had already disabled Go's default termination for SIGINT, SIGTERM and SIGHUP, so every later signal was swallowed by a listener that was no longer there. Reading now happens on its own goroutine and the loop selects over input, shutdown and context cancellation together; a second signal exits immediately rather than being absorbed.

### Fixed
- **Poolside could not be configured correctly by any route** — three separate defects, all found by dogfooding against the live API. The interactive `configure` wizard offered `https://api.poolside.ai/v1` as the default endpoint, **a host that does not resolve**, so anyone accepting the default got a config that could never connect; the real endpoint is `https://inference.poolside.ai/v1`. The registered default model, `poolside/laguna-m.1`, carries a deprecation date of 2026-07-28 — two days out — so the out-of-the-box choice was about to stop working; it is now `poolside/laguna-s-2.1`. And `configure --help` omitted poolside from the list of providers it accepts, alongside five others. The endpoint is now recorded once in the provider registry (`ProviderInfo.DefaultAPIBase`) and read from there by the wizard, with a test asserting the declared endpoint matches the one the factory actually dials — the duplicate copy is what drifted.

## [1.40.2] - 2026-07-26

### Fixed
- **Poolside never worked** — joshbot strips the provider prefix from a model name before sending it, which is right for providers where the prefix is joshbot's own routing hint. Poolside's published model IDs genuinely begin with `poolside/`, so every request went out as `laguna-s-2.1` and came back `404 {"error":"please check the model you provided"}`. This applied to the provider's own registered default, `poolside/laguna-m.1`, so no poolside configuration could work out of the box. Confirmed against the live API: the full ID answers 200, the stripped one 404. Prefixes that form part of the model ID are now kept.

## [1.40.1] - 2026-07-26

### Fixed
- **A one-shot reminder's countdown restarted with the process** — `delay:` schedules were stored as a duration only, so on every start the scheduler called `time.After(duration)` again. A "remind me in 30 minutes" that was 29 minutes in when joshbot restarted fired 30 minutes *after* the restart, and a reminder could be pushed back indefinitely by routine restarts. Jobs now persist an absolute `due_at`, so a restart waits out only the remaining time, and a reminder that came due while joshbot was stopped fires shortly after it starts instead of being lost. Reminders saved before this change have no `due_at`; they are backfilled as due one duration from load — the previous behaviour — so an existing `jobs.json` does not fire everything at once. Recurring (`every:`) jobs are unchanged.

## [1.40.0] - 2026-07-26

### Added
- **`cron` tool — scheduled reminders the agent can actually create** — joshbot advertised scheduled reminders, shipped a skill teaching the agent to run `cron create ...`, and started a scheduler at boot, but no tool existed and nothing outside `internal/cron` ever called `AddJob`: the scheduler ran with a permanently empty job list and every attempt produced a confident-sounding failure. The tool exposes create/list/delete, is registered only when a scheduler is actually running, and returns the job ID so a reminder can be cancelled. Schedules are durations (`30m`, `2h`, `1d`, `1h30m`), one-off or repeating.

### Fixed
- **Scheduled jobs could not be deleted, and one-shot jobs fired forever** — `internal/cron` had no `DeleteJob` or `ListJobs` at all. A `delay:` job was never removed after firing, so every restart replayed every reminder the user had ever set. `AddJob` also read `running` without holding the mutex (a data race under `-race`), accepted schedules the scheduler could not run and then silently never fired them, and `Stop` closed a channel that `Start` never recreated, so the service could not be restarted. Deleting a job now stops its timer rather than only removing the record.
- **The cron skill documented an interface that never existed** — it taught 5-field cron expressions (`0 9 * * *`), a `--name` flag and shell-style invocation, none of which the scheduler or tool support. Rewritten to match the real tool, including the fact that a one-shot reminder's countdown restarts if joshbot restarts. A new test fails the build if a bundled skill names a tool joshbot does not have — the drift that produced this.
- **Landing page claimed trigger types that do not exist** — "React to triggers (new file, webhook, cron)" described file-watch and webhook triggers with no implementation anywhere in the codebase. Replaced with what actually ships: duration-based reminders and the heartbeat.

## [1.39.2] - 2026-07-26

### Fixed
- **Two abandoned copies of the install and uninstall scripts** — `scripts/install.sh` and `scripts/uninstall.sh` were forks frozen before the v-prefixed asset-name fix landed in the repo-root copies. The `scripts/` installer tried three naming patterns, none of which matched what `release.yml` actually publishes, and downgraded a checksum mismatch to a warning it continued past; the `scripts/` uninstaller predated systemd/launchd/pipx removal. Nothing referenced either file except a `.goreleaser.yaml` glob, and the advertised `curl | bash` path was never affected — but both were what a reader looking in `scripts/` would find first. Deleted, the glob repointed, and the naming contract between `install.sh` and `.github/workflows/release.yml` is now pinned by tests so the two cannot drift silently again.

## [1.39.1] - 2026-07-25

### Fixed
- **`--config` ignored the file name it was given** — Only the directory was used, so `--config /path/staging.json` loaded `/path/config.json`, and three configs in one directory all resolved to the same file. A path with no `config.json` beside it silently fell back to defaults, leaving the impression the file had been read. The home override was also reverted immediately after loading, so sessions, media, cron, the skills trust store and `Save` still pointed at `~/.joshbot`: joshbot read one file and wrote another. `configure` and `onboard` ignored the flag entirely — `configure --config x.json --api-key ...` reported success while writing the key to `~/.joshbot/config.json`.

## [1.39.0] - 2026-07-25

### Security
- **Workspace skills could install permanent instructions without review** — A `SKILL.md` under the workspace was discovered and injected into the system prompt: its description always, and with `always: true` its entire body inline on every request, surviving restarts. Nothing checked its origin, and `always` was never validated. Because the agent's own `skill_registry` tool writes skills, text steered by a fetched page, a chat message or a document could induce the agent to write standing instructions it would then follow indefinitely; anything else able to write to the workspace — a cloned repo, an extracted archive — had the same effect without involving the model. Workspace skills are now inert until approved with `joshbot skills trust`, approval is recorded outside the workspace and bound to a hash of the file so edits revoke it, and creating a skill never approves it.

### Fixed
- **New files under `cmd/joshbot/` were silently untracked** — The `.gitignore` entry for the built `joshbot` binary was unanchored, so it also matched the `cmd/joshbot` directory and `git add` skipped anything new there. Anchored to the repo root; this recovered 492 lines of existing tests that had never been committed.

## [1.38.0] - 2026-07-25

### Added
- **OS-level sandbox for shell commands** (`tools.shell_sandbox`) — Opt-in containment via Landlock on Linux: filesystem access is confined to the workspace and build caches, and outbound TCP is denied unless `tools.shell_sandbox_allow_network` is set. Neither `$HOME` nor the shared `/tmp` is granted, so SSH keys, cloud credentials and joshbot's own config are unreachable. This is the boundary the deny list in `shell_deny.go` cannot be: screening has to anticipate every dangerous command an attacker might write, while the kernel refuses the access however it was spelled. Off by default because enabling it changes what existing setups can do. It fails closed — an unknown mode, a platform without an implementation, or a kernel without Landlock all produce a startup error rather than an unconfined run.

## [1.37.0] - 2026-07-25

### Security
- **Provider API keys were handed to every shell command** — `exec.Cmd` with a nil `Env` inherits the parent's environment, and `runCommand` never assigned one, so any command the model ran received joshbot's full environment including `JOSHBOT_PROVIDERS__*__API_KEY`. A bare `env` was enough to read them: no filesystem access, no deny-list rule involved, and no filesystem sandbox would have helped. Spawned commands now get an allowlisted environment, screened a second time for credential-shaped names.
- **`config.json` was written world-readable (0644)** — It holds live provider API keys, so every account on the machine could read them, which also made any containment of the shell tool beside the point. Now written 0600, along with the migration backup that copies it verbatim.

### Fixed
- **Every Telegram message was written to stderr in plaintext** — Two debug statements left in since May printed each sender ID and full message text directly to stderr, bypassing the log-level system entirely, so a personal assistant's whole conversation landed in the journal regardless of `log_level`.
- **Stopping the Telegram channel did not stop it** — `Stop()` called telebot's `Close()` (the Bot API session-teardown RPC) instead of `Stop()`, so the long-poller goroutine never exited while the channel logged "Telegram channel stopped". Harmless only because the single call site sits immediately before process exit; anything restarting the channel in-process would have produced two concurrent `getUpdates` pollers, which Telegram rejects.
- **`joshbot status` reported disabled providers as configured** — A provider without `"enabled": true` is silently skipped, but `status` listed it anyway, so the one command you would run to diagnose the problem confirmed the broken config looked fine. Startup now fails with a message naming the actual cause — the missing `enabled` flag or a missing `api_key`, whichever it is — and the README's legacy example no longer omits `enabled`.
- **Memory consolidation stored whatever the model returned** — A refusal, meta-commentary or a wall of prose became a permanent fact in `MEMORY.md`, which is loaded into every subsequent turn's context. Output now passes a deterministic content gate before anything is persisted; a completion yielding no valid facts is logged and discarded.
- **Context compression could silently erase a conversation** — Past 50 messages, a provider returning a choice with empty content made `CompressMessages` return an empty string with a nil error, skipping the deterministic fallback. The assistant would forget everything before that point and carry on. Degenerate summaries are now rejected, and the provider call takes a caller-supplied context so cancellation propagates.

## [1.36.0] - 2026-07-25

### Security
- **SSRF protection in `web_fetch` could be bypassed by any attacker-controlled hostname** — The private-address check only resolved a hostname when the name itself contained a keyword such as `metadata` or `localhost`, so any other name reached any address it pointed at, including loopback, private networks and cloud metadata endpoints. Two further defects made the keyword list ineffective even for the names it covered: a failed DNS lookup counted as safe, and the private-range check excluded link-local, where `169.254.169.254` lives. The combination meant `http://metadata.google.internal/` was allowed despite being listed in the tool's own block list. Reachable in the default configuration — `web_fetch` has no enable flag — including via indirect prompt injection from a page the assistant was asked to read. Addresses are now checked after resolution and again at dial time, which also closes the DNS-rebinding window and covers the search-engine redirect path, which followed `Location` headers with no check at all.

## [1.35.1] - 2026-07-25

### Fixed
- **Long conversations were rejected by the LLM provider** — Once a conversation grew past the token budget, context reduction rebuilt older messages without their tool-call linkage, so joshbot sent `tool` messages carrying no `tool_call_id`. OpenAI-compatible endpoints reject that request with a 400, meaning long sessions failed while short ones worked. The memory window could orphan a tool result the same way by cutting between an assistant tool call and its result.

### Added
- **Behavioural eval harness for the ReAct loop** (`internal/agent/evalharness_test.go`) — Runs the real loop against a scripted provider that records every request, so tests assert the trajectory (what was sent, dispatched and persisted) rather than the reply text. Runs in CI with no network or API key. `assertProtocolInvariants` enforces provider wire-format rules on every scenario. Validated by mutation testing: 9 of 9 deliberately introduced regressions were caught. `internal/agent` coverage 63.5% → 75.3%.

## [1.35.0] - 2026-07-25

### Security
- **`golang.org/x/text` bumped v0.3.7 → v0.30.0 (CVE-2022-32149)** — Denial of service in language tag parsing. The package is reachable from this build.

### Fixed
- **Telegram could hang on long replies containing an unbalanced code fence** — A reply over the 4096-character limit whose ``` fences did not pair up made the message splitter loop forever, so the message was never delivered, no error was reported, and the Telegram sender stopped processing further outbound messages. Long code-heavy answers were the common trigger.
- **Dangerous shell commands could evade the safety deny list** — Padded whitespace (`rm -rf  /`), reordered or split flags (`rm -fr /`, `rm -r -f /`), quote splicing (`r"m" -rf /`), wrapper commands (`sudo`, `env`, `nohup`, `timeout`), command substitution (`$(...)`, backticks), and `$IFS` separators all bypassed the previous substring matcher.
- **Telegram `allow_from` ignored numeric user IDs** — `IsAllowed` matched only usernames and display names, so a user following the README (which documents `"allow_from": ["123456789"]`) was locked out of their own bot. Numeric IDs now match, and they are the only identifier a user cannot change.

### Changed
- **Shell command screening rewritten** — Commands are now split into segments at unquoted separators, unwrapped, and matched against structural rules rather than literal substrings. This also removes false rejections such as `echo shutdown` and `ls | sha256sum`. It remains defence in depth, not a security boundary: isolation still requires an OS-level sandbox.
- **`ShellToolConfig.DenyList` is now additive** — Custom patterns apply on top of the built-in rules instead of replacing them, so configuration can tighten screening but not weaken it.

### Added
- Test coverage for `internal/channels` (47.5% → 59.8%) and a regression suite for shell command screening.
- **Panel review workflow** — A repo-scoped five-expert review (security, evals, experience, growth, Go systems) that analyses, debates and scores a change. Charters live in `.claude/skills/panel-review/references/experts.md` and are harness-portable. See the Panel Review section of `AGENTS.md`.

## [1.34.0] - 2026-06-06

> 1.33.0 and 1.34.0 were tagged from a release branch that was not merged
> back to `main` until 2026-07-25. Their dates therefore predate 1.31.0 and
> 1.32.0, which were released from `main` in the meantime.

### Changed
- **Prompt optimization (GEPA workflow)** — Core identity prompt reduced 457→356 words (22%). Variant A selected: structural cleanup preserves all behavioral guardrails with better organization. Tool descriptions now include tool name prefix for better function-calling disambiguation. Eval harness (all 24/24 weighted checks pass).

## [1.33.0] - 2026-06-05

### Added
- **Prompt optimization** — Core identity prompt reduced 411→299 words (27%). All 22 tool descriptions trimmed ~30-40%. Eval harness at `internal/agent/prompt_eval_test.go`.
- **MEMORY.md size cap** — Configurable `max_memory_size` (default 4KB). Auto-trims oldest entries on overflow.
- **Skill.Always field wired up** — Skills with `always: true` now inject full content into system prompt (was dead code).

### Fixed
- **Model prefix bug** — `StripProviderPrefix()` now called in `Chat()` and `ChatStream()` so provider prefixes (e.g., `nvidia/`) are stripped before sending to API.
## [1.32.0] - 2026-07-24

### Added
- **ConfigureTool for in-chat config management** — New `configure` tool allows listing available models and settings, switching the active model, adjusting settings like temperature and max_tokens, and viewing the current active configuration — all from within a conversation.

### Fixed
- **Model-centric routing fix** — Fixed model routing when using the model-centric config format (`models_config`). Provider is now correctly auto-detected from the model prefix.
- **Identity rewrite** — Updated workspace identity files (`IDENTITY.md`, `SOUL.md`, `USER.md`) for improved system prompt coherence.
- **Conversation coherence improvements** — Enhanced context assembly and prompt optimization for more coherent multi-turn conversations.

## [1.31.0] - 2026-07-24

### Added
- **ConfigureTool** — In-chat configuration management tool with `list`, `get`, `set`, and `save` operations for models, temperature, max_tokens, workspace, and other settings.

### Fixed
- **Model-centric routing** — Fixed model routing logic for the model-centric config format.
- **gofmt formatting** — Fixed formatting in 3 files.

## [1.30.0] - 2026-06-03

### Fixed
- **`<conversation_summary>` still leaking with weaker models** — Renamed internal compression tag from `<conversation_summary>` to `<ctx_compress>`. The old name was too semantically rich: weaker models (e.g., step-3.5-flash) saw "conversation summary" in context and responded to it even with v1.28.1's system prompt removal + output sanitization. The new name is semantically inert — models have no reason to reference it. Dogfooded with 7.5K Kubernetes deep-dive: zero tag leakage.

## [1.29.0] - 2026-06-03

### Added
- **Use case transcripts** — 5 detailed conversation transcripts in `tasks/use-cases.md` covering: Research + Code Generation, Self-Learning + Persistent Memory, Multi-Step Content Pipeline, Bug Investigation + Fix, and Skill Creation. Each includes exact tool schemas, parameters, execution paths, and expected outputs.
- **Filesystem alias tests** — 9 test functions across 35 assertions covering all 6 filesystem aliases (read_file, write_file, edit_file, list_dir, glob, grep).
- **Isolated unit tests** — Direct tests for `parseTasksArg`, `parseStepsArg`, `applyTemplates` with edge cases (empty arrays, overlapping template names, single-quoted JSON, invalid inputs).

### Fixed
- **Subagent maxTokens=500 truncated generated code** — Increased to 4096 so chain execution steps (e.g., code generation of ~100+ line Go files) complete without truncation. Also updated subagent system prompt from "max 500 tokens" to "max 4096 tokens".
- **applyTemplates() variable name collision** — Sorts template variable names by length descending before iterating, preventing `{{a}}` from partially matching inside `{{ab}}`.

## [1.28.1] - 2026-06-03

### Fixed
- **System prompt backfire (pink elephant)** — Removed all mentions of `<conversation_summary>` from the system prompt. The LLM was being primed to think about the tag, causing hallucinations of seeing it in the conversation. Defense is now purely structural (proper XML closing tags + output sanitization).

## [1.28.0] - 2026-06-03

### Fixed
- **`<conversation_summary>` leaking into LLM responses** — Three-layer fix:
  1. Added proper `</conversation_summary>` closing tag (was missing, LLM treated as unclosed XML)
  2. Added system prompt instruction telling LLM to never reference or output internal context tags
  3. Added `sanitizeResponse()` output sanitizer that strips any `<conversation_summary>` tags from responses (defense-in-depth)

## [1.27.0] - 2026-06-02

### Added
- **`chain_execution` tool** — Sequential multi-step subagent execution. Each step's output feeds as context to the next. Supports template substitution (`{{name}}` → prior step output), initial context, graceful step failure (subsequent steps continue), and cancellation. 12 tests.
- **`subagent_config` tool** — CRUD for YAML-based agent profile configs stored in `~/.joshbot/agents/`. Operations: `list`, `get`, `save`, `discover`. Each config defines model, temperature, max_tokens, system_prompt, tools, skills, and tags. 26 tests.
- **Auto-discovery of agent configs** — `~/.joshbot/agents/` directory scanned at startup, `*.yaml`/`*.yml` files loaded as named agent profiles.

### Fixed
- **Single-quote JSON parsing** — `parseTasksArg` now falls back to replacing single quotes with double quotes, handling LLMs that serialize arrays as single-quoted JSON strings.

### Other
- **GitHub Pages deploy** — `site/` directory (landing page + architecture docs) deployed to GitHub Pages on every release. URL set as repo homepage. Pages deploy job added to release workflow.

## [1.26.0] - 2026-06-01

### Fixed
- **Log format string bug** — `defaultLogger` had mismatched format verbs in structured log calls, causing potential panics on certain log levels.

## [1.25.0] - 2026-06-01

### Added
- **Poolside provider** — New provider registration for `poolside/laguna-m.1` with `ExtraBody` support for `chat_template_kwargs`.
- **`onboard --force` stdin hang fix** — Zero stdin pipe detection prevents blocking on first-time setup.

## [1.24.0] - 2026-05-31

### Fixed
- **exa-cli search JSON parsing** — Handles pretty-printed multi-line JSON output from exa-cli search results.

## [1.23.0] - 2026-05-31

### Changed
- **`CompressMessages` refactored** — Extracted `lastNonEmptyContent` helper, returns error on all-empty content instead of silently wrapping empty string in `<conversation_summary>` tags.

## [1.22.0] - 2026-05-31

### Added
- **`parallel_subagent` tool** — Fan-out independent tasks to subagents with configurable concurrency, semaphore-bounded goroutine pool, per-task success/failure reporting. 11 unit + 9 integration tests.
- **Subagent runner** — `internal/subagent/` package wrapping single-turn LLM calls with configurable model, temperature, max tokens, and timeout.

## [1.21.0] - 2026-05-31

### Added
- **Auto-skill-creation pipeline** — `SkillDetector` → `Extractor` → `Loader.Create` fully wired in `main.go` (lines 600-616). Tool usage patterns generate SKILL.md files automatically.

## [1.20.2] - 2026-05-31

### Fixed
- **HTTP 410 error on LLM calls** — Default model `arcee-ai/trinity-large-preview:free` was removed from OpenRouter, causing all API calls to fail with `API error (410)`. Changed default to `openrouter/free` (auto-routes to best available free model), updated all references in config, provider registry, context budget, docs, and tests.
- **Migration typo** — Config migration from v0→v1 wrote misspelled model name `arcee-ai/tranny-large-preview:free` (typo: "tranny") instead of the correct model. Fixed to migrate to `openrouter/free`. Hardenend migration test to assert exact expected model.
- **410 not triggering fallback** — `isFallbackStatusCode()` did not include 410 (Gone), so a deprecated model caused immediate failure instead of triggering fallback to another provider. Added 410 to the fallback status code list.

## [1.20.0] - 2026-05-19

### Added
- **CLI flags for `joshbot config`** — `--provider`, `--api-key`, `--api-base`, `--model`, `--set-default`, `--remove` flags for headless configuration
- **`joshbot version` command** — Shows the current version string
- **`internal/configure/` package** — Shared configurator API used by both CLI flags and interactive wizard, gating CLI/interactive parity with tests

### Fixed
- **Model config bugs** — `setDefaultProvider` no longer overwrites per-provider model with registry default; `configureProvider` auto-default now sets `agents.defaults.model`; NVIDIA provider registration now passes `p.Model` on creation and registration

### Changed
- `internal/config/config.go` — Added `JOSHBOT_NVIDIA_API_KEY` shorthand env var support with auto-`Enabled: true`
- `internal/config/config_test.go` — Added `TestMain()` to isolate tests from env var pollution
- Deduplicated `getProviderDisplayName` and `maskAPIKey` into `internal/configure/` package (removed from main.go)
- Replaced deprecated `strings.Title` with `cases.Title` from `golang.org/x/text`

## [1.19.0] - 2026-05-17

### Added

#### Intelligent Memory System
- **Structured Fact format** — Facts stored with SHA256-based `FactID`, category enum (`user_info`, `preference`, `project`, `decision`, `skill`, `system`), confidence scoring (0.0-1.0), source tracking, and deduplication
- **Memory search tool** (`memory_search`) — Keyword + category + tag search with relevance scoring (recency, confidence, access count, keyword match)
- **Markdown-backed persistence** — Facts stored in MEMORY.md with backward-compatible user-editable format
- **Metadata support** — `UserMetadata` struct for tracking memory version, preferences, and last updated
- **Fact reconciliation** — `ReconcileFacts()` merges new facts with existing memory via upsert + dedup + eviction (max 100 facts)
- **Learning extraction** — `learning.go` now extracts structured facts from conversations with LLM-based summarization
- **New files**: `internal/memory/fact.go`, `search.go`, `metadata.go`, `internal/tools/memory_tool.go`

#### Skill Self-Creation
- **Skill Detection** — Weighted heuristic scoring system (`SkillDetector`) that detects skill-worthy patterns from conversation traces (3+ tool use triggers, repeated command patterns, explicit skill creation requests). Threshold: ≥2.0 confidence
- **LLM-based Skill Extraction** — `Extractor` generates valid SKILL.md files from conversation traces using an LLM prompt
- **Skill Validation** — `ValidateSkill()` checks YAML frontmatter, required fields, name uniqueness, and body content
- **Skill Registry Tool** (`skill_registry`) — Exposes `list`, `create`, and `delete` actions to the ReAct loop
- **Skill creation flow** — `CreateSkill()` writes to `~/.joshbot/workspace/skills/{name}/SKILL.md`, auto-discovered by the skills Loader
- **New files**: `internal/skills/detection.go`, `extraction.go`, `validation.go`, `detection_test.go`, `internal/tools/skill_tool.go`

### Changed
- `internal/agent/agent.go` — Wire skill detection into reactLoop (after each iteration and after processing)
- `internal/agent/context.go` — `BuildSmartPrompt` uses strings.Builder, extracted methods
- `internal/learning/learning.go` — Extracted `saveSummary` and `heuristicFallback` methods
- `internal/memory/memory.go` — `WriteFacts`, `ReconcileFacts`, structured markdown output with categorized sections
- `internal/skills/skills.go` — Added `Create()`, `Delete()`, `List()`, `Invalidate()` methods on Loader
- `internal/tools/registry.go` — Registers SkillRegistryTool alongside defaults

## [1.18.0] - 2026-05-17

### Changed
- **AGENTS.md rewritten** — Accurate LOC count (~16,000 non-test Go), Go 1.24.0, correct interface signatures
- **Code simplifications** — Simplified `cleanCommand`, `normalizeUsername`, `joinParts`, `stripHTML`
- **Schema building deduplication** — Replaced duplicated schema building in `toolToProviderTool` with `GenerateSchema`
- **Dead code removal** — Removed `FormatToolResult`, `FormatAssistantToolCalls`, `stringsSplitN`
- **Regex compilation fix** — Eliminated regex in `extractStatusCode`, fixed false positive on port numbers
- **Provider normalization** — Simplified `normalizeProviderName` with case-insensitive lookup

### Added
- Unit tests for `scanStatusCode`, `scanAnyStatusCode`, `normalizeProviderName`

## [1.17.1] - 2026-04-02

### Fixed

- **Broken MCP package removed** — `internal/mcp/` referenced undefined types from MCP SDK v1.4.0, blocking `go vet` and CI
- **Debug output leaks** — replaced 5 `fmt.Printf("[DEBUG]...")` statements in copilot auth with structured `log.Debug()`
- **Checksum verification bypass** — `install.sh` now exits on checksum mismatch instead of continuing with potentially corrupted binary

### Added

- **Smoke tests for 5 zero-coverage packages** — heartbeat (7 tests), skills (14 tests), service (4 tests), pkg/bus (1 test), copilot (6 tests)
- **SECURITY.md** — vulnerability reporting process, security best practices, and architecture notes
- **VERSION file** — proper version tracking for releases

### Changed

- **uninstall.sh rewritten** — now handles Go binary removal, systemd/launchd services, and legacy pipx installation
- **docker-compose.yml** — removed deprecated `version: '3.8'` key
- **CHANGELOG.md** — backfilled missing v1.13-v1.15 entries

## [1.17.0] - 2026-03-05

### Added

#### Async Tools for Long-Running Operations
- **AsyncTool interface** - Tools can implement async execution for background tasks
- **Auto-detection** - Commands like `python`, `npm run`, `make`, `docker build` automatically run async
- **Explicit control** - `async: true` parameter to force background execution
- **Callback notifications** - Background task completion delivered via message bus or CLI
- **Timeout prevention** - Operations can run longer than 60 seconds without timeout errors
- **Better UX**: "Started in background, I'll notify you when done."

#### Debug Logging
- **`--debug` flag** for agent and gateway commands to enable detailed troubleshooting logs
- **HTTP response logging** - Log status codes and model information
- **LLM response details** - Log content length, tool calls, and finish reasons
- **Empty content detection** - Warn when LLM returns empty responses after tool execution

## [1.16.0] - 2026-03-04

### Added

#### Model-Centric Configuration
- **New `models_config` format** - Simplified model configuration with provider auto-detection
- **Fallback chains** - Configure multiple models; automatically try next if primary fails
- **Provider auto-detection** - Model prefixes (`anthropic/`, `groq/`, `ollama/`, etc.) automatically set API base URL
- **Supported providers**: Anthropic, OpenAI, Groq, Ollama, OpenRouter, NVIDIA NIM, DeepSeek, Google Gemini, Cerebras
- **Environment variable support**: `JOSHBOT_MODELS_CONFIG__MODELS__0__NAME`, etc.
- **Backward compatible** - Legacy `providers` format still supported

#### System Prompt Caching
- **Intelligent caching** - Static system prompt cached in memory, reducing file I/O on every message
- **mtime-based invalidation** - Cache automatically rebuilds when source files change
- **Tracked files**: AGENTS.md, SOUL.md, USER.md, TOOLS.md, IDENTITY.md, memory/MEMORY.md, skills/*/SKILL.md
- **Force refresh** - `InvalidatePromptCache()` for programmatic cache clearing

### Changed

- Configuration now supports both model-centric and provider-centric formats
- Faster response times due to reduced file I/O

## [1.15.0] - 2026-03-01

### Added

#### GitHub Copilot Integration
- **GitHub Copilot LLM provider** with OAuth device code flow authentication
- **Token management** with automatic refresh and expiry detection
- **Streaming support** for Copilot chat completions
- **Model listing** via Copilot API

#### Subagent System
- **Spawn tool** for creating isolated subagent tasks
- **Subagent isolation** with separate contexts and memory
- **Background execution** for long-running operations

## [1.14.0] - 2026-02-28

### Added

#### MCP (Model Context Protocol) Support
- **MCP server connections** via HTTP/SSE and stdio transports
- **Dynamic tool discovery** from connected MCP servers
- **Tool registration** with joshbot's tool registry

#### Cron Scheduling
- **Recurring task scheduler** with cron expression support
- **Automatic task execution** in background subagents
- **Task persistence** across restarts

### Fixed

- Memory consolidation race conditions during idle periods
- Session file corruption on abrupt shutdowns

## [1.13.0] - 2026-02-27

### Added

#### Heartbeat System
- **Periodic health checks** for self-monitoring
- **Automatic maintenance tasks** during idle periods
- **Memory consolidation** triggered by heartbeat

#### Learning System
- **Cross-session learning** from user feedback
- **Pattern recognition** for common tasks
- **Knowledge graph** for persistent entity relationships

### Changed

- Improved error messages for provider connection failures
- Better handling of rate limits across all providers

## [1.12.1] - 2026-02-25

### Fixed

- **Model not updating when changing providers** - `joshbot config` now correctly updates the default model when switching providers, preventing 404 errors with NVIDIA NIM
- **Missing tool_call_id field** - Tool result messages now correctly include `tool_call_id`, fixing "missing field tool_call_id" errors with strict providers like Arcee AI

## [1.12.0] - 2026-02-24

### Added

#### Web Fetch Enhancement
- **Exa crawl integration** for web_fetch tool to handle JavaScript-rendered pages
- Improved content extraction from dynamic websites

### Fixed

- **Version display** - Release binaries now show actual version instead of "dev"
  - Fixed ldflags in GoReleaser, CI workflow, and Dockerfile
- **Status command** - Telegram and Workspace restricted now show "enabled"/"disabled" instead of "(exists)"

## [1.11.0] - 2026-02-24

### Added

#### Enhanced Ollama Integration
- **Model listing in configure wizard** - Fetches and displays available Ollama models
- **`--model` flag** for `agent` and `onboard` commands to override model at runtime
- **Configurable timeout** for Ollama provider (default 300s for CPU-only)
- **CPU tips** displayed after Ollama configuration

### Changed

- **No fallback on Ollama 404** - "Model not found" errors require user to `ollama pull <model>`
- Improved error handling with provider-aware fallback logic

## [1.1.0] - 2026-02-21

### Added

#### Interactive Telegram Setup
- Telegram setup wizard integrated into `joshbot onboard` (Step 4)
- Guides users through @BotFather bot creation
- Validates bot token via `getMe` API before saving
- Optional allowed usernames configuration
- Auto-saves to config without manual editing

#### Service Management
- `joshbot service install`: Install joshbot as a system service
- `joshbot service uninstall`: Remove the system service
- `joshbot service status`: Check service status
- **Systemd support** (Linux): Service installed to `/etc/systemd/system/joshbot.service`
- **Launchd support** (macOS): Service installed to `~/Library/LaunchAgents/com.joshbot.plist`
- Auto-start on boot with proper logging

#### Enhanced Onboard Flow
- Step 1: API key setup
- Step 2: Personality selection
- Step 3: Model selection
- Step 4: Telegram setup (optional)
- Step 5: Service installation (recommended for Telegram users)
- Explains why service install is needed for Telegram bots

### Changed

- Onboard now offers to start gateway automatically after Telegram setup
- Telegram token validation happens during setup (not at runtime)

## [1.0.0] - 2026-02-21

### Migration Notes

This release marks a complete rewrite of joshbot from Python to Go. The new Go implementation
offers improved performance, simpler deployment, and a more robust architecture. 

**Key changes:**
- Configuration from previous Python version is **not** compatible
- Memory files (MEMORY.md, HISTORY.md) in `~/.joshbot/` remain compatible
- Sessions in `~/.joshbot/sessions/` remain compatible
- Skills in `workspace/skills/` remain compatible
- Run `./joshbot onboard` to set up fresh configuration

### Added

#### Core Architecture
- Complete Go implementation (~3,600 LOC) with goroutine-based concurrency
- Message bus architecture decoupling chat channels from the agent loop
- ReAct agent loop with tool execution and reflection cycles (max 20 iterations)
- Multi-provider LLM support via OpenRouter-compatible APIs

#### Memory System
- **MEMORY.md**: Persistent long-term memory, always included in context
- **HISTORY.md**: Searchable event log (grep-based) for recent context
- Self-learning memory consolidation during idle periods
- Context compression for small models with token budgeting

#### Skills System
- Skill discovery from `workspace/skills/{skill}/SKILL.md` files
- Progressive loading: summary on first use, full content after first execution
- YAML frontmatter for skill metadata (name, triggers, description)

#### Tools
- Filesystem tool: read, write, list, glob, grep operations
- Shell tool: command execution with safety deny-list
- Web tool: search and fetch capabilities
- Message tool: send messages to Telegram/CLI
- Spawn tool: create subagents for isolated long-running tasks
- Cron tool: schedule recurring tasks

#### Proactive Behavior
- **Cron scheduling service**: Background scheduler for periodic tasks
- **Heartbeat**: Periodic health checks and self-maintenance tasks
- Subagent runner for background task isolation

#### Channels
- **Telegram**: Full bot integration with commands and inline queries
- **CLI**: Interactive terminal mode with readline support

#### CLI & Configuration
- `joshbot onboard`: First-time setup wizard
- `joshbot agent`: Interactive CLI mode
- `joshbot gateway`: Telegram + all channels mode
- `joshbot status`: Show configuration and status
- `--force` flag: Force fresh onboarding (skips existing config check)
- `--keep-data` flag: Preserve memory and sessions during re-onboarding
- Configuration via `~/.joshbot/config.json` with `JOSHBOT_` env var prefix

### Changed

- Default model: `anthropic/claude-3.5-sonnet` via OpenRouter
- Default log level: WARNING (cleaner output)
- Session format: JSONL files in `~/.joshbot/sessions/`
- Architecture: Channel-based message bus (publish/subscribe pattern)

### Removed

- Python runtime dependency
- litellm library (replaced with native HTTP client)
- pip/pipx installation (Go binary distribution)
- Python virtual environment management
