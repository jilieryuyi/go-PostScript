# Increment 1158 — Lexer and Parser pre-coverage audit

- Branch: `main`
- Scope: inspect existing test contracts and CI evidence before selecting the next coverage-driven code change.
- Reason: latest Go CI run `50542294870` remains pending with no allocated jobs; Runner Diagnostic `50542294853` remains queued. Without a coverage profile, line/statement gaps cannot be identified reliably.
- Test organization: keep Lexer tests in `lexer/lexer_test.go` and Parser tests in `parser/parser_test.go`; do not create another test file for an already-covered helper.

## Audit findings
- Lexer numeric grammar helpers (`parseNumber`, `numericSyntax`, `decimalDigits`, `signedDecimalDigits`, `radixDigits`, `realSyntax`) have dedicated helper tests and end-to-end tokenization coverage.
- Lexer name escapes, hexadecimal strings, ASCII85 validation/decoding, whitespace/comment termination, CRLF accounting, and binary-token boundaries have focused tests in the existing Lexer test file.
- Parser `parseTokens` is exercised through `Parse`; binary object materialization implementation paths are exercised through the resolver/budget wrappers and Parser integration tests.
- A static name-reference audit is not a substitute for `go tool cover`; do not infer 100% coverage from test names or source references.

## Tasks
- [x] Archive this plan before the audit.
- [x] Recheck current `main` HEAD and recent Go CI/Runner Diagnostic state.
- [x] Review Lexer numeric grammar and scanner tests for a concrete uncovered contract.
- [x] Review Parser helper call paths and existing integration tests for a concrete uncovered contract.
- [x] Avoid adding duplicate tests where existing tests already cover the same contract.
- [ ] Run gofmt, `go test ./...`, `go test -race ./...`, `go vet ./...`, and collect Lexer/Parser coverage when a runner starts.
- [ ] Use the actual coverage report to choose the next source/test increment; no 100% coverage claim until the report shows 100.0%.

## Acceptance criteria
An evidence-based coverage gap is selected before adding tests or changing implementation; existing grouped test files remain consolidated; all validation status is reported from actual command output.

## Status
Source audit completed; no new test or production-code change was justified by the available evidence. Runtime validation and coverage measurement remain blocked by hosted-runner allocation.

## Follow-up validation attempt
- [x] Rechecked that the pending Go CI and Runner Diagnostic runs are tied to code commit `8c04d8af5ee559a431cdc8b064c87ffb6f9102c5`, not the later documentation-only HEAD.
- [x] Confirmed the diagnostic workflow is also queued and has no started steps; there are no coverage artifacts.
- [x] Attempted a fresh local shallow clone of `main` to run the Go checks independently; clone failed because this execution environment cannot resolve `github.com` (DNS lookup failure).
- [ ] Local `gofmt`, tests, race, vet and coverage remain unrun. Do not mark them successful.
