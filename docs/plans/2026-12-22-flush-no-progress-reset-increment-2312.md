# Increment 2312 — Reset Flush no-progress budget after data

## Scope
Protect the consecutive-empty-read budget used by input Flush.

## Audit
- Existing coverage already verifies that 100 consecutive empty reads return `io.ErrNoProgress`, preserve pushback, and allow a later retry.
- The implementation resets the empty-read counter whenever a read returns data.
- Add a boundary regression proving two groups of 99 empty reads separated by successful data do not accumulate into a false no-progress error.
- No production change was justified.

## Changes
- [x] Add a scripted sequence-reader regression to existing `object/object_test.go`.
- [x] Verify progress resets the consecutive empty-read budget.
- [x] Verify Flush reaches EOF and leaves the file open.
- [x] Keep tests grouped in the existing Object test file; no new test file.
- [ ] Run focused Flush tests and `go test ./object -count=1`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results per project instruction.

## Validation
- Regression source authored; runtime Go tests pending local execution.
- No production code changed in this increment.

## Commits
- Test: `22a76cf6d5a4d6c0f0ec2a78ecce7f340684b89a`.
- Assertion correction: `19466d6dd8db3ea79dbe2eee26e903af9adba5f9`.
