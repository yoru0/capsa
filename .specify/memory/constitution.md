<!--
Sync Impact Report
- Version change: (template) → 1.0.0
- Modified principles: all template placeholders replaced (initial ratification)
  - I. Rules Fidelity
  - II. Test-First Game Logic (NON-NEGOTIABLE)
  - III. Engine/UI Separation (NON-NEGOTIABLE)
  - IV. Idiomatic Go per go.dev
  - V. Robust Player Input
  - VI. Standard Library Only (NON-NEGOTIABLE)
- Added sections: Scope & Constraints; Development Workflow & Human Review Gate
- Removed sections: none
- Deferred TODOs: none
- Templates: not modified (dependent templates read this file at runtime)
-->

# Capsa Constitution

Capsa is a terminal-based card game written in Go. It is a working game that will keep growing,
and a portfolio piece where code quality is a first-class goal.

## Core Principles

### I. Rules Fidelity

- `README.md` is the single source of truth for game rules (suit and rank order, opening rule,
  turn flow, round reset, winning rule, combos).
- Every rule in the README MUST be covered by at least one automated test.
- A rule change MUST follow this order within one change: update `README.md` → add or update a
  failing test → change the code.

Rationale: rules may evolve; keeping the README, tests, and code in lockstep prevents the game
from silently drifting away from its documented behavior.

### II. Test-First Game Logic (NON-NEGOTIABLE)

- Game logic (card, deck, combo, player, turn, round, and winner behavior) MUST be developed
  test-first: write a failing test, make it pass, then refactor.
- UI and menu code MUST be tested where practical; untested UI paths MUST stay thin and delegate
  to tested logic.
- Bug fixes in game logic MUST start with a test that reproduces the bug.

Rationale: the rules engine is where correctness matters most and where past bugs occurred.

### III. Engine/UI Separation (NON-NEGOTIABLE)

- Game logic MUST NOT perform terminal I/O: no reading stdin, no printing to stdout/stderr,
  no clearing the screen.
- All terminal input and output MUST live in UI/presentation packages that call into the engine.
- The engine MUST be fully exercisable from tests without simulating a terminal.

Rationale: keeps the engine testable and lets the game grow (new front-ends, bots) without
rewriting rules.

### IV. Idiomatic Go per go.dev

- Code MUST follow the official Go guidance, which is authoritative and wins any conflict:
  - Effective Go — https://go.dev/doc/effective_go
  - Go Doc Comments — https://go.dev/doc/comment
  - How to Write Go Code — https://go.dev/doc/code
  - Organizing a Go module — https://go.dev/doc/modules/layout
  - Go FAQ — https://go.dev/doc/faq
  - Go Code Review Comments — https://go.dev/wiki/CodeReviewComments
- Where these sources are silent (e.g., file naming), contributors (human or AI) MUST ask the
  maintainer rather than invent a convention.
- Errors: functions MUST return `error` values for expected failures; `panic` MUST NOT be used
  for control flow, and `os.Exit` MUST NOT appear outside `package main`.
- Comments: every package MUST have exactly one package comment; exported identifiers MUST have
  doc comments per Go Doc Comments; inline comments MAY explain *why* when not obvious and
  MUST NOT restate *what* the code does.
- This principle applies to all code. Existing non-compliant code is technical debt to be
  resolved through a planned refactor.

Rationale: following the language's own guidance makes the code idiomatic, reviewable, and
credible as a portfolio piece.

### V. Robust Player Input

- Invalid player input (bad card picks, invalid or non-beating combos, malformed text) MUST NOT
  crash the game or forfeit the player's turn.
- The game MUST re-prompt with a clear message stating what was wrong.
- Input-handling behavior MUST be covered by tests.

Rationale: a terminal game is only as good as its tolerance for typos.

### VI. Standard Library Only (NON-NEGOTIABLE)

- The module MUST depend only on the Go standard library.
- Adding any third-party dependency requires explicit maintainer approval before it is
  introduced.

Rationale: zero dependencies keeps the build simple, portable, and fully reviewable.

## Scope & Constraints

- Language: Go (version per `go.mod`); terminal interface; local multiplayer up to 4 players;
  in-memory game state.
- Layout follows "Organizing a Go module": commands under `cmd/`, non-public packages under
  `internal/`.
- Multi-game support (games other than Capsa) is deliberately out of scope for now; abstractions
  for it MUST NOT be introduced speculatively.

## Development Workflow & Human Review Gate

- Quality gates: every change MUST pass `gofmt`, `go vet ./...`, and `go test ./...`.
- Commit messages MUST follow Conventional Commits (`feat:`, `fix:`, `test:`, `refactor:`,
  `docs:`, `chore:`).
- Human Review Gate (NON-NEGOTIABLE): AI agents MAY edit files and run the quality gates but
  MUST NOT commit, push, or add dependencies. The maintainer reviews, commits, and pushes.

## Governance

- This constitution supersedes other practices for this repository.
- The maintainer may amend it at any time. Each amendment updates the version footer using
  semantic versioning (MAJOR: principle removed or redefined; MINOR: principle or section added
  or materially expanded; PATCH: clarifications and wording).
- Every `/speckit-plan` MUST include a constitution check against these principles; any deviation
  from a non-NON-NEGOTIABLE principle MUST be explicitly justified in the plan. NON-NEGOTIABLE
  principles admit no exceptions.

**Version**: 1.0.0 | **Ratified**: 2026-11-28 | **Last Amended**: 2026-11-28
