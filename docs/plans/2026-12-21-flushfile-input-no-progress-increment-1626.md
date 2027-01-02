# Increment 1626 — flushfile input no-progress handling

## Goal
Verify that flushing a readable PostScript file cannot silently turn a stalled host reader into EOF or discard wrapper pushback.

## Checklist
- [x] Exercise a reader that supplies one byte and then repeatedly returns (0, nil).
- [x] Assert Flush returns io.ErrNoProgress.
- [x] Assert the file remains open and the pushed-back byte remains readable after the failed flush.
- [x] Assert the next stalled read is not converted into EOF.
- [ ] Run focused tests, formatting, and the full CI suite.

## Progress
Regression and plan/status/log updates are committed together. Hosted CI validation is pending.
