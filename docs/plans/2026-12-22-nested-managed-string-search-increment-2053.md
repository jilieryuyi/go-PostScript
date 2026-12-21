# Increment 2053 — nested managed-string search/anchorsearch semantics

## Scope
Verify substring search operators interpret nested managed-string views relative to their visible byte range and return aliased prefix/match/suffix views.

## Work and acceptance
- [x] `search` finds a match within a nested source view and returns post, match, prefix, true in PostScript stack order.
- [x] `anchorsearch` matches only at the beginning of the nested source view.
- [x] Returned prefix/match/post views alias the original backing string and do not expose bytes outside the nested source view.
- [x] ReadOnly source/seek strings remain searchable; ExecuteOnly/NoAccess inputs fail without consuming operands.
- [x] No-match behavior preserves the source operand and returns false without modifying backing bytes.
- [x] Stack-overflow failure on a match preserves the original operands.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
Search operators use the managed-string byte access path and produce three views. Nested view coverage verifies that matching and returned slices remain constrained to the visible source interval.

## Implementation
Added three grouped regression tests to `vm/vm_test.go` in commits `5f0daefbe8757ea9de39b93f3ca2ac55500a0427`, `811abfb1c2c8010364b284707437f6db4bc51cd0`, `5f55d84291a00eaf3d3f04eecf9702e149aba027`, and `f3342726dc619993e0aadb46c2461f9055947d55`. Coverage includes nested-view-relative search/anchorsearch, returned-part aliasing, ReadOnly readability, ExecuteOnly/NoAccess rejection, no-match stack behavior, and match stack-overflow atomicity. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
