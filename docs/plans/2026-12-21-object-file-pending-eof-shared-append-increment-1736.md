# Increment 1736 — Pending EOF with shared append

## Scope
Verify the combined state of deferred EOF, wrapper pushback, and writes to a shared ReadWrite endpoint.

## Changes
- Added a subtest to TestReadWriteFileCanReadDataWrittenAfterEOFOnSharedEndpoint in object/object_test.go.
- Uses sharedEOFAppendStream to return the final input byte together with io.EOF.
- Pushes that byte back, appends another byte through File.Write, and checks BytesAvailable and read ordering.
- Confirms the wrapper pushback remains first, appended data follows, and EOF is observed only after both bytes are consumed.
- No production change and no new test file.

## Acceptance
- [x] Data+EOF creates the expected deferred EOF state.
- [x] Pushback remains visible while EOF is pending.
- [x] Shared append clears the deferred EOF/exhausted state without losing pushback.
- [x] BytesAvailable accounts for pushback plus appended data.
- [x] Read order and final EOF are verified.
- [x] Reuse object/object_test.go.
- [ ] gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Regression test committed to main; formatting, execution, and CI validation pending.
