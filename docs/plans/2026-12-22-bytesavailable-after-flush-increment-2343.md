# Increment 2343 — BytesAvailable after terminal Flush

## Goal
Verify BytesAvailable reports exhausted input after Flush consumes a data+EOF read, rather than exposing the discarded byte count or a misleading zero.

## Scope
- Extend TestFileFlushDiscardsDataReturnedWithEOF in object/object_test.go.
- Assert BytesAvailable returns -1 immediately after successful Flush and remains -1 after the terminal EOF is read.
- No production change and no new test file.

## Acceptance
- [x] Audited BytesAvailable terminal-state branches and existing availability tests.
- [ ] Extend the existing data+EOF Flush regression with pre/post-Read BytesAvailable assertions.
- [ ] Static-review the change and confirm test grouping remains in object/object_test.go.
- [ ] Run focused test and package/full Go tests locally when a Go shell is available; CI ignored.

## Initial audit
- [x] BytesAvailable intentionally distinguishes a data-bearing deferred EOF from a Flush-consumed EOF.
- [x] Existing availability tests cover ordinary EOF, pushback, deferred errors, and Len/Buffered fallbacks, but do not directly combine BytesAvailable with Flush consuming data+EOF.
- Status: narrow observable-contract gap identified; implementation pending.
