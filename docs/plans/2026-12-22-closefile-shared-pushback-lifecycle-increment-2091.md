# Increment 2091 — closefile shared ReadWrite endpoint and pushback lifecycle

## Scope
Add VM-level coverage for closing a shared ReadWrite endpoint after a byte has been read and pushed back.

## Changes
- Extend the existing `vmFlushPublishingEndpoint` helper with a counted `Close` method.
- Add `TestCloseFileOperatorClosesSharedReadWriteEndpointAndReleasesPushback` in `vm/vm_test.go`.
- Read a byte through the VM `read` operator, then restore it through `unread`.
- Execute `closefile` and verify operand consumption, terminal closed state, and exactly one shared Flush and Close.
- Verify a further `closefile` with no operand fails without repeating endpoint operations.
- Reuse the existing VM test file and helper; no production changes or additional test files.

## Validation
- [x] Regression assertions authored.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `ab25913c731019e9d829b0b74362fb7d4a5b9120`.

## Status
Regression authoring complete; runtime and hosted CI validation pending.
