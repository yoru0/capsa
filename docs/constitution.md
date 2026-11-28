# Capsa Constitution

Capsa is a Capsa card game written in Go, played from a terminal or a web browser. It is a
working game that will keep growing, and a portfolio piece where code quality is a first-class
goal.

This document holds the project's non-negotiable rules. It applies to every contributor, human or
AI, regardless of which planning tool is in use.

## Core Principles

### I. Specs Are the Source of Truth

- `openspec/specs/` is the single source of truth for game rules and system behavior.
- Any change to specified behavior MUST go through an OpenSpec change, in this order: spec delta →
  failing test → code. The change is archived into `openspec/specs/` once it is merged.
- Every scenario in `openspec/specs/` MUST be covered by at least one automated test.
- `README.md` is player-facing documentation. It MUST NOT contradict the specs and MUST be updated
  when a rule changes.
- Transition: until the game rules are captured in `openspec/specs/` (by the first change that
  touches them), `README.md` describes the current rules.

Rationale: one authoritative, testable description of behavior prevents the game from silently
drifting away from what it is supposed to do.

### II. Test-First Game Logic (NON-NEGOTIABLE)

- Game logic (card, deck, combo, player, turn, round, and winner behavior) MUST be developed
  test-first: write a failing test, make it pass, then refactor.
- UI code (terminal client, web client, server transport) MUST be tested where practical;
  untested UI paths MUST stay thin and delegate to tested logic.
- Bug fixes in game logic MUST start with a test that reproduces the bug.

Rationale: the rules engine is where correctness matters most and where past bugs occurred.

### III. Headless Engine (NON-NEGOTIABLE)

- The game engine MUST be a headless state machine: it accepts a player's action, validates it,
  and returns the new state, resulting events, or an error.
- The engine MUST NOT perform I/O of any kind: no terminal input or output, no network access,
  no screen clearing, no logging to stdout/stderr.
- The engine MUST NOT block waiting for input, and MUST NOT depend on time. Timeouts and
  disconnects are handled outside the engine by submitting ordinary actions (e.g., a skip).
- The engine MUST be able to produce a per-player view that exposes only what that player may
  see (their own hand plus public table state).
- Every client (terminal, web) and the server MUST drive the game only through the engine's
  public API.

Rationale: one deterministic, fully testable engine serves every front-end; multiplayer and new
clients become additions, not rewrites.

### IV. Idiomatic Code per Official Guidance

- Go code MUST follow the official Go guidance, which is authoritative and wins any conflict:
  - Effective Go — https://go.dev/doc/effective_go
  - Go Doc Comments — https://go.dev/doc/comment
  - How to Write Go Code — https://go.dev/doc/code
  - Organizing a Go module — https://go.dev/doc/modules/layout
  - Go FAQ — https://go.dev/doc/faq
  - Go Code Review Comments — https://go.dev/wiki/CodeReviewComments
- Frontend code MUST follow the official React and TypeScript guidance, which is authoritative
  and wins any conflict:
  - React — https://react.dev
  - TypeScript Handbook — https://www.typescriptlang.org/docs/
- Where these sources are silent, contributors (human or AI) MUST ask the maintainer rather than
  invent a convention. Decisions made this way are recorded in this document.
- Go file names (maintainer decision): lowercase, a single word where possible (`game.go`,
  `view.go`); multi-word names MUST use hyphens (`card-history.go`), not underscores. Underscore
  suffixes are reserved for the `go` tool (`_test.go`, `_<GOOS>.go`, `_<GOARCH>.go`).
- Go errors: functions MUST return `error` values for expected failures; `panic` MUST NOT be used
  for control flow, and `os.Exit` MUST NOT appear outside `package main`.
- Go comments: every package MUST have exactly one package comment; exported identifiers MUST
  have doc comments per Go Doc Comments; inline comments MAY explain *why* when not obvious and
  MUST NOT restate *what* the code does.
- TypeScript MUST compile in strict mode.
- This principle applies to all code. Existing non-compliant code is technical debt to be
  resolved through a planned refactor.

Rationale: following each language's own guidance makes the code idiomatic, reviewable, and
credible as a portfolio piece.

### V. Robust Player Input

- Invalid player input (bad card picks, invalid or non-beating combos, malformed text or
  requests, acting out of turn) MUST NOT crash the game, the server, or a client, and MUST NOT
  forfeit the player's turn.
