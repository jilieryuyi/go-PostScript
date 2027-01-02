# Increment 1156 — Lexer decimal-radix prefix classifier boundaries

- Branch: `main`
- Scope: Lexer numeric/name classification helper `hasDecimalRadixPrefix`.
- Audit finding: The helper has no direct test reference in `lexer/lexer_test.go`. Existing malformed-radix integration cases cover several end-to-end paths, but do not isolate the classifier's contract: a decimal prefix before `#` is recognized even when the radix or digits after the marker are invalid.
- Test placement: Extend the existing `lexer/lexer_test.go`; do not create a new test file.

## Tasks
- [x] Added `TestHasDecimalRadixPrefixBoundaries` in `lexer/lexer_test.go` for valid decimal prefix, empty/missing prefix, signed prefix, non-decimal prefix, and malformed suffix cases.
- [x] Asserted that invalid radix/suffix spellings still classify as decimal-radix candidates; the helper does not validate base range or suffix digits.
- [x] Removed redundant Increment 1155 test in commit `c8ba1af5d49362f237151fae16055b714448ba9d`; existing `TestParserValidationHelperContracts` already covers those Parser helper contracts.
- [ ] Update development plan, status, log, and Parser coverage records with the cleanup and new increment.
- [ ] Run gofmt, focused Lexer test, `go test ./...`, race, vet, and coverage when a runner is available. Do not mark any as passed without output.
- [ ] Inspect latest Go CI and Runner Diagnostic; distinguish queue/cancellation from code failures.

## Acceptance criteria
The helper contract has focused cases in the existing Lexer test file; no test-file proliferation; Increment 1155 duplication is removed; validation state remains evidence-based.

## Status
Plan archived before implementation; test implementation committed as `8c04d8af5ee559a431cdc8b064c87ffb6f9102c5`; runtime validation pending.
