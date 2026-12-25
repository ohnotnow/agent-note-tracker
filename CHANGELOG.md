# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.15.2] - 2026-12-25
### Changed
- The release workflow uses action-gh-release v3.0.6.

## [1.15.1] - 2026-12-12
### Changed
- Dependency updates: `modernc.org/sqlite` v1.64.0, `go-isatty` v0.0.24 and `golang.org/x/sys` v0.49.0. The newer `x/sys` fixes GO-2026-5024, a Windows-only issue that `ant` never called.
- Building `ant` from source now needs Go 1.26 or later, because the newer `modernc.org/sqlite` requires it.
- The release workflow pins its GitHub Actions by commit SHA and moves to their current major versions, runs `go mod verify`, and uses govulncheck v1.11.0.

## [1.15.0] - 2026-12-08
### Added
- `ant handover export` prints the newest handover as markdown, the same as `ant export <id>`, so it can be piped straight into a markdown reader. Unlike `ant handover` it does not mark the entry as shown, so reading it yourself doesn't let a session edit it without reading it first.

## [1.14.2] - 2026-11-16
### Changed
- Release builds now use the latest stable Go toolchain (`check-latest: true`), and the release workflow runs `govulncheck` before building. No changes to `ant` itself.

## [1.14.1] - 2026-11-07
### Fixed
- `ant handover create --help` (or `-h`) in a project with no `ant init` yet failed with the "uninitialised" error instead of printing the usage. Help is only spotted as the first argument after `create`, so `ant handover create --body x --help` before init still gives the error.

### Changed
- `ant self-update` no longer runs the new binary's `install-skills --dry-run` after updating, which listed every file and always said to run `install-skills` even when nothing had changed. It now prints one line: "The skill may have changed too. Run 'ant install-skills --dry-run' to see." `ant version` still reports whether the installed skill matches. The first update *from* 1.14.0 still shows the old listing, because that update runs 1.14.0's code.
- The README explains how to install the skill for OpenCode (nothing extra: it already reads `~/.claude/skills`) and Codex (`ant install-skills --dir ~/.codex`). The `--dir` help now says it installs into a config directory other than `~/.claude`.

## [1.14.0] - 2026-11-06
### Added
- `ant install-skills` installs the Claude Code skill that is now built into the binary, so a binary and its skill always come from the same release. Missing files are added, identical ones left alone, and a changed copy is replaced only after a `[y/N/d]` prompt (`d` shows the diff), or with `--force`. With no terminal on stdin, as an agent has, a changed copy is left alone and listed rather than prompted for. `--dry-run` only reports; `--dir` picks another Claude config directory.
- `ant version` now says whether the installed skill matches the one in the binary.
- `ant self-update` runs the new binary's `install-skills --dry-run` after updating, so you see at once whether the skill changed.

## [1.13.0 - 1.12.0] - 2026-11-01
### Fixed
- `ant edit` without `--body` (changing only `--kind`, `--issue`, `--title`, `--supersedes` or `--unsupersede`) hung when stdin was an open pipe, which is what an agent's shell gives every command. It tried to read a replacement body from stdin and waited for an end-of-input that never came.

### Changed
- `ant edit` no longer reads a body from stdin unless you pass `--body -`. `echo "new body" | ant edit <id>` now ignores the pipe; use `--body -` instead. `ant add` and `ant append` still read stdin when `--body` is omitted.

## [1.11.0] - 2026-10-15
### Added
- A `handover` kind for "where a session got to and what's next", with two commands. `ant handover` prints the newest handover in full, in the same shape as `ant show`, and marks it read so the session can `append` to it. It picks the most recently created handover rather than following supersedes links, so a chain linked wrongly by hand can't hide the current note. `ant handover create` takes the same flags as `ant add`, sets the kind to `handover` and supersedes the previous handover automatically; it refuses `--kind` and `--supersedes`, since either would break the chain. Shell completion knows the new command and kind. The skill now reads `ant handover` at session start and steers standing rules into the project's `CLAUDE.md` instead of the handover, where they would otherwise pile up across a stack of superseded notes.

## [1.10.0] - 2026-10-09
### Added
- `ant show` now lists the entries connected to this one by id, worked out from the bodies on every read, so nothing is stored and nothing goes stale. `mentions` are the entries this body cites and `mentioned_by` are the entries whose bodies cite this one, each with its title so a mistyped or lookalike id stands out next to a title that doesn't fit. `not_in_notebook` lists ids with the project prefix that match no entry; these are often `ait` issues, since projects tend to share one prefix, so they are listed neutrally rather than as typos. Only standalone ids with the project's own prefix count, and dotted `ait` child ids (`x-AbCdE.3`) are ignored. Each key is omitted when empty.
- An entry can declare that it supersedes an older one: `ant add --supersedes <id> [--supersedes-reason "<which part>"]`, or later with `ant edit <id> --supersedes <id>`; `--unsupersede <id>` removes a wrong link. The older entry's `show` output then leads with `superseded_by` (id, title, reason), so a reader who stops early still sees it, and its rows in `list`, `recent`, `search`, `for` and `foundation` carry a `superseded_by` marker. `list --human` shows "(superseded by …)" after the title and `export` adds it to the frontmatter. Changing links on `edit` doesn't need a prior `show`, since the body is untouched. The target must exist and is checked before anything is written. Schema migration v3 adds a `links` table; deleting an entry removes its links.

