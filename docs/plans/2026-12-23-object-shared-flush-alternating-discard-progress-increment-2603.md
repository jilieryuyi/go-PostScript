# Increment 2603 — Alternating invalid and partial shared Discard

## Goal
Exercise repeated shared Flush recovery where an invalid Discard is followed by valid partial progress and then another invalid Discard, while wrapper pushback remains queued.

## Checklist
- [x] Reuse the existing shared Flush Discard fixture; no additional fixture type or test file.
- [x] Add a regression with first-call invalid progress, second-call partial progress, and third-call invalid progress.
- [x] Verify partial progress consumes only the first host byte and returns io.ErrUnexpectedEOF.
- [x] Verify later invalid progress leaves the remaining host byte untouched and does not restore UnreadByte eligibility.
- [x] Verify queued pushback remains deliverable exactly once and the subsequent host byte remains readable.
- [x] No production code changes or new test files.
- [ ] Run focused Object tests and `go test ./... -count=1 -v -timeout 10s` locally; GitHub interface has no local Go shell. CI results ignored.

## Status
Regression committed and statically reviewed; runtime Go verification pending.
