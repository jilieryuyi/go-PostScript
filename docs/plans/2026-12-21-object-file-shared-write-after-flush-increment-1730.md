# Increment 1730 — Shared ReadWrite write-after-Flush recovery

## Scope
Verify that an explicit input Flush reaching EOF does not permanently prevent a shared ReadWrite endpoint from exposing bytes subsequently appended through its Writer.

## Findings
- File.Write clears the observed EOF and deferred io.EOF when a successful write targets the same endpoint.
- Increment 1728 covers append after a data-plus-EOF read; Increment 1729 covers shared Flush draining appended bytes. The combined Flush-to-EOF then append transition deserves a direct regression.

## Changes
- Added a subtest alongside existing File.Flush cases in object/object_test.go.
- The test drains initial content with Flush, confirms EOF, appends through the shared writer, verifies BytesAvailable, reads the appended bytes, and confirms EOF is observable again.
- No production change and no new test file.

## Acceptance
- [x] Cover write after shared ReadWrite Flush has reached EOF.
- [x] Verify EOF reset, availability, appended data, and subsequent EOF.
- [x] Keep test colocated with existing File.Flush tests.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Reconcile hosted CI runs and fix failures.

## Status
Regression committed to main; formatting, execution, and CI validation pending.
