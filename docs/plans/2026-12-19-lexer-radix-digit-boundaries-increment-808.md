# Increment 808 — exhaustive PostScript radix digit boundaries

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: lexer
- Scope: close a systematic radix grammar boundary gap by checking every supported radix (2 through 36), rather than relying on a few representative bases.
- Existing implementation review: `radixDigits` accepts ASCII decimal digits and letters case-insensitively, then rejects any digit whose numeric value is not below the selected radix. `parseNumber` converts accepted payloads as unsigned 64-bit bit patterns.
- Test placement: extend existing `lexer/lexer_test.go`; do not create a new test file.
- Acceptance criteria:
  - [x] For every radix 2..36, accept zero and the highest legal digit with the exact expected value.
  - [x] For every radix 2..35, reject the first out-of-range alphanumeric digit; for radix 36, reject a non-digit byte.
  - [x] Verify uppercase alphabetic digits are accepted where applicable.
  - [x] Verify the lexer classifies invalid radix lookalikes as names rather than numbers.
  - [x] Archived plan before implementation; test added to existing `lexer/lexer_test.go`; no new test file.
  - [ ] gofmt, focused lexer tests, full tests, race, and vet not executed in this GitHub-only session; no pass claimed.
  - [ ] CI status not checked for this commit yet; CI failures do not block the next increment.


- CI: Go CI run `50465342395` and Runner Diagnostic run `50465342443` failed. Both jobs returned empty step lists; log downloads returned `BlobNotFound`, so no actionable root cause is available. CI failure does not block development.
