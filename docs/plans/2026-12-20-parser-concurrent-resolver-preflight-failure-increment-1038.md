# Increment 1038 — Concurrent resolver suppression on preflight failure

Date: 2026-12-20
Implementation commits: `5a517ed822af4dfc32188ea33c6b98e444855c83` (test), `500c3c63c17e9e7fa4c6772b489b79a47ae4e86a` (diagnostic assertion correction)
Branch: `main`

## Goal
Prove that malformed token streams are rejected by the side-effect-free Parser preflight before any caller-provided system-name Resolver callback runs, even when many goroutines concurrently call Parse on the same Parser.

## Scope
- Extend the existing `parser/parser_test.go` next to the Parser concurrency tests; do not create a new test file.
- Put a valid encoded-name token before an unterminated composite so the input would invoke a Resolver during normal materialization if preflight were bypassed.
- Launch concurrent Parse calls against one Parser.
- Assert every caller receives the same cached SyntaxError instance, no Program is returned, and the Resolver call count remains zero.
- Assert the original Parser cursor/depth remain unchanged because the preflight uses an isolated Parser.
- No production change unless the regression exposes a defect.

## Checklist
- [x] Inspect the Parser preflight path and existing concurrent Parse tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestParserConcurrentParseSuppressesResolverOnPreflightFailure` beside the existing Parser concurrency tests in `parser/parser_test.go`; no new test file.
- [x] Review the exact unterminated-array diagnostic against `parseComposite`; assert cached error identity, zero Resolver calls, nil Program, and unchanged original cursor/depth.
- [ ] Run gofmt, focused parser tests, full tests, race, and vet when an execution runner is available; do not claim unexecuted checks.
- [x] Inspect GitHub Actions for test commit `500c3c63c17e9e7fa4c6772b489b79a47ae4e86a`: Go CI #3117 (`50516733333`) is pending with zero jobs allocated; Runner Diagnostic #2731 (`50516733384`) has one validation job queued. No steps/logs are available yet.
