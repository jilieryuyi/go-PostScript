# Increment 2088 — flushfile published output before error

## Scope
Cover the VM integration contract when a shared ReadWrite endpoint publishes bytes during Flush and then returns an error.

## Changes
- Added `TestFlushFileOperatorSharedPublishThenErrorPreservesOperandAndReadability` to the existing `vm/vm_test.go`.
- Begin from observed shared EOF, stage a byte for publication, and execute `flushfile`.
- Verify the host flush error propagates and the complete operand stack (including a lower sentinel and file operand) remains unchanged.
- Execute `read` afterward and verify the byte published before the error remains readable exactly once.
- Reuse the existing VM helper and test file; no new test file or production change.

## Validation
- [x] Regression test authored.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `c3bb3ad15764ff7d1c33d7bc2b6f89f5047acf8b`.

## Status
Regression authoring complete; runtime and hosted CI validation pending.
