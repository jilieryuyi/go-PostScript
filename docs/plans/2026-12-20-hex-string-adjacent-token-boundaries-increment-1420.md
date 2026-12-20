# Increment 1420 — Hex-string adjacent-token boundary matrix

Date: 2026-12-20
Branch: `main`

## Goal
Mirror the established ASCII85 adjacency coverage for hexadecimal strings, verifying that the closing `>` is consumed exactly once and immediately following PostScript delimiters begin their own tokens.

## Plan
- [x] 1420.1 Recheck CI #3598 and inspect existing ASCII85/hex adjacency tests.
- [x] 1420.2 Confirm ASCII85 already has adjacency coverage; identify missing equivalent matrix for a hex string as the first token.
- [ ] 1420.3 Add table-driven adjacency cases to the existing Lexer test file for names, literal strings, hex strings, arrays, procedures, dictionaries, and comments.
- [ ] 1420.4 Assert token kinds, values, raw text, and exact source spans.
- [ ] 1420.5 Update plan/status/log and inspect CI after the source commit.

## Acceptance
- The hex string token ends immediately after its closing `>`.
- The following delimiter is recognized as the next token, not swallowed or reinterpreted.
- Token spans and EOF offsets match original source byte positions.
- No additional test file; no production change unless a regression is demonstrated.

## Validation
Formatting, focused/full tests, coverage, Race, Fuzz, Vet, and hosted CI are pending until actually run. Do not claim success without evidence.
