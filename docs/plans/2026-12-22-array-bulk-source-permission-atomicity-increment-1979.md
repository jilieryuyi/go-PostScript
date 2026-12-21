# Increment 1979 — Array bulk-write source permission atomicity

## Findings
- `copy` and `putinterval` snapshot array sources before writing destination storage.
- Destination write permissions are checked before destination reads; source reads then enforce readable access.
- Failure paths should preserve both operand stack and destination contents when the source is execute-only.

## Changes
- Add grouped regressions for `copy` and `putinterval` with ExecuteOnly Array sources and writable Array destinations.
- Assert both operators report a read-access error and leave stack and destination unchanged.
- Keep coverage in the existing `TestProcedureArrayMutationAndCopyOperators`; no new test file.

## Progress
- [x] Re-audit Array access semantics and view state sharing.
- [x] Verify bulk operators reject unreadable sources before mutating destinations.
- [x] Add failure-atomicity regressions for copy and putinterval.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Regression tests and plan committed; no local Go test runtime was available.
- Hosted Actions runs #5416–#5422 were queued at last inspection; queued is not passing.
