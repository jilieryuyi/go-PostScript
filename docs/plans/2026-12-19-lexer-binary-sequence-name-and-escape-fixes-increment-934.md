# Increment 934 — lexer binary-sequence naming and escape fixes

## Goal
Restore package compilation by resolving the Go package-level identifier collision between the binary object sequence token kind and its decoded data type, and repair malformed Go rune/string escapes in the lexer whitespace regression table.

## Scope
- Rename the decoded data structure to `BinaryObjectSequenceData`; keep the public token kind `BinaryObjectSequence` stable.
- Update concrete type declarations, pointer assertions, composite literals, return signatures, and documentation references without changing token-kind comparisons.
- Correct byte fixtures to use actual Go escape sequences (`\t`, `\f`, `\r`, `\n`) and the intended decoded byte string.
- Keep related tests in existing lexer/parser test files.

## Checklist
- [x] Inspect package declarations and CI compiler diagnostics.
- [x] Renamed the decoded payload type to `BinaryObjectSequenceData` while preserving the `BinaryObjectSequence` token kind; updated lexer and parser production/tests.
- [x] Corrected tab/form-feed rune literals and the hex-string expected byte escape in `lexer/lexer_test.go`.
- [x] Updated development plan, status, log, and this plan.
- [ ] Check CI after fixes; failure does not block subsequent development.
- [ ] Do not claim local tests or formatting ran unless actually executed.
