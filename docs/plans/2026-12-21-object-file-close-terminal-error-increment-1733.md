# Increment 1733 — Close terminal behavior after combined errors

## Scope
Exercise Close idempotency after both the output Flush and underlying Close fail.

## Changes
- Added a subtest to the existing TestFileCloseFlushesOutputBeforeClosing group in object/object_test.go.
- Verifies the first Close preserves both errors, marks the File closed, and attempts the underlying Close.
- Verifies a second Close is a no-op and does not repeat Flush or underlying Close.
- No production change and no new test file.

## Acceptance
- [x] First Close reports both flush and close errors via errors.Is.
- [x] File becomes terminally closed even when both operations fail.
- [x] Second Close returns nil and performs no repeated operations.
- [x] Reuse existing object/object_test.go Close test group.
- [ ] gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Regression test committed to main; formatting, execution, and CI validation pending.
