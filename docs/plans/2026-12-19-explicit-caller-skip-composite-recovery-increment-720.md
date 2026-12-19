# Increment 720 — Explicit caller-skip recovery after composite failure

Date: 2026-12-19
Branch: main
Status: Implemented and archived; execution validation pending

## Audit findings
Existing tests already cover nested cursor rollback, non-zero entry state, dictionary failures, mismatched closers, EOF failures, and fuzzed nested failure state. The remaining useful gap is the caller-directed recovery contract: after a direct parseObject failure rolls back to the failed outer opener, a caller that knows the malformed token range can explicitly skip it and parse a later independent composite using the same Parser.

## Work
- [x] Add one table-driven test for Array, Procedure, and Dictionary outer composites containing a nested mismatched Dictionary.
- [x] Verify a previously parsed prefix remains consumed and failure rolls back only to the non-zero outer entry cursor.
- [x] Verify depth is restored, no partial Node escapes, and current token is the failed outer opener.
- [x] Explicitly skip the malformed token range and parse a following valid array with the same Parser.
- [x] Keep the test in `parser/parser_test.go`; no new test file or production change.
- [x] Update development log, status, and incremental plans.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet are not executed; no pass is claimed.

## Constraints
Continue on `main`; CI failures do not block independent work.
