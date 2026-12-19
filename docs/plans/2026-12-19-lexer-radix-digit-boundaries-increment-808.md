# Increment 808 — exhaustive PostScript radix digit boundaries

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: close a systematic radix grammar boundary gap by checking every supported radix (2 through 36), rather than relying on a few representative bases.
- Existing implementation review: `radixDigits` accepts ASCII decimal digits and letters case-insensitively, then rejects any digit whose numeric value is not below the selected radix. `parseNumber` converts accepted payloads as unsigned 64-bit bit patterns.
- Test placement: extend existing `lexer/lexer_test.go`; do not create a new test file.
- Acceptance criteria:
  - [ ] For every radix 2..36, accept zero and the highest legal digit with the exact expected value.
  - [ ] For every radix 2..35, reject the first out-of-range alphanumeric digit; for radix 36, reject a non-digit byte.
  - [ ] Verify uppercase alphabetic digits are accepted where applicable.
  - [ ] Verify the lexer classifies invalid radix lookalikes as names rather than numbers.
  - [ ] Append this plan before implementation and update development plan/status/coverage records.
  - [ ] Run gofmt, focused lexer tests, full tests, race, and vet where execution is available; never claim unrun validation.
  - [ ] Record CI diagnostics if available; CI failures do not block the next increment.

