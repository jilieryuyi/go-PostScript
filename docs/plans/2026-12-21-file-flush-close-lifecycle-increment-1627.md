# Increment 1627 — Flush and Close lifecycle serialization

## Goal
Lock down the lifecycle contract when File.Close races with an explicit File.Flush on a writable file.

## Checklist
- [x] Use a blocking flusher to hold an explicit Flush in flight.
- [x] Start Close while Flush is blocked, then release Flush and assert both operations complete successfully.
- [x] Verify Close performs its own flush, closes the underlying resource exactly once, and later Flush calls reject the closed file.
- [ ] Run focused tests, formatting, and hosted CI including race and coverage gates.

## Progress
Regression and plan/status/log updates are committed together. Hosted CI validation is pending.
