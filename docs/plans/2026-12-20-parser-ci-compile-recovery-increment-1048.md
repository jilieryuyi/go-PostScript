# Increment 1048 — CI compile and formatting recovery

Date: 2026-12-20
Branch: `main`
Base: `d0659d6082dc084c24b383851ab25232d3a0ebdf`

## Goal

Resolve the confirmed Parser test compile errors exposed by Go CI, preserve the existing fuzz assertions, and verify that the formatting correction clears the repository-wide gofmt gate.

## Evidence

- Go CI #3132 job log for commit `b93d13eb89b8dda01c95b3700bfd4d00e92121b4` is now retrievable.
- Formatting failure was caused by `parser/parser_test.go`; its exact gofmt diff was applied in commit `d0659d6082dc084c24b383851ab25232d3a0ebdf`.
- `go vet` and both Lexer/Parser coverage compilation report unused local declarations:
  - `parser/parser_test.go:24981`: `failingRootIndex` in nested invalid integer payload fuzz test.
  - `parser/parser_test.go:25080`: `failingRootIndex` in nested invalid atom payload fuzz test.
- The two fuzz tests intentionally assert preflight rollback to parser position 0; the unused variables do not participate in those assertions and should be removed, not wired into unrelated expectations.

## Checklist

- [x] Archive this plan before code changes.
- [x] Apply CI-reported gofmt changes to the consolidated Parser test file.
- [x] Remove the two unused `failingRootIndex` declarations while preserving the fuzz cases and their position-zero rollback assertions (commit `9acb725b3d413c767c6b114c32d4fb3971648f32`).
- [x] Apply the exact CI-reported gofmt diff (commit `d0659d6082dc084c24b383851ab25232d3a0ebdf`) and normalize spacing before the concurrent regression (`b513707dbedfd0cbc1ce182d16ff27a531426bdf`). Fresh CI gofmt verification is pending.
- [ ] Run focused Parser tests, `go test ./...`, race, fuzz smoke tests, vet, and Lexer/Parser coverage through CI.
- [ ] Inspect Go CI #3137 (`50519355306`) and Runner Diagnostic #2751 (`50519355389`); both were pending/queued with no jobs allocated at the last check. The next Increment 1049 test commit is awaiting workflow association.
- [ ] Update the plan, development plan, status, and log with completed items and verified CI state.

## Guardrails

- Keep Parser tests grouped in `parser/parser_test.go`; no new test file.
- No production-code changes unless CI reveals a real implementation defect.
- Do not claim local test execution; the connected GitHub workflow is the validation runner.
- CI infrastructure failures do not block the next planned increment.
