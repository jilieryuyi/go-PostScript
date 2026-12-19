# Increment 856 — top-level BOS failure cursor and cached-error boundary

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress; runtime validation pending**

## Goal
Complement increment 855's nested-composite rollback test with the top-level failure boundary: after valid preceding roots, a malformed BOS root must fail atomically without rewinding the parser cursor past the failing root. Repeated Parse calls must return the cached error and preserve parser state.

## Plan
- [x] Archive this plan before implementation.
- [ ] Add one deterministic regression to the existing `parser/parser_test.go`.
- [ ] Use two valid ASCII roots followed by a malformed top-level BOS object sequence.
- [ ] Assert nil Program, exact SyntaxError source position/message, cursor at the failing BOS root, and zero composite depth.
- [ ] Assert repeated Parse returns the identical cached error and does not change state.
- [ ] Update cumulative development plan, development status, and development log.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage only if an execution environment is available; report results honestly.

## Acceptance
- No partial Program is returned.
- The parser cursor remains at the failing top-level BOS token (unlike a nested composite, which rolls back to its opener).
- Composite depth is zero.
- The repeated Parse call returns the identical cached error and leaves cursor/depth unchanged.
- No new test file is created.
