# Increment 1165 — Preserve Fuzz and Vet failure diagnostics

- Branch: `main`
- Baseline HEAD: `e40a286b02795c2c05eb02654be8c4770300de03`
- Scope: harden the canonical Go CI so failures from fuzzing and `go vet` are retained as downloadable logs, matching the existing test and race diagnostics.

## Tasks
- [x] Re-read canonical `.github/workflows/ci.yml` and confirm test/race logs are captured but Fuzz/Vet logs are not.
- [x] Preserve the existing Go version, runner, test commands, coverage gates, and race/fuzz targets.
- [ ] Wrap each Fuzz and Vet command with explicit output capture and exit-code preservation.
- [ ] Include the new log files in the existing `go-ci-diagnostics` artifact.
- [ ] Re-read the updated workflow and inspect the diff for shell syntax and step-condition consistency.
- [ ] Verify a workflow run after the commit; do not claim execution success until Actions reports it.

## Validation
- Fuzz and Vet command exit codes must remain the step exit codes (logging must not mask failures).
- All diagnostic log files should be uploaded under the existing artifact name with `if: always()`.
- Keep both 100.0% Lexer/Parser coverage gates unchanged.
- Keep module tests consolidated in `lexer/lexer_test.go` and `parser/parser_test.go`.

## Status
- Workflow audit: complete.
- Workflow hardening: in progress.
- Runtime CI validation: pending runner allocation.
