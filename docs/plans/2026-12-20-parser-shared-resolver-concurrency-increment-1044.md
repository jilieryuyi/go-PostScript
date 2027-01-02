# Increment 1044 — Shared Resolver concurrency across Parser instances

Date: 2026-12-20
Implementation commits: `109bc70002ee406417735021c14560e6e36259d3` (API contract), `ec5a2d44b75ebc3b5bf4559f7ded3fc7b0fa3468` (concurrent regression)
Branch: `main`

## Goal
Specify and test the concurrency contract when multiple Parser instances share one Resolver. Each Parser's `sync.Once` serializes only that Parser's Parse operation; it does not serialize Resolver calls across different Parser instances. A shared Resolver must therefore be safe for concurrent use, or callers must synchronize it.

## Scope
- Clarify this contract in `NewWithSystemNameResolver` documentation.
- Add one grouped test to existing `parser/parser_test.go` that starts two independent Parsers concurrently with one shared blocking Resolver.
- Prove both Resolver callbacks can be active concurrently; then verify each AST gets its own returned name and repeat Parse calls are cached.
- Keep callback ordering assertions concurrency-safe; do not assume which Parser enters first.
- No global lock or production behavior change.
- Record CI state; do not claim tests executed without a Go runner.

## Checklist
- [x] Inspect existing same-instance single-flight coverage and Resolver interface documentation.
- [x] Archive this plan before implementation.
- [x] Document that separate Parser instances do not serialize calls to a shared Resolver; shared implementations must be concurrency-safe or externally synchronized.
- [x] Add `TestParsersShareResolverConcurrently` to existing `parser/parser_test.go`; no new test file.
- [x] Use a blocking shared Resolver to prove both callbacks enter before release; verify independent resolved AST values and per-Parser cached Program identity without extra callbacks.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `ec5a2d44b75ebc3b5bf4559f7ded3fc7b0fa3468`: Go CI #3130 (`50518279653`) is pending with zero jobs allocated; Runner Diagnostic #2744 (`50518279604`) has one validation job queued without steps/logs.
