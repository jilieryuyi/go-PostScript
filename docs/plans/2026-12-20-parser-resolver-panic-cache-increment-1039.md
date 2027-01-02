# Increment 1039 — Resolver panic recovery and cached error consistency

Date: 2026-12-20
Implementation commits: `392cbcc9f35da8c75642f7769d509ad0cad64d76` (typed error and guarded resolver helper), `16628a2a76cf42f6fb890c3b5ccccb9390eca22f` (token resolver regression), `0a51650962f87ea16c5a0c2a2b566b8f2d4d5572` (BOS resolver regression)
Branch: `main`

## Goal
Make Parser behavior deterministic when a caller-provided system-name Resolver panics. A panic must not leave sync.Once completed with an empty Program and nil error; repeated and concurrent Parse callers must observe one stable cached error.

## Scope
- Add a dedicated exported error type for Resolver panics, preserving the recovered panic value for diagnostics.
- Recover specifically around each caller-provided Resolver invocation, returning a typed error through the normal parse path so sync.Once caches a non-nil result.
- Keep ordinary parser errors and successful parses unchanged.
- Add tests to the existing `parser/parser_test.go`; do not create a new test file.
- Cover sequential repeated Parse and concurrent callers; assert no partial Program, stable error identity, and one Resolver invocation.
- Update development plan/status incrementally and inspect CI. Do not claim tests passed unless actually executed.

## Checklist
- [x] Inspect Parser.Parse sync.Once behavior and resolver call sites.
- [x] Archive this plan before implementation.
- [x] Add exported `ResolverPanicError` and a guarded resolver helper; both token and BOS materialization paths propagate the typed error into the cached Parse result.
- [x] Add sequential/repeated and 64-caller concurrent panic tests for EncodedName tokens, plus a BOS EncodedSystemName panic regression; all tests are grouped in existing `parser/parser_test.go`.
- [x] Review panic value preservation, cached error identity, exactly-once callback execution, and nil Program behavior.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `0a51650962f87ea16c5a0c2a2b566b8f2d4d5572`: Go CI #3120 (`50516984384`) is pending with zero jobs allocated; Runner Diagnostic #2734 (`50516984307`) has one validation job queued without steps/logs.
