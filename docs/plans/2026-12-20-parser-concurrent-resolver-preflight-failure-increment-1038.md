# Increment 1038 — Concurrent resolver suppression on preflight failure

Date: 2026-12-20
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
- [ ] Add grouped concurrent resolver/preflight-failure regression to `parser/parser_test.go`.
- [ ] Review exact error, cached identity, callback count, and parser state assertions.
- [ ] Run gofmt, focused parser tests, full tests, race, and vet when an execution runner is available; do not claim unexecuted checks.
- [ ] Inspect GitHub Actions for the test commit and record job/log evidence.
