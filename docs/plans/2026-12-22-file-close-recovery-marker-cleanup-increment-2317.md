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

## Acceptance
- [ ] Focused regression and relevant File.Close tests pass.
- [ ] go test ./object -count=1 and go test ./... -count=1 -v -timeout 10s run locally if available; ignore CI results.
- [ ] Update development plan/status and this archive.

## Status
Planned; static audit identified a small terminal-state cleanup omission.