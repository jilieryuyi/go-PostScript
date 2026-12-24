# Increment 3529 — BOS real Value byte-lane coverage

## Goal
Exhaustively exercise the four raw Value byte lanes for BOS real objects under all standard and native-real encodings.

## Coverage
- BOS token types 128–131: big/little IEEE and big/little native-real.
- Object type 2 with Length=0, covering IEEE binary32 or host-native binary32 interpretation.
- All 256 byte values in each of the four raw Value lanes for every encoding.
- Additional zero, finite extrema, infinities, NaN, negative zero, and all-ones patterns.
- Compare the exact float64 bit representation produced from the expected binary32 value, including NaN payload behavior.

## Implementation
- Add `TestLexBinaryObjectSequenceRealValueByteLanesExhaustive` beside existing BOS Integer Value tests in `lexer/lexer_test.go`.
- Native-real fixture bytes are written with `binary.NativeEndian`; standard IEEE fixtures retain the token-selected byte order.
- No production changes and no new test file.

## Validation
- Static review only; no Go test command executed here.
- Await user local full-suite feedback. Ignore CI results.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
