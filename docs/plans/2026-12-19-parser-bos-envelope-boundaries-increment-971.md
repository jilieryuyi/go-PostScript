# Parser BOS envelope boundary matrix — Increment 971

## Context
Increment 970 added malformed EOF stream regressions. Continue Parser coverage work with a narrowly scoped boundary matrix for the BOS envelope validator. The existing Parser tests are intentionally consolidated in `parser/parser_test.go`.

## Scope
- Work directly on `main`.
- Exercise the 4-byte versus 8-byte BOS header threshold at top-level counts 255 and 256.
- Verify the minimum total-size boundary and exact object-record capacity on both sides of that threshold.
- Verify metadata validation is skipped only for the documented all-zero source-position case, while positioned spans must match the declared total size.
- Add tests to the existing `parser/parser_test.go`; no new Parser test file.
- Do not modify production behavior unless a test exposes a real contract defect.
- Record CI status separately; CI failure does not block further work.

## Checklist
- [ ] Test normal header threshold at count 255.
- [ ] Test extended header threshold at count 256.
- [ ] Test total-size below header and exact header-only boundaries.
- [ ] Test exact maximum record count and one-record overflow.
- [ ] Test source-span matching and mismatch with non-zero offsets.
- [ ] Update development plan, status, and log.
- [ ] Inspect CI evidence; do not claim tests ran unless logs show Go test output.

## Acceptance
All matrix cases are grouped in `parser/parser_test.go`, diagnostics match current validator contracts, and changes are committed to `main`. Test execution and coverage remain unverified until supported by actual runner output.
