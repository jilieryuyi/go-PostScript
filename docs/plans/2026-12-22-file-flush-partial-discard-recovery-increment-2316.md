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

## Acceptance
- [ ] Reuse or minimally extend existing scripted buffered-reader fixtures in `object/object_test.go`.
- [ ] Assert reader position, retry behavior, pending pushback, UnreadByte eligibility, EOF state, and that Flush does not close the file.
- [ ] Run focused Flush tests and `go test ./object -count=1`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`; ignore CI results as requested.
- [ ] Update `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md` with evidence and final progress.

## Initial status
Planned; static review started. No production defect has yet been established.