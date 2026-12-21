# Increment 2053 — nested managed-string search/anchorsearch semantics

## Scope
Verify substring search operators interpret nested managed-string views relative to their visible byte range and return aliased prefix/match/suffix views.

## Work and acceptance
- [ ] `search` finds a match within a nested source view and returns post, match, prefix, true in PostScript stack order.
- [ ] `anchorsearch` matches only at the beginning of the nested source view.
- [ ] Returned prefix/match/post views alias the original backing string and do not expose bytes outside the nested source view.
- [ ] ReadOnly source/seek strings remain searchable; ExecuteOnly/NoAccess inputs fail without consuming operands.
- [ ] No-match behavior preserves the source operand and returns false without modifying backing bytes.
- [ ] Stack-overflow failure on a match preserves the original operands.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
Search operators use the managed-string byte access path and produce three views. Nested view coverage verifies that matching and returned slices remain constrained to the visible source interval.

## Status
Planned on `main`; implementation and validation pending.
