# CI vet blocker and parser cursor panic repair — Increment 940

## Goal

Remove the current Go vet compile blocker and prevent a Parser boundary test from panicking, without broad semantic changes.

## Evidence from Go CI #2876

- `vm/vm_test.go:22010:72: undefined: peekErr`: a test failure message references a variable declared only in a later if-initializer scope.
- Parser suite reports a nil-pointer panic in `TestParserCurrentAndEndPositionBoundaries`.
- Many BOS synthetic fixtures have invalid/missing source spans or inconsistent length metadata; these remain a separate fixture/contract cleanup.
- Parser EOF cursor expectations also fail independently; do not silently change them in this narrow increment.

## Scope

- Fix the VM test's out-of-scope identifier in the existing `vm/vm_test.go`.
- Inspect and repair only the nil dereference in the existing Parser current/end-position boundary test.
- Keep test organization unchanged; no new test files.
- Record remaining CI failures as follow-up work.

## Checklist

- [x] Inspect current main and retrieve completed CI #2876 diagnostics.
- [x] Archive plan before implementation.
- [x] Fix the VM test diagnostic reference; the out-of-scope `peekErr` reference is removed.
- [x] Make Parser `current()` and `endPosition()` nil-receiver safe, and extend the existing boundary test.
- [x] Update plan/status/log records and verify current main/CI state.

## Acceptance

The identified vet error and Parser boundary-test panic are removed; broader parser semantic failures, BOS fixtures, EOF cursor semantics, race, fuzz, and coverage remain tracked independently.
