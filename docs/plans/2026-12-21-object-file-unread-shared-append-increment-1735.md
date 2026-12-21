# Increment 1735 — UnreadByte across shared ReadWrite append

## Scope
Define and verify the ordering of a wrapper-level pushed-back byte when the same endpoint is subsequently appended to through File.Write.

## Changes
- Added a subtest to TestFileUnreadByteRoundTripAndValidation in object/object_test.go.
- Reads the original byte, pushes it back, appends a new byte through the shared Writer, and verifies BytesAvailable includes both bytes.
- Verifies the pushed-back byte is delivered before the newly appended underlying byte, followed by EOF.
- No production change and no new test file.

## Acceptance
- [x] Shared append does not discard a pending wrapper pushback byte.
- [x] BytesAvailable includes both pending pushback and appended data.
- [x] Read ordering is deterministic: pushed-back byte, then appended byte.
- [x] EOF is observed after both bytes are consumed.
- [x] Reuse object/object_test.go.
- [ ] gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Regression test committed to main; formatting, execution, and CI validation pending.
