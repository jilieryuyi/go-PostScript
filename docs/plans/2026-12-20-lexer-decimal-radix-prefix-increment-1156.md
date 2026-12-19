# Increment 1156 — Lexer decimal-radix prefix classifier boundaries

- Branch: `main`
- Scope: Lexer numeric/name classification helper `hasDecimalRadixPrefix`.
- Audit finding: The helper has no direct test reference in `lexer/lexer_test.go`. Existing malformed-radix integration cases cover several end-to-end paths, but do not isolate the classifier's contract: a decimal prefix before `#` is recognized even when the radix or digits after the marker are invalid.
- Test placement: Extend the existing `lexer/lexer_test.go`; do not create a new test file.

## Tasks
- [ ] Archive a focused table-driven test for valid decimal prefix, empty/missing prefix, signed prefix, non-decimal prefix, and malformed suffix cases.
- [ ] Verify this helper only classifies the prefix; it does not validate radix range or suffix digits.
- [ ] Reconcile and remove the redundant Increment 1155 helper-matrix test, because `TestParserValidationHelperContracts` already covers the same contracts.
- [ ] Update development plan, status, log, and Parser coverage records with the cleanup and new increment.
- [ ] Run gofmt, focused Lexer test, `go test ./...`, race, vet, and coverage when a runner is available. Do not mark any as passed without output.
- [ ] Inspect latest Go CI and Runner Diagnostic; distinguish queue/cancellation from code failures.

## Acceptance criteria
The helper contract has focused cases in the existing Lexer test file; no test-file proliferation; Increment 1155 duplication is removed; validation state remains evidence-based.

## Status
Plan archived before implementation; implementation and validation pending.
