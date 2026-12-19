# Increment 1050 — ASCII85 decoder error-path isolation

Date: 2026-12-20
Branch: `main`
Base: `4639ca71a757ddce89d03e1ab31cfa8855060a76`

## Goal

Resolve the remaining ASCII85 scanner statement-coverage gap without weakening validation or hiding decoder errors. The existing scanner validates the full PostScript ASCII85 alphabet, tuple placement, one-digit suffix, and 32-bit tuple bounds before calling the standard decoder. Consequently, malformed decoder input is rejected before the decoder's defensive error branch can be reached through the public Lexer.

## Checklist

- [x] Archive this plan before implementation.
- [x] Confirm historical CI coverage: `scanASCII85` 94.7%, `validateASCII85` 95.7%; Lexer total 99.7%. This profile predates the partial-tuple overflow regression.
- [x] Move decoding and positioned LexError conversion into the independently testable decodeASCII85Token method; scanASCII85 retains validation and delegates without a dead defensive branch.
- [x] Add focused method tests for successful decode, malformed input error propagation with the original source position, and empty input; keep tests in `lexer/lexer_test.go`.
- [x] Preserve scanner-level validation before helper invocation and the original `LexError` position/message contract.
- [ ] Inspect Go CI #3138 (50519453924), #3142 (50519688970), and #3145 (50519855924). The latest #3145 test job was not yet allocated; Runner Diagnostic #2759 (50519855929) was queued.
- [ ] Verify Lexer and Parser tests, race, fuzz, vet, and 100% package statement coverage on CI.
- [x] Update the plan, development plan, status, and log with implementation commits and current CI state; CI validation remains open.

## Guardrails

- No test file proliferation; keep Lexer tests in `lexer/lexer_test.go`.
- No bypassing or weakening `validateASCII85`.
- Do not discard decoder errors.
- Do not claim 100% coverage until a fresh CI coverage report confirms it.