### Fixed
- Deleting the newest entry let the next `ant add` reuse its id, so any body citing the deleted entry silently pointed at the new one. Ids are now never reused. Existing notebooks pick this up with no migration.
- Changing the prefix with `ant init --prefix` rewrote every entry's id but left ids cited in bodies on the old prefix. Cited ids belonging to the notebook's own entries are now rewritten in the same transaction; other ids sharing the old prefix, such as `ait` issues, are left alone.

## [1.8.0 - 1.9.0] - 2026-09-19
### Added
- Guards against blind writes, mirrored in `ait` (same flags, same error codes). `ant edit` refuses an empty body outright (an empty heredoc on `--body -` used to reach the store and fail as an `internal_error`; it is now a `validation_error` before anything is touched). A replacement body under half the length of the existing one is refused with a new `shrink` error unless `--force` is passed, on the theory that a diff or a summary was sent where the whole text was expected; growing a body is never questioned and bodies under 200 characters are exempt. And when `CLAUDE_CODE_SESSION_ID` is set (Claude Code sets it for every command an agent runs), `ant show` now records the session and time against the entry, and `ant edit --body/--title/--human` refuses with a new `unread` error unless that same session showed the entry within the last hour. Runs with no session id, i.e. a person in a terminal, are never checked. The override flag is deliberately long: `--dangerously-skip-read-check`. Schema migration v2 adds the two `shown_*` columns. This came out of a session where an agent overwrote a hand-written entry it had never read; the hour-long window exists because context compaction keeps the session id but not the memory of what was read.
- `ant add --human` opens `$EDITOR` (falling back to `vi`) to write the body, matching `ait create --human`. The editor holds the body only; pass `--title` alongside if you want one. An empty save is rejected rather than creating an empty entry, and `--human` cannot be combined with `--body`.

### Changed
- `ant edit --visual` is now `ant edit --human`, matching the flag name on `ait update`. `--visual` is still accepted as an input-only alias (like `--type` and `--description`), so existing scripts and muscle memory keep working; help text, completion, and docs use `--human`.

## [1.7.0] - 2026-08-29
### Fixed
- The self-update redirect for go-install users printed `go install github.com/ohnotnow/agent-note-tracker@latest`, a command that could never work: `go.mod` declared the bare module name `agent-note-tracker`, and Go refuses to install a module whose declared path doesn't match the path you asked for. The module is now declared under its full GitHub path and the hint points at `github.com/ohnotnow/agent-note-tracker/cmd/ant@latest`, which installs a binary actually named `ant`. Mirrors the same fix in the sibling `ait` tool (v1.15.0). `go install` works from this release's tag onwards.

### Changed
- The main package moved from the repository root to `cmd/ant/` in support of the above (with `go install`, the binary is named after the last element of the package path). Local builds are now `go build -o ant ./cmd/ant`; release builds and docs updated to match. No change to the CLI itself.

## [1.6.0] - 2026-07-12
### Added
- `ant init` JSON output gains a `note` field ("no .git directory — not adding .ant/ to .gitignore") when the gitignore step is skipped because the project isn't a git repository yet. Previously the skip was silent, leaving you to discover it at the next `git status`. Mirrors `ait`'s behaviour.

## [1.5.0] - 2026-06-07
### Added
- `ant update` accepted as an alias for `ant edit`, matching the sibling `ait` tool (which takes both). Continues the `create`/`add` aliasing from 1.4.2. Input-only — output, help, and docs still use `edit`.
- `--type` and `--description` accepted as input aliases for `--kind` and `--body` on `add`, `edit`, `list`, and `export`, matching `ait`'s flag names. Output keys are unchanged (still `kind`). Supplying both spellings of the same field at once is rejected.
- `usage` error code in the JSON error-envelope vocabulary, paired with shell exit code `64` (`EX_USAGE`) for command-line grammar mistakes — mirroring `ait`, so a wrapper can read the same signal from both tools.

### Changed
- Command-line grammar failures (unknown command, unknown flag, a missing or extra positional argument, mutually-exclusive flags, a `--db` with no value) now return error code `usage` and exit `64`, rather than `validation_error`/`internal_error` at exit `1`. Genuine value errors (empty body, an unparseable `--since`, an out-of-range `--limit`) still use `validation_error` at exit `1`.

### Fixed
- An invalid or unknown flag no longer dumps Go's raw `flag`-package usage block to stderr alongside the JSON error. Only the clean `{"error": …}` envelope is emitted now — for example `ant list --tree` previously printed a usage block plus an `internal_error`, and now returns just a `usage` envelope.

## [1.4.2] - 2026-05-16
### Added
- `ant create` as an alias for `ant add`. Matches the verb used by the sibling `ait` tool, so agents juggling both no longer trip over the differing command names.