- The player MUST receive a clear message stating what was wrong: the terminal re-prompts; the
  server rejects the request with an appropriate error the web client displays.
- Input-handling behavior MUST be covered by tests.

Rationale: a game is only as good as its tolerance for mistakes and misbehaving clients.

### VI. Approved Dependencies Only (NON-NEGOTIABLE)

- Go code MUST prefer the standard library. Any third-party Go module requires explicit
  maintainer approval before it is introduced. Currently approved Go modules: none.
- Frontend dependencies require explicit maintainer approval. Currently approved: `react`,
  `react-dom`, `typescript`, `vite`, `@vitejs/plugin-react`, `vitest`,
  `@testing-library/react`, and their required type or test-environment companions
  (`@types/react`, `@types/react-dom`, `jsdom`).
- Development tooling that is not part of the build (currently: OpenSpec) is installed by the
  maintainer and is not a project dependency.
- Each approval MUST be recorded by amending this list.

Rationale: every dependency is code to trust, update, and review; few dependencies keep the
project simple and portable.

### VII. Server Authority

- The server is the sole authority on game state. Clients send intended actions and render the
  state the server returns; clients MUST NOT decide game outcomes.
- A player MUST only ever receive their own per-player view; other players' hands MUST NOT be
  sent to a client.
- After every state change, and whenever a client connects or reconnects, the server MUST push
  that player's complete current view, so clients never reconstruct state from partial events.

Rationale: prevents cheating, keeps the rules in one tested place, and makes reconnects and
message ordering trivially correct.

## Scope & Constraints

### Architecture

- Engine: Go, headless (Principle III), under `internal/`.
- Clients:
  - Web client (primary going forward): Vite + React + TypeScript in `web/`, usable on phones.
  - Terminal client: supported for now; it MAY be retired by amending this document.
- Transport: REST endpoints for actions (create or join room, play, skip) plus Server-Sent
  Events to push each player's view.
- Shipping: a single executable; the built web client is embedded in the Go server with
  `embed`.
- State: in memory on one server; a restart ends games in progress.
- Multiplayer model: private rooms joined by code or link, up to 4 players, no accounts.

### Layout

- Follows "Organizing a Go module": commands under `cmd/`, non-public packages under
  `internal/`, web client under `web/`. One repository holds engine, server, and clients.
- `openspec/` holds specs and changes; `docs/` holds project documentation, including this file.

### Out of Scope (for now)

- Public matchmaking, accounts, friends lists, rankings.
- Persistent game storage.
- Native mobile apps.
- Games other than Capsa; abstractions for them MUST NOT be introduced speculatively.

### Hosting

- The server MUST be deployment-agnostic: a plain HTTP server listening on a configurable
  address. Code MUST NOT depend on a specific host or network product (e.g., no `tsnet`).
- Playtests MAY be exposed via Tailscale Serve or Funnel as a deployment choice.

## Development Workflow & Human Review Gate

- Planning: changes to specified behavior use OpenSpec (Principle I). Changes with no behavior
  impact (pure refactors, wording, tooling, docs) MAY skip OpenSpec.
- Quality gates for Go: every change MUST pass `gofmt`, `go vet ./...`, and `go test ./...`.
- Quality gates for the web client (once `web/` exists): every change touching `web/` MUST pass
  a strict TypeScript type check and the Vitest suite.
- Commit messages MUST follow Conventional Commits (`feat:`, `fix:`, `test:`, `refactor:`,
  `docs:`, `chore:`).
- Human Review Gate (NON-NEGOTIABLE): AI agents MAY edit files and run the quality gates but
  MUST NOT commit, push, or add dependencies. The maintainer reviews, commits, and pushes.
- Small, reviewable slices: work MUST be delivered in slices that each contain one logical
  change, build, pass the quality gates, and keep the game playable. An agent MUST stop after each
  slice and summarize it (what changed, why, files to review, suggested commit message) before
  starting the next.
- Branching: each slice gets its own branch created from `develop` and is merged back into
  `develop` through its own pull request. An agent MAY create the local slice branch; the
  maintainer commits, pushes, opens, and merges the pull request.

## Governance

- This document supersedes other practices for this repository.
- The maintainer may amend it at any time; amendments are recorded through normal commits.
- Every OpenSpec change's design MUST be checked against these principles; any deviation from a
  principle not marked NON-NEGOTIABLE MUST be explicitly justified in the change. NON-NEGOTIABLE
  principles admit no exceptions.
