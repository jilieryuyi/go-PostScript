# Increment 816 — decimal exponent boundary and spelling matrix

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer numeric grammar and conversion
- Motivation: existing real grammar tests cover ordinary exponents, but do not pin down long zero-padded exponent fields, exponent magnitude boundaries, or consistent classification of syntactically valid values that exceed float64 range.
- Scope:
  - Extend existing `lexer/lexer_test.go`; do not create a new test file.
  - Cover lowercase/uppercase exponent markers, optional exponent signs, leading zeroes, decimal point variants, and extreme exponent values.
  - Verify the distinction between malformed numeric-looking names and valid numeric spellings whose conversion exceeds the implementation range.
- Acceptance criteria:
  - [ ] Zero-padded exponent fields with long leading zero runs parse to the expected finite value.
  - [ ] Positive and negative exponent spellings around representable range boundaries have explicit expected behavior.
  - [ ] Valid numeric syntax with positive overflow reports the numeric-range LexError at token start.
  - [ ] Malformed exponent spellings remain ordinary names rather than range errors.
  - [ ] Update plan, status, and parser coverage documentation.
  - [ ] Runtime validation is reported honestly; no unexecuted tests are described as passing.
  - [ ] Check CI; CI failures do not block development.
