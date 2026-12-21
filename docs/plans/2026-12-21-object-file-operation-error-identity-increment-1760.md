# Increment 1760 — Preserve I/O operation error identity

## Goal
Verify File I/O operations preserve underlying error identity through their documented return paths.

## Regression coverage
- Read returns data first and delivers the original wrapped non-EOF error on the next call; `errors.Is` must reach its root cause.
- Partial Write with an explicit wrapped error preserves the writer error and byte count.
- Partial Write without an explicit error returns `io.ErrShortWrite`.
- Flush returns a wrapped flusher error without losing its cause.
- Reuse existing fixtures in object/object_test.go.

## Status
- [x] Implementation audit complete; no production change required.
- [x] Consolidated regression tests committed.
- [x] Plan, status, and log updated.
- [ ] Local and hosted validation pending.
