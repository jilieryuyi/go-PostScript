# Increment 3536 — Standalone binary numeric Value byte lanes

Date: 2026-12-24

## Goal
Strengthen LanguageLevel 2/3 standalone binary numeric token coverage for 32-bit integer and IEEE/native real payload decoding.

## Scope
- Add `TestLexStandaloneBinaryNumericValueByteLanesExhaustive` to the existing `lexer/lexer_test.go`.
- Cover token 132 (big-endian int32), 133 (little-endian int32), 138 (big-endian real32), 139 (little-endian real32), and 140 (native-endian real32).
- For each token encoding, exercise all 256 byte values in each of the four payload byte lanes.
- Assert signed int32-to-int64 conversion or exact float32-to-float64 bit result.
- Assert token end/cursor, opaque payload handling, following ASCII integer, and EOF.
- No production change and no new test file.

## Coverage
- 5 encodings × 4 byte lanes × 256 byte values = 5,120 cases.
- Existing full-domain int8/int16 tests and deterministic int32 samples remain complementary.

## Acceptance
- Static review confirms all five encodings and every byte lane/value are covered.
- User local `go test ./... -count=1 -v -timeout 300s` validation pending.
- CI results are ignored.

## Progress
- [x] Exhaustive test added to existing lexer test file.
- [x] Committed on `main`.
- [ ] Await user local full-suite validation.
