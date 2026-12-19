# Increment 1026 — Consecutive malformed composite recovery

Date: 2026-12-20
Branch: `main`
Base: `351584238eab46d03290fe412f375d1d6b5eb8a4`

## Goal
Exercise consecutive malformed top-level composites without an intervening successful parse, ensuring each caller-directed skip isolates the next failure and later valid roots remain parseable.

## Scope
- Extend the existing `TestRepeatedCompositeFailuresDoNotContaminateLaterParsing` in `parser/parser_test.go`.
- Arrange malformed Dictionary, Array, and Procedure roots consecutively after a valid prefix.
- Retry each failure, assert its diagnostic and rollback state, then explicitly skip to the next root.
- Parse valid Procedure and Dictionary roots after the malformed run.
- Keep all cases in the existing parser test file; change production code only if a real defect appears.

## Checklist
- [x] Inspect current recovery sequence and confirm the existing helper already checks retry stability.
- [x] Archive the incremental plan before implementation.
- [ ] Add consecutive malformed composites with distinct mismatched closers.
- [ ] Run gofmt and focused/full tests where execution is available; do not claim unexecuted checks.
- [ ] Inspect CI for the test commit and record exact workflow/job state.
- [ ] Update development plan, status, and this plan.
