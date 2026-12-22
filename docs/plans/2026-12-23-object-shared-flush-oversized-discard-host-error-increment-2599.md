# Increment 2599 — Oversized shared Discard count joined with host error

## Goal
Exercise the upper-bound invalid Discard count together with a host error. The implementation must report the invalid count and retain the underlying host error for errors.Is/errors.Join inspection, while invalid progress invalidates stale UnreadByte eligibility.

## Checklist
- [x] Extend the existing table-driven shared Flush Discard test with an oversized count plus host error.
- [x] Reuse the existing assertions for invalid-count diagnostics and preservation of the joined host error.
- [x] Verify pushback remains queued, but canUnread is revoked because the host's reported progress is impossible.
- [x] Verify retry can recover and drain the published input without duplicate host reads.
- [x] Keep coverage in object/object_test.go; no production changes or new test files.
- [ ] Run focused Object tests and `go test ./... -count=1 -v -timeout 10s` locally; GitHub interface has no local Go shell. CI results ignored.

## Status
Regression case added; runtime Go verification pending.
