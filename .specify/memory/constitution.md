<!--
Sync Impact Report
- Version change: 1.0.0 → 2.0.0
  - MAJOR because Principle VI was redefined (stdlib-only → approved dependencies only).
- Modified principles:
  - III. Engine/UI Separation → III. Headless Engine (expanded: state machine, no blocking,
    time-agnostic)
  - IV. Idiomatic Go per go.dev → IV. Idiomatic Code per Official Guidance (adds react.dev and
    the TypeScript Handbook for frontend code)
  - V. Robust Player Input (expanded to web clients and server responses)
  - VI. Standard Library Only → VI. Approved Dependencies Only (redefined)
- Added principles: VII. Server Authority
- Added sections: Architecture (within Scope & Constraints)
- Modified sections: Scope & Constraints (local-only → terminal + web multiplayer);
  Development Workflow (frontend quality gates)
- Removed sections: none
- Deferred TODOs:
  - How a fresh clone builds/tests Go when the embedded frontend build output is missing
    (to be decided in the multiplayer server spec).
- Templates: not modified (dependent templates read this file at runtime)
-->

# Capsa Constitution

Capsa is a Capsa card game written in Go, played from a terminal or a web browser. It is a
working game that will keep growing, and a portfolio piece where code quality is a first-class
goal.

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
- Where these sources are silent (e.g., file naming), contributors (human or AI) MUST ask the
  maintainer rather than invent a convention.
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
  - Terminal client: supported for now; it MAY be retired by amending this constitution.
- Transport: REST endpoints for actions (create or join room, play, skip) plus Server-Sent
  Events to push each player's view.
- Shipping: a single executable; the built web client is embedded in the Go server with
  `embed`.
- State: in memory on one server; a restart ends games in progress.
- Multiplayer model: private rooms joined by code or link, up to 4 players, no accounts.

### Layout

- Follows "Organizing a Go module": commands under `cmd/`, non-public packages under
  `internal/`, web client under `web/`. One repository holds engine, server, and clients.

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

- Quality gates for Go: every change MUST pass `gofmt`, `go vet ./...`, and `go test ./...`.
- Quality gates for the web client (once `web/` exists): every change touching `web/` MUST pass
  a strict TypeScript type check and the Vitest suite.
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

**Version**: 2.0.0 | **Ratified**: 2026-11-28 | **Last Amended**: 2026-11-28
