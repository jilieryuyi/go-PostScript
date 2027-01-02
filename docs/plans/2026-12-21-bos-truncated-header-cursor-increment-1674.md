# Increment 1674 — Truncated BOS header cursor recovery

## Scope
Verify the scanner's exact cursor boundary when the normal header read or extended-header read is truncated, and ensure both incremental and aggregate lexer APIs resume consistently.

## Checklist
- [x] Cover normal and extended header truncation for BOS types 128–131.
- [x] Assert the cursor remains immediately after the last fully consumed header stage.
- [x] Assert subsequent `Next()` and resumed `All()` recover the trailing integer and EOF.
- [ ] Run gofmt and focused truncated-header tests.
- [ ] Run full tests, race, fuzz, vet, and configured coverage gates; inspect and repair actual CI failures.

## Status
Regression tests committed directly to `main` in `61a7902`. Hosted validation pending; no local Go execution is available in this session.
