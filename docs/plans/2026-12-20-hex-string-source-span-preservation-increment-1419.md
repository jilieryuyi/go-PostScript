# Increment 1419 — Hex-string source spelling and span preservation

Date: 2026-12-20
Branch: `main`

## Goal
Strengthen the existing hexadecimal-string whitespace matrix so it verifies both decoded semantics and source fidelity. Whitespace is ignored for decoded bytes, but the token's raw Text and source span must retain the exact original spelling.

## Plan
- [x] 1419.1 Reconcile CI #3597 queue state and inspect current hex-string tests.
- [x] 1419.2 Confirm decoding, whitespace, invalid-byte positions, and EOF are already covered.
- [ ] 1419.3 Extend the existing `TestLexHexStringsAcceptEveryPostScriptWhitespaceByte` table with exact raw Text and token End positions.
- [ ] 1419.4 Keep tests in `lexer/lexer_test.go`; run formatting and tests only where execution is available.
- [ ] 1419.5 Update plan/status/log and inspect the replacement CI result.

## Acceptance
Every whitespace case asserts:
- decoded String value remains correct;
- `Token.Text` equals the complete original source, including ignored whitespace;
- token Start is offset 0 / line 1 / column 1;
- token End matches the exact byte offset and line/column after the closing delimiter.

## Constraints
- Only `main`.
- No additional test file.
- Do not claim tests or CI pass without execution evidence.
- Queue delays do not block useful development.
