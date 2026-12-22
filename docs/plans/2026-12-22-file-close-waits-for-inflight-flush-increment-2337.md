# Increment 2337 — File.Close waits for an in-flight Flush

## Goal
Verify that Close cannot flush or release the endpoint concurrently with an explicit File.Flush already in progress.

## Scope
- Reuse object/object_test.go and the existing blockingFileFlusher fixture.
- Cover a blocked explicit Flush followed by concurrent Close.
- Assert Close and the underlying closer remain pending while the explicit Flush is blocked.
- Release the explicit Flush; verify it returns before Close completes, Close performs its own final flush, and the endpoint is closed exactly once.
- Make no production change unless a regression demonstrates a real violation.

## Acceptance
- [x] Strengthen the existing TestFileFlushSerializesWithClose in object/object_test.go, reusing blockingFileFlusher and countingFileCloser; do not add a duplicate test.
- [ ] Run the focused test repeatedly (including -count=50).
- [ ] Run go test ./object -count=1.
- [ ] Run go test ./... -count=1 -v -timeout 10s.
- [x] Ignore CI results and record local validation separately.

## Initial status
- [x] Audited File.Flush and File.Close: both hold the same File.mu across host writer operations.
- [x] Identified existing blockingFileFlusher fixture; it blocks only its first Flush and can distinguish the explicit Flush from Close's final Flush.
- [x] Assert Close and the underlying closer remain pending during the explicit blocked Flush.
- [x] Verify the explicit Flush completes before Close performs its final Flush, and the endpoint is closed exactly once.
- [ ] Run the focused test repeatedly, object package tests, and the full Go suite locally.
- Status: regression consolidation complete; runtime verification depends on availability of a local Go execution environment.
