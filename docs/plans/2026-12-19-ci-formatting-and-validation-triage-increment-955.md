# CI formatting and validation triage — Increment 955

## Evidence

- Parser CRLF production fix: `5bad7d9`.
- Parser regression test in the existing `parser/parser_test.go`: `43bd6fb`.
- Go CI #2898 (run `50491810081`) checked out the test commit. The formatting step failed, so the ordinary test step was skipped. The coverage gate also failed; because tests were skipped, this result does not establish a source-level coverage regression.
- Runner Diagnostic #2512 (run `50491810101`) successfully checked out the same test commit and set up Go; its complete test suite was still running at plan creation.
- The Go CI job log endpoint returned BlobNotFound, so the exact formatting diagnostic is not yet available. Do not guess which file or line is responsible.
- CI #2897 was cancelled during hosted Go setup; its skipped test/coverage result is not a source verdict.

## Scope

- Keep working on `main`; do not create a feature branch.
- Retrieve the completed Runner Diagnostic result and available logs/coverage evidence for commit `43bd6fb`.
- Identify the exact formatting discrepancy from a retrievable diagnostic or by comparing the changed Go files with gofmt output; fix only verified formatting issues.
- Keep Parser tests in `parser/parser_test.go`; keep Lexer tests in `lexer/lexer_test.go`; do not create per-case test files.
- After formatting is repaired, continue the outstanding language-parser and lexer coverage work based on actual failing test/coverage evidence.
- CI failures remain non-blocking; distinguish infrastructure cancellation, skipped checks, formatting failures, test failures, and coverage failures.

## Checklist

- [x] Archive this incremental plan before further code changes.
- [x] Record the current CI state without claiming skipped tests or coverage as passing.
- [x] Retrieved Runner Diagnostic #2512: full suite failed; Lexer coverage 99.4%, Parser coverage 97.2%.
- [x] Retrieved Go CI #2898 diagnostic: only `parser/parser_test.go` was reported by `gofmt -l`.
- [x] Corrected the two field-alignment deltas in the CRLF regression fixture in existing `parser/parser_test.go` (commit `6d21ee3`).
- [ ] Update the plan, development status, and development log with evidence and commit references.
- [x] Selected Increment 956 from concrete Parser fixture/fuzz and Vet diagnostics; no test files were added.

## Acceptance

- No formatting fix is made on guesswork.
- Latest validation state is accurately recorded; skipped or unavailable checks are never marked passed.
- Test files remain consolidated by module.
- Development continues on `main` even when hosted CI is unavailable or failing.
