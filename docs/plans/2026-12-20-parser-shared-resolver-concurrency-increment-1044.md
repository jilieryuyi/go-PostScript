# Increment 1044 — Shared Resolver concurrency across Parser instances

Date: 2026-12-20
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
- [ ] Document shared Resolver concurrency requirements.
- [ ] Add concurrent two-Parser shared-Resolver regression to existing `parser/parser_test.go`; no new test file.
- [ ] Verify overlapping callbacks, independent AST values, and per-Parser caching.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [ ] Inspect CI jobs/logs and record exact status.
