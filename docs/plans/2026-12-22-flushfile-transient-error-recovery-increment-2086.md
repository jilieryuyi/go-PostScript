# Increment 2086 — flushfile transient error recovery

## Scope
Verify retry semantics when a writable file's Flush method fails once and succeeds on a subsequent call. Distinguish this from closefile: close is terminal after the underlying close attempt, while flushfile leaves the file open.

## Changes
- Added a fail-once flush writer helper in the existing `vm/vm_test.go`.
- Added `TestFlushFileOperatorRecoversAfterTransientFlushError`.
- Verified the first `flushfile` propagates the transient error, preserves the original file operand, and leaves the file open and writable.
- Verified the second `flushfile` succeeds, consumes the operand, and leaves the file open and writable.
- Verified a subsequent write succeeds after flush recovery.
- Reused the existing VM test file; no production change or new test file.

## Validation
- [x] Regression test authored.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `2d2a2a6fc1c8d8bb3e44015c7d078120b4f8b90a`.

## Status
Test authoring complete; runtime and hosted CI validation pending.
