# BOS extended top-level count boundaries — Increment 226

## Goal

Exercise the 16-bit top-level object count used by the extended BOS header at the transition above the normal one-byte count and at the maximum representable value.

## Audit findings

- Existing tests cover normal-header maximum count 255, normal total size 65535, and extended total size 65536.
- Existing extended-header fixtures use a top-level count of one; there is no direct check for extended counts 256 or 65535.
- The scanner reads the extended count as uint16 and uses it to validate/decode the object record area.

## Checklist

- [x] Inspect BOS header parsing and existing count/size boundary fixtures.
- [x] Archive the incremental plan before implementation.
- [x] Add extended-header fixtures for top-level counts 256 and 65535, validating decoded count, record count, first/last values, and total size.
- [x] Keep tests in `lexer/lexer_test.go`; do not add a test file.
- [x] Update Lexer coverage and development records.
- [x] Inspect CI diagnostics; CI failures do not block further increments.
- [x] Keep local formatting, test, and coverage status explicit if no executable Go environment is available.

## Acceptance

Both the first count above 255 and the uint16 maximum decode successfully from an extended header with consistent metadata and object values.

- Go CI Run 50327001342 / Job 155244466172 and Runner Diagnostic Run 50327001385 / Job 155244465242 failed. Jobs API returned empty step arrays; no actionable step-level logs were available.
- Local gofmt, focused/full tests, Race, Vet, and coverage remain unexecuted; the new boundary cases are committed but not runtime-verified.
