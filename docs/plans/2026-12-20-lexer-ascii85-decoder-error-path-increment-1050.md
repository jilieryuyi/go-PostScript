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
- [ ] Add focused helper tests for successful decode, malformed input error propagation, and empty input; keep tests in `lexer/lexer_test.go`.
- [ ] Preserve scanner-level validation before helper invocation and preserve the original `LexError` position/message contract.
- [ ] Inspect Go CI #3138 (50519453924) and subsequent runs. At last check #3138's test job remained queued; commits after the Increment 1049 test are not yet associated with visible workflow runs.
- [ ] Verify Lexer and Parser tests, race, fuzz, vet, and 100% package statement coverage on CI.
- [ ] Update the plan, development plan, status, and log with exact evidence; do not mark CI checks complete while queued.

## Guardrails

- No test file proliferation; keep Lexer tests in `lexer/lexer_test.go`.
- No bypassing or weakening `validateASCII85`.
- Do not discard decoder errors.
- Do not claim 100% coverage until a fresh CI coverage report confirms it.
