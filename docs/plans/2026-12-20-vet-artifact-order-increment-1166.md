# Increment 1166 — Upload Vet diagnostics after execution

- Branch: `main`
- Baseline HEAD: `ba13a5bceba6ef59f69803117474f6653b6ea422`

## Findings
- [x] Rechecked latest Actions runs; Go CI remains pending with zero jobs and Runner Diagnostic remains queued.
- [x] Audited Increment 1165 workflow ordering and found a concrete artifact-order defect: `go-ci-diagnostics` upload occurs before the `go vet` step, so `vet.log` cannot be included by that upload.

## Tasks
- [ ] Move the existing diagnostics upload step after `go vet`, preserving `if: always()`.
- [ ] Keep all current log paths, commands, and exit-code handling unchanged.
- [ ] Re-read the resulting workflow to verify Vet runs before artifact upload.
- [ ] Record the correction in plan/status/log/recovery docs.
- [ ] Inspect the new Actions run; runtime validation remains pending runner allocation.

## Validation
- Artifact upload must execute after all logged commands, including `go vet`.
- Fuzz and Vet exit codes must still propagate.
- Keep both 100.0% Lexer/Parser coverage gates unchanged.
- Keep module tests consolidated.
- Do not claim tests/coverage pass without actual runner output.
