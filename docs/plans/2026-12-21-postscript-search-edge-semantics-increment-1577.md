# Increment 1577 — search edge semantics and operator diagnostics

## Findings
- The registered PostScript operator is `anchorsearch`, but the shared helper's incomplete-context error currently reports `anchoredsearch`.
- The search test matrix covers ordinary and failed matches but does not explicitly lock down empty source and empty seek-string behavior.

## Implementation
- [x] Align the direct-call error name with the registered `anchorsearch` operator.
- [x] Confirm existing boundary matrix covers empty-seek and empty-source behavior for `search` and `anchorsearch`.
- [x] Confirm existing tests assert exact returned pre/match/post views and original-source behavior on failure.
- [ ] Verify formatting, focused/full tests, race, fuzz, vet, and hosted CI.

## Acceptance
Errors use the exact registered operator name; empty-string search behavior is explicitly tested without changing established stack semantics. Keep tests in existing `vm/vm_test.go`.
