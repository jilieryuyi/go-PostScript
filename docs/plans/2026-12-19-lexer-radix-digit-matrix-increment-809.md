# Increment 809 — complete per-radix digit-value matrix

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: extend radix coverage from boundary representatives to every legal digit value for every supported base, and verify multi-digit accumulation.
- Prior work: Increment 808 covered zero, maximum digit, first invalid digit, uppercase maximum digit, and invalid-name classification for bases 2..36.
- Test placement: extend the existing radix test in `lexer/lexer_test.go`; no new test file.
- Acceptance criteria:
  - [ ] For each base 2..36, verify every legal digit 0..base-1 parses to its exact numeric value.
  - [ ] For each base, verify a two-digit value containing the maximum digit accumulates correctly.
  - [ ] Verify uppercase forms of all alphabetic digits are accepted with the same value.
  - [ ] Keep the existing invalid-boundary assertions intact.
  - [ ] Update development plan/status and lexer coverage notes incrementally.
  - [ ] Runtime tests/gofmt/coverage not claimed unless actually executed.
  - [ ] Check CI and record diagnostics; CI failures do not block development.

