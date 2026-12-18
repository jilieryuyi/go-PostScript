# Lexer binary token truncation matrix — Increment 225

## Goal

Systematically verify that every proper prefix of representative valid binary tokens is rejected as a lexical error, with the error anchored at the token's starting position.

## Audit

- Existing tests cover selected truncation cases for binary integers, reals, strings, fixed-point values, homogeneous arrays, and binary object sequences.
- The existing cases do not systematically check every possible cut point of representative complete token encodings.
- This increment is test-focused; no production behavior change is planned unless the new matrix exposes a concrete defect.

## Checklist

- [x] Inspect binary token dispatch and existing truncation tests.
- [x] Archive this incremental plan before implementation.
- [x] Add a table of valid representative binary encodings spanning primitive, string, homogeneous-array, and BOS tokens.
- [x] For every encoding, test every proper prefix after the introducer and require a LexError at offset 0.
- [ ] Keep tests in `lexer/lexer_test.go`; do not create another test file.
- [x] Update Lexer coverage and development records.
- [x] Inspect CI diagnostics; CI failures do not block further increments.
- [ ] Run gofmt and tests/coverage only if an executable Go environment is available; otherwise explicitly leave validation unverified.

## Acceptance

Every proper prefix of each fixture is rejected with a token-start LexError; complete fixtures remain valid; documentation records the verification limitation accurately.

- Go CI Run 50326643262 / Job 155243187453 and Runner Diagnostic Run 50326643184 / Job 155243185820 completed with failure. Jobs API returned empty step arrays; no actionable step-level logs were available.
- Local gofmt, focused/full tests, Race, Vet, and coverage remain unexecuted. The matrix is committed but validation remains unverified.
