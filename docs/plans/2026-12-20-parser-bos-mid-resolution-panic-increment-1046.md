# Increment 1046 — BOS Resolver panic and partial-AST isolation

Date: 2026-12-20
Branch: `main`

## Goal
Exercise a Resolver panic after an earlier BOS name has resolved, proving that a failed BOS materialization does not return a partially built Program and that the Parser caches the failure.

## Scope
- Add one focused test beside existing BOS Resolver panic coverage in `parser/parser_test.go`.
- Build one BOS root with two encoded-name objects: the first resolves; the second panics.
- Assert callback traversal order, original panic value, nil Program, cached error identity, no repeated callbacks, and stable parser nesting depth.
- Do not assert cursor rollback after Resolver callbacks unless implementation explicitly guarantees it: callbacks are external side effects and parsing may already have advanced to the BOS token.
- No production change unless the regression exposes a concrete contract violation.

## Checklist
- [x] Inspect BOS panic caching, nested BOS rollback tests, and parser preflight/materialization flow.
- [x] Archive this plan before implementation.
- [x] Add `TestParserBOSMidResolutionPanicDoesNotReturnPartialProgram` beside existing BOS Resolver panic coverage in `parser/parser_test.go`; no new file.
- [x] Verify first BOS name resolves before the second callback panics, no partial Program escapes, the original panic value and cached error identity are preserved, callbacks are not repeated, and nesting depth returns to zero.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `b93d13eb89b8dda01c95b3700bfd4d00e92121b4`: Go CI #3132 (`50518636073`) is pending; its `test` job is queued with no steps/logs yet.