## [1.4.1] - 2026-05-15
### Changed
- `ant --version` and `ant -v` now work as aliases for `ant version`, matching `--help`/`-h` and the convention used by `ait`.
- The "newer version available" hint now ends with "or run `ant self-update`", so the next step is visible inline rather than only in the docs.

## [1.4.0] - 2026-05-15
### Added
- `ant append <id>` command. Joins new content onto an existing entry's body with a blank-line-flanked markdown `---` rule, so the entry still renders as distinct sections when exported through a markdown viewer. Supports `--body <text>`, `--body @<file>`, `--body -` for explicit stdin, and implicit stdin when `--body` is omitted.
- `--body -` recognised by `add`, `edit`, and `append` as an explicit stdin source, in line with common Unix tool convention. The implicit "no `--body`, read stdin" behaviour is unchanged.
- Unknown-command hint when the typed verb matches a conventional kind (e.g. `ant note add ...` → suggests `ant add --kind note ...`). Aimed at the `ait`/`ant` muscle-memory slip.

### Changed
- `add`, `edit`, and `append` `--help` output now includes a single-quoted heredoc example.

## [1.3.0] - 2026-05-04
### Added
- `ant self-update` command. Downloads the matching binary for your OS/arch from the latest GitHub release, verifies it against the published `SHA256SUMS`, and atomically replaces the running executable. Release notes appear inside the confirmation prompt.
- `--check` flag on `self-update` reports availability without installing (exit 0 = current, 1 = newer available, 2 = lookup failed).
- `--yes` flag on `self-update` skips the confirmation prompt for non-interactive use.
- Short-circuits for installs that shouldn't self-update: dev builds refuse, Homebrew and `go install` installs point you at the right tool, and unwriteable install dirs report up front rather than failing partway.

### Changed
- Internal: introduced `ExitWithCode` so commands can request a specific shell exit status, and a "silent exit" path that skips the JSON error envelope when a non-zero exit isn't actually an error condition (used by `self-update --check`).

## [1.2.1] - 2026-05-04
### Changed
- Release workflow now publishes a `SHA256SUMS` file alongside the cross-platform binaries, so downloaders (and `self-update` from v1.3.0) can verify their build.

## [1.2.0] - 2026-05-04
### Added
- Shell completion now suggests entry ids for `show`, `edit`, `delete`, and `export` (bash and zsh). Type `ant show ant-<tab>` and the shell will offer matching ids sourced from `ant list`.
- Zsh completion gained per-flag descriptions for `add`, `edit`, and `export`, and now distinguishes positional id completion from flag-value completion.

## [1.1.0] - 2026-05-03
### Added
- Structured JSON error envelope on stderr (`{"error": {"code", "message"}}`) with a stable code vocabulary (`not_found`, `validation_error`, `conflict`, `confirmation_required`, `uninitialised`, `internal_error`) — agents can branch on `code` instead of string-matching stderr text. Mirrors `ait`'s vocabulary so a single switch works across both tools.
- `--long` flag on `add`, `edit`, and `delete` to return the full entry record. Default output is now the slim projection.

### Changed
- Slim JSON is now the default response for `add`, `edit`, `delete`, `list`, `recent`, `search`, `for`, and `foundation`. Pass `--long` (or use `show`) for the full body.
- List-style commands (`list`, `recent`, `search`, `for`, `export --json`) now wrap results in `{"entries": [...]}` rather than emitting a bare array, leaving room for sibling fields (counts, cursors) without breaking consumers.

## [1.0.0] - 2026-05-03
First stable release. No code changes from `v0.3.0` — this tag marks the public API (commands, flags, JSON shapes) as stable enough to commit to semver going forward.

## [0.3.0] - 2026-05-02

## [0.2.0] - 2026-05-02

## [0.1.1] - 2026-05-01

## [0.1.0] - 2026-05-01

[Unreleased]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.15.2...HEAD
[1.15.2]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.15.1...v1.15.2
[1.15.1]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.15.0...v1.15.1
[1.15.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.14.2...v1.15.0
[1.14.2]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.14.1...v1.14.2
[1.14.1]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.14.0...v1.14.1
[1.14.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.13.0...v1.14.0
[1.12.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.11.0...v1.12.0
[1.11.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.10.0...v1.11.0
[1.10.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.9.0...v1.10.0
[1.8.0 - 1.9.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.7.0...v1.9.0
[1.7.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.4.2...v1.5.0
[1.4.2]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.4.1...v1.4.2
[1.4.1]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.2.1...v1.3.0
[1.2.1]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/ohnotnow/agent-note-tracker/compare/v0.3.0...v1.0.0
[0.3.0]: https://github.com/ohnotnow/agent-note-tracker/releases/tag/v0.3.0
[0.2.0]: https://github.com/ohnotnow/agent-note-tracker/releases/tag/v0.2.0
[0.1.1]: https://github.com/ohnotnow/agent-note-tracker/releases/tag/v0.1.1
[0.1.0]: https://github.com/ohnotnow/agent-note-tracker/releases/tag/v0.1.0
