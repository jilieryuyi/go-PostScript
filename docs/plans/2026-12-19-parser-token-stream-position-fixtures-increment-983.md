# Increment 983 — Parser token-stream and source-position fixture alignment

- [x] Align successful-parse cursor assertions with the public Parse contract: the cursor advances past the explicit EOF token.
- [x] Align missing-EOF assertions with preflight atomicity: a stream rejected before parsing leaves cursor zero.
- [x] Replace `@` as an "illegal token" fixture with a byte the Lexer actually classifies as Illegal.
- [x] Ensure every synthetic EOF token has a zero-width source span.
- [x] Align composite delimiter token payload expectations with the Lexer contract (nil payload for delimiters).
- [x] Align negative BOS array-reference assertions with the explicit negative-offset/length diagnostic.
- [ ] Correct remaining source-position expectations using byte offsets and actual CR/LF handling.
- [x] Keep tests grouped in `parser/parser_test.go`.
- [ ] Re-run Go CI; do not infer full-test success from continue-on-error coverage steps.

## Evidence

Go CI #3013 coverage-stage logs on the current code show Parser tests still failing in cursor assertions, missing-EOF cursor expectations, invalid-token fixtures using `@` (which the Lexer tokenizes as a valid Name), non-zero-width synthetic EOF, composite token Value expectations, and negative array-reference diagnostic expectations. The runner cancelled Go setup and skipped baseline tests/race/fuzz/Vet, while continue-on-error coverage steps still emitted reports.

## Verification

Pending. Go CI #3013 run `50502816315` did not execute the baseline test step due cancelled Go setup. Coverage reports were produced but their collection steps are continue-on-error.

## Implemented

- Updated Parser success cursor expectations to include the consumed EOF token, and missing-EOF cached failures to preserve cursor zero.
- Replaced invalid-token fixtures using `@` with control-byte input that the Lexer actually rejects.
- Made synthetic EOF tokens zero-width in the top-level root and nested dictionary test builders.
- Corrected composite delimiter token payload expectations to `nil`.
- Updated negative array-reference diagnostics to the implementation's explicit negative offset/length message.
- Corrected malformed BOS source positions to point at the BOS envelope header rather than its payload.
- Corrected resolver callback expectations when lexing fails before Parser execution; no resolver callback may occur.
- Fixed nested BOS path AST assertions to unwrap the intermediate shared array and fixed Type 3 record fixtures to use the correct byte order and envelope length.
- Corrected shared subgraph depth fixtures and the transitive overlapping object-table views.
- Current CI #3030 was cancelled while queued; Runner Diagnostic #2644 remains queued. A fresh successful baseline run is still required.


## Follow-up fixes

- `7208f24`: corrected the mixed composite/BOS AST walk to reach the actual executable name leaf and updated the successful cursor to include EOF.
- `8ee3fae`: aligned the non-positive max-depth test with the actual `maximum composite nesting depth exceeded` diagnostic.
- `2a1d0f6`: selects the final unmatched array closer in the trailing-trivia atomicity test, not the earlier balanced composite closer.
- Additional current-main fixes from concurrent increments: shared nested BOS view-relative leaf expectations and zero-length slice capacity; resolver preflight error precedence; no resolver callbacks on lexical failure; Type 3 byte order and BOS record lengths.
- Go CI #3036 is pending; Runner Diagnostic #2650 is queued. Mixed-newline position cases and full suite/race/fuzz/Vet remain open.


Follow-up: commit `8ee3fae` aligns the default-depth diagnostic wording; commit `8d144f5` asserts the full BOS wrapper → empty-array AST for reachable zero-length references. Current CI #3038 is the next fresh validation run.
