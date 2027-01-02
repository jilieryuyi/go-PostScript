# Increment 845 — BOS opaque payload line-ending continuity

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Verify lexer byte offsets and line/column positions remain consistent when CR, LF, and CRLF occur inside BOS opaque payloads, including CRLF split across the payload/text boundary.

## Plan
- [x] Archive this plan before implementation.
- [x] Add `FuzzBOSOpaquePayloadLineEndingContinuity` to the existing `lexer/lexer_test.go`.
- [x] Build valid string-bearing BOS tokens whose opaque string bytes contain arbitrary CR/LF combinations.
- [x] Force a terminal CR in each BOS payload and place LF immediately after the token to exercise pending-CR continuity.
- [x] Parse ordinary text between two BOS tokens and verify token kinds, values, offsets, and line/column positions.
- [x] Cover all four BOS token types and matching byte orders.
- [x] Compare lexer positions against an independent CR/LF/CRLF position calculator.
- [x] Keep tests in the existing Lexer test file; do not add production changes unless a concrete defect is exposed.
- [ ] Run gofmt, focused fuzz, `go test ./...`, race, vet, and Lexer/Parser coverage when runtime access is available.
- [ ] Update the development plan, status, log, and parser coverage records.

## Acceptance
- No panic for arbitrary bounded binary string bytes.
- A CR at the end of a BOS payload followed by LF outside it counts as one line ending.
- All subsequent token start/end positions match an independent source-position calculation.
- Consecutive BOS and ordinary text tokens preserve exact source offsets.
