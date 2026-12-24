# Increment 3617 — Homogeneous-array frame classifier / Lexer parity

## Goal
Prove that file-token frame completion for Binary Token type 149 agrees with the shared Lexer/parser for every possible representation byte.

## Findings
- Existing coverage exhaustively exercised all 256 representation bytes in the file-frame classifier, but only asserted frame-length classification.
- The Lexer independently accepts four representation families (32-bit fixed-point, 16-bit fixed-point, 32-bit real, with big-/little-endian variants) and rejects all other bytes.
- The two layers therefore need an explicit parity invariant, not only separate expected-value tables.

## Changes
- Added TestHomogeneousArrayFrameClassificationMatchesLexer to existing vm/vm_test.go.
- Iterate the complete 0x00–0xFF representation domain.
- For supported representations, construct a two-element payload using the correct count byte order; assert the classifier waits for the exact full payload and parseOneTokenSource accepts and consumes the entire frame.
- For unsupported representations, provide only the two-byte definitive-invalid prefix; assert the classifier marks it complete and parseOneTokenSource rejects it without claiming a token.
- No production-code change and no new test file.

## Acceptance / status
- [x] Accept user's full-suite pass for Increment 3616 and mark it VERIFIED / 100%.
- [x] Add all-256 representation classifier/parser parity regression.
- [x] Keep tests grouped in vm/vm_test.go.
- [ ] Await local focused/full Go test validation for this revision.
- [x] Ignore hosted CI results.

## Progress
IMPLEMENTED / 90% — regression committed to main; validation pending.
