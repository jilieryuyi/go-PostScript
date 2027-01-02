# Increment 1221 — CI concurrency queue recovery

Date: 2026-12-20
Branch: main
Base HEAD: 0e75330867b25229518ba6c83a6dbccb7298a664

## Goal
Prevent stale queued CI runs for the same branch from blocking validation of newer commits, then monitor whether GitHub allocates a runner for the latest main snapshot.

## Evidence
- Go CI #3324 (run 50554185673) remained pending with its only job queued and no steps.
- A later Go CI run for current main (run 50555000179, SHA 0e75330867b25229518ba6c83a6dbccb7298a664) was pending and had no jobs allocated yet.
- The workflow used one concurrency group per git ref but set cancel-in-progress to false. This preserves an obsolete queued run and serializes newer commits behind it, so a runner-starved old run can hold up current validation indefinitely.
- The workflow already scopes concurrency by ref; enabling cancel-in-progress replaces superseded runs on the same branch while preserving independent branch groups.

## Change
- Set `cancel-in-progress: true` for the existing per-ref Go CI concurrency group.
- Keep the existing test, formatting, coverage, race, fuzz, vet, and artifact steps unchanged.
- No test files or source files changed in this increment.

## Checklist
- [x] Inspect current main CI run and job allocation state.
- [x] Confirm old run has a queued job and newer run has no allocated jobs.
- [x] Identify per-ref concurrency with cancel-in-progress disabled as a queue-blocking configuration.
- [x] Enable replacement of superseded same-ref runs.
- [x] Archive the plan and update progress documents.
- [ ] Confirm GitHub cancels superseded queued runs and allocates a runner for the latest main run.
- [ ] Obtain current-main gofmt, full tests, 100.0% Lexer/Parser coverage, race, fuzz, and vet results.
- [ ] Fix any reproducible current-source failure.

## Decision
This is a CI scheduling correction, not evidence that the Go source passes. Runtime validation remains pending until the latest run obtains a runner and emits steps/logs.

## Next increment
Increment 1222: inspect the replacement run and use its first logs/coverage output to address current-main validation gaps; if runner allocation remains unavailable, continue code-level work without treating queue state as a source failure.
