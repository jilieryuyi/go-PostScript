# Increment 994 — Strict PostScript ASCII85 validation

- [x] Investigate CI failures in `TestLexASCII85RejectsOutOfRangeDigitsAndOverflowingTuples` and `TestLexASCII85RejectsVerticalTabAsWhitespace`.
- [x] Confirm `scanASCII85` compacted PostScript whitespace and then passed all remaining bytes directly to Go's permissive `encoding/ascii85` decoder, which can ignore invalid alphabet bytes.
- [x] Add `validateASCII85` before decoding. It checks `!` through `u`, allows `z` only between complete tuples, rejects one-digit tails, and checks full and padded partial tuples against the 32-bit maximum.
- [x] Keep the implementation in `lexer/lexer.go` and tests in the existing `lexer/lexer_test.go`.
- [ ] Run focused ASCII85 tests and `go test ./...` in CI; validation is pending.
- [ ] Confirm accepted PostScript partial tuples and inspect any remaining lexer failures.

## Evidence

- Baseline Go CI #3046 failed malformed ASCII85 cases `<~uuuuu~>` and `<~zz~>` as accepted input, and treated vertical tab as accepted data.
- Code commit: `86095c56bf138093042031482270ccb64ba499aa`.
- Go CI #3050 was pending without allocated jobs at the time of this change; no test pass is claimed.
