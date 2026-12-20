# Increment 1320 — Preserve CI runs during rapid development pushes

## Goal
Stop later pushes from cancelling the active Go CI run before it can produce test and coverage evidence.

## Findings
- Go CI #3472 failed on an earlier commit because parser/parser_test.go was not gofmt-clean and contained Parser test compile errors.
- Later commits superseded that source snapshot; current main must be validated independently.
- Go CI #3473–#3478 were cancelled after subsequent pushes, leaving no useful validation evidence.
- The workflow used `cancel-in-progress: true` for the main branch concurrency group.

## Changes
- Set `cancel-in-progress: false` in .github/workflows/ci.yml.
- Keep the existing single Go CI job and 100.0% Lexer/Parser statement-coverage gates unchanged.
- Record CI status and validation limitations in the root development plan, status, and log.

## Checklist
- [x] Inspect the latest main branch and recent Actions runs.
- [x] Identify cancellation policy as a contributor to repeated cancelled runs.
- [x] Update CI concurrency policy to retain runs.
- [x] Archive this increment and update root development records.
- [ ] Verify Go CI #3479 completes for the latest test-bearing commit.
- [ ] Verify the new workflow run completes and repair demonstrated failures.
- [ ] Resume coverage-driven Parser/Lexer tests from real coverage reports.

## Validation
Configuration/documentation-only change. No Go test, race, fuzz, vet, or coverage result is claimed. Go CI #3479 was queued with no steps/logs at the time of this change.
