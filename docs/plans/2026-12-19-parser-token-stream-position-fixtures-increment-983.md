# Increment 983 — Parser token-stream and source-position fixture alignment

- [ ] Align successful-parse cursor assertions with the public Parse contract: the cursor advances past the explicit EOF token.
- [ ] Align missing-EOF assertions with preflight atomicity: a stream rejected before parsing leaves cursor zero.
- [ ] Replace `@` as an "illegal token" fixture with a byte the Lexer actually classifies as Illegal.
- [ ] Ensure every synthetic EOF token has a zero-width source span.
- [ ] Align composite delimiter token payload expectations with the Lexer contract (nil payload for delimiters).
- [ ] Align negative BOS array-reference assertions with the explicit negative-offset/length diagnostic.
- [ ] Correct remaining source-position expectations using byte offsets and actual CR/LF handling.
- [ ] Keep tests grouped in `parser/parser_test.go`.
- [ ] Re-run Go CI; do not infer full-test success from continue-on-error coverage steps.

## Evidence

Go CI #3013 coverage-stage logs on the current code show Parser tests still failing in cursor assertions, missing-EOF cursor expectations, invalid-token fixtures using `@` (which the Lexer tokenizes as a valid Name), non-zero-width synthetic EOF, composite token Value expectations, and negative array-reference diagnostic expectations. The runner cancelled Go setup and skipped baseline tests/race/fuzz/Vet, while continue-on-error coverage steps still emitted reports.

## Verification

Pending. Go CI #3013 run `50502816315` did not execute the baseline test step due cancelled Go setup. Coverage reports were produced but their collection steps are continue-on-error.