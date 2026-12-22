# Increment 2601 — Fresh UnreadByte history after shared Discard recovery

## Goal
Verify that invalid Discard progress invalidates only stale host-read history, not the ability to establish a new UnreadByte history after a subsequent successful host Read.

## Checklist
- [x] Extend the existing table-driven shared Flush invalid-Discard test.
- [x] After delivering retained pushback, verify stale UnreadByte rejection for impossible Discard counts.
- [x] Read the next host byte and verify UnreadByte succeeds for this fresh read, then deliver its pushback.
- [x] Retry Flush and verify exactly one host read of the fresh byte and stable flushfile EOF.
- [x] Preserve the zero-progress-with-host-error control case and keep all coverage in object/object_test.go.
- [x] No production changes, fixtures, or new test files.
- [ ] Run focused Object tests and `go test ./... -count=1 -v -timeout 10s` locally; GitHub interface has no local Go shell. CI results ignored.

## Status
Regression sequence added; runtime Go verification pending.
