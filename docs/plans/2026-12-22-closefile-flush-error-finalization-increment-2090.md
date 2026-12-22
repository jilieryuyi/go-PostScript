# Increment 2090 — closefile finalizes after Flush error

## Scope
Cover the VM-level closefile lifecycle when output flushing fails but the underlying resource close succeeds.

## Changes
- Added `TestCloseFileOperatorFlushErrorStillFinalizesAndRetries` to the existing `vm/vm_test.go`.
- Verify the original Flush error is returned and the complete operand stack is preserved.
- Verify the file reaches terminal closed state and later Write/Flush calls are rejected.
- Verify a retry consumes the retained file operand without repeating the underlying Flush or Close.
- Reuse `vmFlushWriter` and `vmCountingCloser`; no production change or new test file.

## Validation
- [x] Regression test authored.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `06895f9ac1294556a6265d043b18d7659d563b8d`.

## Status
Regression authoring complete; runtime and hosted CI validation pending.
