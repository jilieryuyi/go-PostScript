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


## Follow-up repair notes

- CI exposed additional test compilation defects across parser, object, and VM test suites. Follow-up commits corrected invalid slice capacity bounds, byte/uint32/uint16 type mismatches, stale `EncodedSystemName.Name`/`lexer.TokenKind` references, malformed append construction, channel range syntax, missing imports, invalid nested composite literals, non-comparable `object.Object` comparisons, and stale ExecutionStack `Peek` calls.
- Restored missing parser helper sizing and float type assertion in production code; fixed BOS header metadata test setup and radix name-escape fixtures.
- All Go files were formatted in a one-time main-only CI formatting job; formatting commit `84edd89d9913bbbe52722a057bda327d0ba474c8`. The temporary workflow was removed in `a96fe43db5d6b7ef528eb9fda49ac79be3abf4b3`.
- Go CI #2846 confirmed `Check Go formatting` success, but full tests and coverage gate still failed. Lexer statement coverage remained 99.4%; parser coverage was 0.0% at that run because parser test compilation failed.
- Latest code repair commit: `7a368da8a04861a3e7fb67d7d5e6883f224dedb8`. Go CI #2857 and Runner Diagnostic #2471 were queued/in progress at last poll; final validation pending.
