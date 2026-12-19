# Increment 811 — reject non-finite real payloads in parser inputs

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: parser
- Finding: parser payload validation currently checks that Real values have Go type float64, but does not reject NaN or ±Inf. The same gap exists for binary object type 2 and homogeneous-number-array float elements. These values are not valid PostScript real numbers, and caller-supplied token streams can bypass the lexer.
- Scope: enforce finite real values consistently at all three parser entry paths while preserving valid finite values, including zero and subnormal values.
- Test placement: extend existing `parser/parser_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Reject NaN, +Inf, and -Inf in ASCII Real tokens with a positioned SyntaxError.
  - [ ] Reject NaN, +Inf, and -Inf in BOS binary real object payloads.
  - [ ] Reject NaN, +Inf, and -Inf in homogeneous number arrays.
  - [ ] Preserve valid finite float64 values.
  - [ ] Update development plan/status and parser coverage records.
  - [ ] Runtime validation is reported honestly; do not claim tests passed unless executed.
  - [ ] Check CI; CI failures do not block development.
