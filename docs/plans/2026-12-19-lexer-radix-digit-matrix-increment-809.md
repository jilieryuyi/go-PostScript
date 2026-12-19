# Increment 809 — complete per-radix digit-value matrix

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: lexer
- Scope: extend radix coverage from boundary representatives to every legal digit value for every supported base, and verify multi-digit accumulation.
- Prior work: Increment 808 covered zero, maximum digit, first invalid digit, uppercase maximum digit, and invalid-name classification for bases 2..36.
- Test placement: extend the existing radix test in `lexer/lexer_test.go`; no new test file.
- Acceptance criteria:
  - [x] For each base 2..36, verify every legal digit 0..base-1 parses to its exact numeric value.
  - [x] For each base, verify a two-digit value containing the maximum digit accumulates correctly.
  - [x] Verify uppercase forms of all alphabetic digits are accepted with the same value.
  - [x] Kept Increment 808 invalid-boundary assertions intact; added a separate matrix test in the same `lexer/lexer_test.go`.
  - [x] Updated development plan/status and lexer coverage notes.
  - [ ] gofmt, focused lexer tests, full tests, race, vet, and coverage not executed in this GitHub-only session; no pass claimed.
  - [ ] CI check pending; CI failures do not block development.


- CI: Go CI #2649 and Runner Diagnostic #2263 failed. Both jobs exposed empty step lists; log downloads returned `BlobNotFound`, so no root cause could be established. CI failure does not block development.
