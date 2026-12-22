# Increment 2345 — BytesAvailable Len/Buffered on shared endpoints

## Goal
Verify BytesAvailable uses a usable Len count in preference to Buffered and falls back to Buffered when Len is unknown, after writes reopen a shared ReadWrite stream at EOF.

## Scope
- Add one focused test and a small test helper in object/object_test.go.
- Exercise the shared reader/writer identity, EOF, successful write, availability query, and read consumption.
- No production change and no new test file.

## Acceptance
- [x] Audited BytesAvailable source selection and existing Len/Buffered coverage.
- [x] Added shared-endpoint cases for usable Len precedence and negative-Len Buffered fallback.
- [x] Static-reviewed helper and assertions; kept all test code in object/object_test.go.
- [ ] Run focused tests and package/full Go tests locally when a Go shell is available; CI ignored.

## Initial audit
- [x] Existing Len/Buffered tests use a read-only reader and do not exercise shared endpoint writes that reopen EOF.
- [x] Existing shared-write tests use bytes.Buffer-like Len readers, but do not provide both availability interfaces with conflicting values or a negative Len fallback.
- [ ] Run focused tests and package/full Go tests locally when a Go shell is available; CI ignored.
- Status: regression and static inspection complete; runtime verification pending (approximately 80%).
