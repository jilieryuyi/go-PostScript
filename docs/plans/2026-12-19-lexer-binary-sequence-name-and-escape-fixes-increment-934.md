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
- [x] Inspected Go CI #2835 and Runner Diagnostic #2453 logs. Fixed parser composite-literal syntax errors, lexer test integer conversions and token-kind field, and duplicate test name. A newer Go CI #2840 still fails its formatting step; its detailed gofmt file list is not yet available. Runner Diagnostic #2454 is still running at last check.
- [ ] Do not claim local tests or formatting ran unless actually executed.
