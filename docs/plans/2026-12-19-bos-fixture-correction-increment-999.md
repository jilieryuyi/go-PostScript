# Increment 999 — BOS malformed-record fixture correction

Date: 2026-12-19
Branch: `main`

## Historical failures inspected
The old Go CI #3046 log reported two failures in `TestLexBinaryObjectSequenceRejectsMalformedInputs`.

### Reserved byte
The old fixture set byte 1 of the first BOS object record to 1. The decoder explicitly interprets this byte in the first record as the BOS tag (see `decodeBinaryObjectSequence`); it is not a reserved byte there. Only subsequent object records require byte 1 to be zero. The fixture now contains two integer records and sets byte 1 on the second record, where it is genuinely invalid.

### Negative system-name index
The old fixture treated raw value `0xffffffff` as a negative index. The BOS name-index field is an unsigned uint32, and the implementation deliberately preserves its full range. Existing resolver tests already cover high-bit values; this increment adds a no-resolver assertion that `0xffffffff` is retained as `EncodedSystemName{Index: 0xffffffff, Literal: true}`. The erroneous case was removed from malformed-input fixtures.

## Changes

- Updated only `lexer/lexer_test.go`.
- No production code changes.
- No additional test files.

## Checklist

- [x] Inspect historical failure output.
- [x] Align reserved-byte fixture with first-record BOS tag semantics.
- [x] Align system-name fixture with unsigned uint32 semantics.
- [x] Add explicit unresolved-index preservation coverage.
- [x] Commit directly on `main`.
- [ ] Run focused Lexer tests and fresh Go CI.

## Verification

Test-only commit: `1e2bd5c9f98458de7a6ee6787fc32cabc9b2f099`.
No test pass is claimed. Hosted CI runners were still pending/queued during this increment.
