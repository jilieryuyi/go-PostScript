# Increment 988 — Persist Go test, Parser coverage, and race diagnostics as CI artifacts

- [x] Confirm repeated GitHub Actions job-log downloads return `BlobNotFound`, preventing identification of the exact `go test ./...` and race failures.
- [x] Update the main `go test ./...` step to tee complete output into `go-test.log` while preserving the original command exit code.
- [x] Update Parser coverage collection to tee output into `parser-coverage.log` while preserving its exit code and existing continue-on-error behavior.
- [x] Update the race detector step to tee output into `race-test.log` while preserving the original command exit code.
- [x] Add an always-run `go-ci-diagnostics` artifact upload for the three diagnostic logs.
- [ ] Inspect the next completed Go CI diagnostics artifact and identify exact failing tests and race reports.
- [ ] Fix confirmed code/test failures; do not infer causes from empty coverage profiles.
- [ ] Verify the `cancel-in-progress: false` queue policy using a new run created from the updated workflow version.
- [ ] Update status/log with the diagnostic findings and actual verification results.

## Rationale

GitHub's workflow job log endpoint repeatedly returned BlobNotFound for completed and retried jobs. This blocked root-cause analysis even though step conclusions showed that `go test ./...`, Parser coverage collection, coverage enforcement, and race detection failed. Persisting command output as artifacts provides an independent retrieval path and makes failures diagnosable without relying on the Actions log blob endpoint.

## Implementation

- `.github/workflows/ci.yml`: test, Parser coverage, and race commands now write their output to dedicated logs using `tee`; each step captures and returns the original Go command's exit status.
- Added always-run `go-ci-diagnostics` artifact upload.
- Commit: ea29eaa00d24830dcb7e386870258f9d2936dbae.
- No Go source or test code changed.

## Validation

- Workflow YAML syntax and shell behavior await the new GitHub Actions run.
- Earlier Go CI #3038 (Run 50504582293) failed main tests and race; Parser coverage profile was only `mode: set`; three fuzz jobs and Vet passed. The rerun of that historical commit also failed main tests and race, but job logs remain unavailable.
- The updated workflow commit triggers a new Go CI run; result pending.
## First run with diagnostic-artifact workflow (Go CI #3040, Run 50504957088)

- Workflow was parsed and executed; hosted runner setup, checkout, Go setup, and gofmt all passed.
- `go test ./...` failed again; Parser coverage gate failed; race detector failed. Lexer grammar fuzz passed. Parser source fuzz is still running; arbitrary-token fuzz, diagnostics upload, and Vet have not run yet.
- The new `go-ci-diagnostics` artifact is not available until the workflow reaches the upload step. Exact failing test/race output remains pending.