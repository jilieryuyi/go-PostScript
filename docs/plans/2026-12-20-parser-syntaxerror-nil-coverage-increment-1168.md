# Increment 1168 — Close Parser SyntaxError nil-receiver coverage gap

- Branch: `main`
- Baseline HEAD: `bffb41eb69bc7a80d3104f592d283969f2fa15d9`

## Evidence
- [x] Retrieved a completed historical Runner Diagnostic job and its logs/artifact.
- [x] The job ran on commit `b59662d956e5e7708093cad22aaaacb274934a4a`, not current main; its broad test failures are stale and must not be treated as current-main failures.
- [x] The historical coverage report measured Lexer at 100.0% and Parser at 99.9%.
- [x] The only reported Parser function below full coverage was `(*SyntaxError).Error` at 66.7%; current source contains a nil-receiver branch returning `parser: <nil>`.

## Plan
- [x] Added a focused nil-receiver test to the existing aggregated `parser/parser_test.go`.
- [x] Kept parser tests in the existing module test file; no new test file was created.
- [x] Re-read the changed test and confirmed the canonical CI coverage gates are unchanged.
- [ ] Wait for a current-main Actions run and inspect its actual result; do not extrapolate from the historical commit.

## Validation
- Historical CI proves the coverage gap existed at its tested commit only.
- Current-main 100.0% Parser coverage is not established until a current-main coverage report completes.
