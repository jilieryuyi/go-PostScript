# Increment 232 — PLRM system-name table domain and reserved-gap contract

## Goal
Strengthen the public PLRMSystemNameTable contract with exhaustive index-domain tests, without adding files to the Lexer test module.

## Scope
- [ ] Inspect the existing system-name table and current tests.
- [ ] Add one table-driven test in the existing `lexer/lexer_test.go`.
- [ ] Verify every assigned index in 0..480 resolves to a non-empty canonical name, indices 226..255 remain unassigned, and indices outside the published domain remain unresolved.
- [ ] Verify the documented duplicate `cvs` entries at indices 48 and 49 remain preserved.
- [ ] Update development plan, status, log, and Lexer coverage notes.
- [ ] Run formatting and tests if an executable checkout is available; otherwise record validation as unexecuted and do not claim a pass.

## Acceptance
- All 451 assigned Appendix F indices resolve.
- Exactly the reserved 226..255 gap is unresolved within 0..480.
- Boundary values 481 and MaxUint32 are unresolved.
- All tests stay in `lexer/lexer_test.go`; no extra test file is created.
- CI failures without runner steps do not block the next increment.

## Status
In progress.
