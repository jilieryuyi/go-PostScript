# Increment 2342 — Flush discards data returned with EOF

## Goal
Cover the terminal read shape where an input Flush receives final bytes and io.EOF in the same underlying Read.

## Scope
- Add one regression adjacent to the existing File.Flush tests in object/object_test.go.
- Verify Flush discards those bytes, records flush-owned EOF (not deferred data EOF), remains open, and does not issue another host Read when EOF is observed.
- No production change unless the regression exposes a defect.

## Acceptance
- [x] Audit existing Flush tests and the EOF branch in File.Flush.
- [ ] Add the data+EOF regression in the existing object test file.
- [ ] Static-review the assertions and confirm no new test file.
- [ ] Run focused test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally when a Go shell is available; CI ignored.

## Initial audit
- [x] Existing Flush tests cover data+non-EOF-error retry, transient errors, no-progress recovery, buffered Discard failures, and shared partial publication.
- [x] The drain loop treats io.EOF as terminal regardless of n, but no focused regression asserts that final data returned with EOF is discarded and represented as flushfile EOF.
- Status: narrow coverage gap identified; implementation pending.
