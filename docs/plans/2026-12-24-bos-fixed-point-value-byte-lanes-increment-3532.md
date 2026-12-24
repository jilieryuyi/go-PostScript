# Increment 3532 — BOS fixed-point Value byte lanes

Date: 2026-12-24

## Goal
Extend BOS real-number coverage from IEEE binary32 values to the signed 32-bit fixed-point Value field.

## Scope
- Add `TestLexBinaryObjectSequenceFixedPointValueByteLanesExhaustive` beside existing BOS real Value tests in `lexer/lexer_test.go`.
- Exercise all 256 byte values in each of the four Value lanes, for scales 1, 16 and 31, across token types 128–131.
- Include signed-boundary and mixed-byte patterns.
- Verify the decoded float64 equals `math.Ldexp(float64(int32(raw)), -scale)`.
- Preserve sequence byte order for the signed integer payload; native-real byte interpretation applies to scale-zero IEEE values, not these fixed-point values.
- No production code change and no new test file.

## Acceptance
- Static review confirms all 4 encodings × 3 representative valid scales × 4 byte lanes × 256 byte values are covered, with additional patterns.
- Local `go test ./... -count=1 -v -timeout 300s` validation is pending user feedback.
- CI results are ignored.

## Progress
- [x] Test added to the existing lexer test file.
- [x] Committed on `main`.
- [ ] Await local full-suite validation.
