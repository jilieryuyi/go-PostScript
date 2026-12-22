# Increment 2310 — Zero-buffer Flush contract regression

## Scope
Lock down the valid zero-buffer path for optional buffered readers during input Flush.

## Audit
- Reviewed the current Flush sequence after increments 2308 and 2309.
- The implementation correctly avoids calling Discard when Buffered reports zero, then drains the underlying reader to EOF.
- No production change was justified; add a regression to protect this behavior from future changes.

## Changes
- [x] Add a zero-buffer reader test double in the existing `object/object_test.go`.
- [x] Verify `Discard` is not called when Buffered is zero.
- [x] Verify Flush still drains the underlying stream and leaves stable EOF state.
- [x] Keep tests grouped in the existing Object test file; no new test file.
- [ ] Run focused Flush tests and `go test ./object -count=1`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results per project instruction.

## Validation
- Regression source authored; runtime Go tests pending local execution.
- No production code changed in this increment.

## Commit
- Test: `4cd0cf8ee6a604c9e322f63458eab794215f8b15`.
