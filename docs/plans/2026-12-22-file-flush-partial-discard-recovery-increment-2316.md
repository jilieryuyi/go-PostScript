# Increment 2316 — File.Flush partial Discard recovery audit

## Goal
Audit and lock down the input-side `File.Flush` contract when a buffered reader's `Discard(n)` makes partial progress or returns data-count/error combinations.

## Scope
- Keep the work in the existing Object module test file, `object/object_test.go`; do not create a separate test file.
- Verify partial discard with nil error returns `io.ErrUnexpectedEOF`, leaves wrapper pushback/EOF ownership unchanged, and a retry can continue from the reader's remaining buffer.
- Verify partial discard with a non-EOF error returns the original error and a retry succeeds after the error is cleared.
- Verify a full-count discard accompanied by an error still propagates that error without prematurely committing Flush EOF.
- Verify invalid discard counts remain rejected before wrapper state is committed.
- Change production code only if a reproducible contract violation is found.

## Audit results
- [x] Existing `object/object_test.go` already covers partial discard + error, full discard + error, partial discard + nil error, and zero-progress discard + nil error.
- [x] Each interrupted case verifies the wrapper pushback survives and a later Flush retry drains the remaining buffered input and establishes EOF.
- [x] Existing cases also cover invalid negative/oversized counts and ReadWrite writer-Flush retry behavior.
- [x] Static review found no production defect; no redundant tests or new test files were added.
- [ ] Run focused Flush tests, `go test ./object -count=1`, and `go test ./... -count=1 -v -timeout 10s`; ignore CI results.

## Status
Static audit complete; local Go validation pending. No source/test changes required.