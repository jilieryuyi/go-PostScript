# Increment 2080 — empty writestring preserves shared unread state

## Finding
The File.Write implementation deliberately treats a zero-length write as a no-op so it does not invalidate read-side UnreadByte eligibility on a shared ReadWrite endpoint. Existing VM write-string tests covered raw bytes, access checks, short writes, and data-plus-error behavior, but did not exercise this cross-layer zero-length case.

## Change
- Added a subtest to the existing `TestWriteStringAndWriteHexStringOperators` in `vm/vm_test.go`.
- Read one byte from a shared ReadWrite endpoint, call UnreadByte, then execute `writestring` with an empty string.
- Verify the VM consumes the successful operator operands and the unread byte remains available to the next read.

## Validation
- [x] Regression added to existing grouped VM file/string operator test.
- [x] No new test file and no production-code change.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI remain pending.
- Source commit: `7c06b81fe84382a043eb1566bbfe9d2213d6c89e`.
- Go CI #5561 for prior source commit `4467dc1` was queued with no Runner steps at last inspection.

## Status
Regression authoring complete; runtime and hosted validation pending.
