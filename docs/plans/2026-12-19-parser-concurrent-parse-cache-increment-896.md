# Increment 896 — Concurrent Parse calls share one cached outcome

Date: 2026-12-19
Branch: `main`
Module: `parser`

## Objective
Verify the parser's documented one-time Parse lifecycle under concurrent callers. `Parser.Parse` uses `sync.Once`; the regression must prove concurrent callers observe one shared successful Program or one shared cached SyntaxError, without cursor/depth corruption.

## Scope
- Add one table-driven/concurrent regression in the existing `parser/parser_test.go`.
- Cover both a valid nested source and an unterminated composite that returns a cached error.
- Use synchronized goroutines and buffered result collection; avoid timing assumptions.
- Assert pointer identity of the shared Program/error and final parser state.
- Do not change production code unless the regression reveals a concrete defect.

## Acceptance criteria
- [x] Plan archived before implementation.
- [x] Success and failure paths are both covered.
- [x] All test cases stay in `parser/parser_test.go`; no test-file proliferation.
- [x] Main development plan and status are incrementally updated.
- [ ] Run `gofmt`, `go test ./parser`, `go test ./...`, and race tests when a Go runtime/checkout is available.
- [ ] Record actual CI outcome; CI startup failures do not block the next increment.

## Completion
- Source/test/documentation changes: **completed**.
- Runtime validation: **pending** (the GitHub editing connection does not expose a local Go runtime).
- No test-pass or coverage claim is made.
