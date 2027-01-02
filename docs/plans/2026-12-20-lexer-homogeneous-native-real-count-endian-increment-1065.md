# Increment 1065 — Homogeneous native-real array count byte order

## Objective
Correct `TestLexHomogeneousNativeRealIgnoresIntegerByteOrder`, which currently encodes the one-element count as big-endian while exercising both big- and little-endian homogeneous-array representations. The little-endian case reads count 256 and correctly reports a truncated payload.

## Scope
- Update the existing test in `lexer/lexer_test.go` to encode count 1 using the byte order selected by representation 49 or 177.
- Keep the float payload encoded with `binary.NativeEndian` to test the intended native-real behavior.
- No production change and no new test file.

## Acceptance criteria
- [ ] Both representations decode exactly one native-endian float32 value of -2.25.
- [ ] Focused and full Lexer tests pass on CI.
- [ ] Other Lexer/Parser/Object/VM failures remain tracked independently.
- [ ] Update plan, status, and log incrementally.
