# Increment 844 — BOS sequence framing and header-length fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Exercise the BOS token scanner's ordinary and extended headers, declared total sizes, truncated headers/payloads, and trailing-source isolation.

## Plan
- [x] Archive this plan before implementation.
- [x] Add `FuzzBOSSequenceHeaderAndPayloadFraming` to the existing `lexer/lexer_test.go`.
- [x] Generate all four BOS token types with matching byte order and both header forms.
- [x] Vary top-level count, declared total size, bounded payload, and trailing bytes.
- [x] Cover zero top-level counts, undersized headers, exact-end payloads, truncation, and declared sizes beyond input.
- [x] For successful tokens, verify token spans stop exactly at the declared sequence boundary and trailing bytes remain unconsumed.
- [x] For errors, verify lexer and LexError positions remain within source bounds.
- [x] Keep tests in the existing Lexer test file.
- [ ] Run gofmt, focused fuzz, `go test ./...`, race, vet, and Lexer/Parser coverage when runtime access is available.
- [ ] Update development records and record actual CI/runtime validation status.

## Acceptance
- No panic for arbitrary BOS header and payload bytes.
- Successful token spans match declared total size exactly.
- Truncated or malformed framing produces bounded lexical errors.
- Trailing bytes are not swallowed by the BOS payload scanner.
