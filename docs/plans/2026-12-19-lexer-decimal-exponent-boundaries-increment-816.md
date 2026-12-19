# Increment 816 — decimal exponent boundary and spelling matrix

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: lexer numeric grammar and conversion
- Motivation: existing real grammar tests cover ordinary exponents, but do not pin down long zero-padded exponent fields, exponent magnitude boundaries, or consistent classification of syntactically valid values that exceed float64 range.
- Scope:
  - Extend existing `lexer/lexer_test.go`; do not create a new test file.
  - Cover lowercase/uppercase exponent markers, optional exponent signs, leading zeroes, decimal point variants, and extreme exponent values.
  - Verify the distinction between malformed numeric-looking names and valid numeric spellings whose conversion exceeds the implementation range.
- Acceptance criteria:
  - [x] Added long zero-padded positive/negative exponent and explicit-sign cases with exact expected values.
  - [x] Added maximum-finite, minimum-subnormal, and negative-underflow boundary cases.
  - [x] Added positive/negative overflow cases asserting numeric-range LexError and token-start position.
  - [x] Added malformed exponent/name classification cases.
  - [x] Updated plan, status, and parser coverage documentation.
  - [ ] gofmt and runtime tests not executed in this GitHub-only session; no pass claimed.
  - [ ] Check CI; CI failures do not block development.

- CI: Go CI #2660 and Runner Diagnostic #2274 failed. Both jobs returned empty step lists; log downloads returned `BlobNotFound`, so no actionable root cause is available. CI failure does not block development.
