# Project guidance for wavez

[DESIGN.md](DESIGN.md) says what wavez is: gates, a checkable goal, name-based
refactors, and a benchmark that run under a coding agent. The one place it
calls a model is the route question, which is off by default. This file
holds the traps that are not visible from the code.

- Every claim about wavez making an agent better is settled by
  `wavez bench`, with the baseline arm beside it. A change to a gate, the
  hook output, or the skill text lands with a before and after from the same
  task, and a difference the report calls noise is not a result
- A benchmark run bills a Claude subscription. Use a small model for
  plumbing checks and say which model served a number when quoting it
- A check that could not run abstains. Never turn a missing binary, a
  timeout, or a toolchain error into a failure the agent is asked to fix
- Text a hook hands the agent is paid for on every later turn of that
  session. Say nothing on a pass and keep a failure to the lines that carry
  a diagnostic
- Package patterns passed to `go` are `./`-prefixed. An unprefixed
  `internal/x` resolves against the standard library and fails with
  `is not in std`, which reads as a broken tree
- A helper that walks paths upward stops when the parent equals the child,
  because `filepath.Dir(".")` is `"."` and never reaches `/`
- The refactor commands shell out to `gopls`, and their tests skip when it is
  not on PATH, so a green run without gopls has not tested them
- No test calls a model or the network. The harness tests use a fake `claude`
  script, and a live run is something a person starts
- A test that reads or writes user-level state sets
  `t.Setenv("HOME", t.TempDir())` first, since `aragonite/transcript` looks
  for sessions under the home directory
- `jj git push` fires no git hook, so `mise run jj:push` is what runs the
  pre-push checks. A checkout without jj uses git and runs
  `mise exec -- hk check --all` by hand
- Text for the person goes through `systemMessage`, the status line, or the
  report page. `additionalContext` on a Stop event continues the turn, so it
  is only for something the agent has to act on
- `wavez statusline` runs after every message. It reads files and starts no
  process
- The system's `golangci-lint` may be older than CI's and refuse this
  module's Go version. Match the version in `.config/mise/conf.d/` before
  trusting a local lint run
- `go build` without `-o` in a `main` package writes a binary into the tree.
  The gates build with `go list -export`
- The golden pages under `internal/report/testdata` regenerate with
  `go test ./internal/report -update`. No other package defines the flag
- The stop-stage checks are off by default (`stop_checks`). A change that
  makes any default run more at the end of a turn needs a benchmark showing
  it is worth the wall clock
- A `go` build of a tree under a new path is a cold build of the module's own
  packages, whatever the cache holds: a fresh worktree of Hatchet compiles
  for 43 seconds where the old path takes one. Time a check in the kind of
  directory it will run in
- `shellSegments` drops here-document bodies itself. Passing it a command
  that already went through `withoutHeredocs` drops the lines after the
  first body as well
- `filepath.Abs` comes before any walk up from a directory named by hand.
  `wavez check` run from a subdirectory once took "." for the root and
  reported nothing to check
- The Go build and test commands carry `-trimpath`, and `untrimmed` puts the
  directories back into a panic's trace. A new go command in the gates needs
  the flag too, or it compiles the module again beside the others
- A pattern handed to `git grep -E` is written in POSIX classes. Git built
  without PCRE, as on macOS, has no `\s` or `\b`, and a pattern that uses
  them matches nothing there without an error
- A benchmark runs from a binary named `wavez` with `detest` beside it and
  the lint binary on PATH. The model is told to run `wavez`, and a run from
  a binary under another name once measured sixty sessions of "command not
  found"; `bench run` now refuses that, but not a missing `detest`
- CI's hooks job fails an added or modified file over 1 MB, and
  `bench/records.jsonl` is the one that grows. A record keeps the first line of each check, not the
  script; when the file nears the limit again, move the oldest runs out
