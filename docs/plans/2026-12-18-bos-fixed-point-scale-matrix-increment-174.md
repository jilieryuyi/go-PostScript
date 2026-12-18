# BOS fixed-point scale matrix — Increment 174

Date: 2026-12-18
Branch: main

## Goal
Exhaustively validate the lexer-to-BOS-object decoding contract for every assigned non-zero fixed-point scale and signed 32-bit boundary mantissas across byte-order and real-format token variants.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| P174-01 | Audit existing BOS real coverage | Completed | Existing tests cover selected signed boundaries and IEEE byte-order variants, but not the full 1–31 scale × signed-mantissa matrix |
| P174-02 | Add exhaustive scale/mantissa matrix | Completed (written) | Scales 1–31 × five mantissas × four token variants |
| P174-03 | Verify decoder output contract | Completed (written) | Exact float64 result, object count/type, and retained scale metadata |
| P174-04 | Keep tests colocated | Completed | Reuse lexer/lexer_test.go; no new test file |
| P174-05 | Archive plan, roadmap, status, and log | Completed | Plan, roadmap, status, and development log committed |
| P174-06 | Run formatting and Go verification | Pending | Record actual execution only; CI runner failures do not block next increment |

## Implementation record
- Added `TestDecodeBinaryObjectSequenceFixedPointScaleMatrix` to `lexer/lexer_test.go`.
- Matrix: 31 non-zero scales × 5 signed mantissas (MinInt32, -1, 0, 1, MaxInt32) × 4 BOS token variants (big/little endian and both native-real variants): 620 subtests.
- Verifies decoded float64 equals `math.Ldexp(float64(mantissa), -scale)`, exactly one object is produced, and the scale metadata is retained.
- Reused the existing `bosObject` record helper; no production code changes and no new test file.
- Test commits: `b2d2cd66fe2b76652b34948d1d63168fec34fcb0` and `57f3f3ab780dc21d095b6be2d1b1c327b18f7144`.

## Verification
Go execution is not available through the GitHub file-editing connector in this session. Formatting, focused Lexer tests, full tests, race/vet, and coverage remain unverified; no passing result is claimed.
