# Increment 2317 — File.Close recovery-marker cleanup

## Goal
Ensure terminal File.Close releases all wrapper-owned stream/recovery state, including the readline error-recovery marker.

## Finding
Static audit of object/file.go shows Close clears endpoints, EOF metadata, pushback, coalescing, and unread state, but does not clear literalizeNextToken. MarkReadLineErrorRecovery can set this marker while the file is open. ConsumeReadLineErrorRecovery correctly refuses to consume it after Close, leaving stale state retained in the closed File.

## Implementation
- Add a focused regression to existing object/object_test.go (no new test file).
- Set the recovery marker, close the file, and assert the marker is cleared and cannot be consumed after close.
- Clear literalizeNextToken in Close's terminal cleanup.
- Preserve existing CloseError behavior and idempotent second Close semantics.

## Results
- [x] Added `TestFileCloseClearsReadLineErrorRecoveryMarker` to the existing Object test file.
- [x] `File.Close` now clears `literalizeNextToken` with the other terminal wrapper state.
- [x] Regression checks pre-Close marker setup, post-Close clearing, inability to consume after close, and idempotent second Close.
- [ ] Focused regression, Object package, and full Go suite execution remain pending in a local Go environment; CI results are ignored.

## Status
Implementation and static review complete; local Go validation pending.