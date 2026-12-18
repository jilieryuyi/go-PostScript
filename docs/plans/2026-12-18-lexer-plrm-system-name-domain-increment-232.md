# Increment 232 — PLRM system-name table domain and reserved-gap contract

## Goal
Audit the PLRM system-name resolver's complete published index domain and avoid duplicating coverage already present in the Lexer module.

## Completed
- [x] Inspected `lexer/system_names.go` and existing tests in `lexer/lexer_test.go`.
- [x] Confirmed `TestPLRMSystemNameTableExhaustiveAssignedRanges` checks every index 0..480, requires assignments for 0..225 and 256..480, and rejects empty resolved names.
- [x] Confirmed the same test checks out-of-domain indices 481 and MaxUint32.
- [x] Confirmed `TestPLRMSystemNameTableIndices` explicitly preserves the duplicate `cvs` entries at indices 48 and 49 and representative Appendix F boundary names.
- [x] No duplicate test or extra test file added; existing Lexer tests already cover the proposed acceptance criteria.
- [x] Kept this audit in the existing Lexer test module; no production code change was warranted.

## Validation
- [ ] Local gofmt and Go tests were not executed in this environment; no pass is claimed.
- [ ] Coverage percentage remains unmeasured.
- [ ] CI result is not used as a substitute for local test evidence.

## Status
Completed — existing coverage satisfies this increment; follow-up work should target a distinct uncovered behavior.
