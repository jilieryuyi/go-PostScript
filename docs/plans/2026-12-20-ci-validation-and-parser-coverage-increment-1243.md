# Increment 1243 — CI validation and Parser coverage closure

Date: 2026-12-20
Branch: `main`

## Baseline
- Current source HEAD remains `67f6f18fb4324412969d0b7980cd2efc54d6ff90`; the newer `a167e40` HEAD contains documentation-only updates.
- Latest relevant CI is #3365, run ID `50559809481`, targeting source commit `67f6f18`. It remains queued with its single `test` job queued; no test or coverage result is available.
- Earlier #3364 and preceding runs were cancelled by later source pushes. The workflow uses `concurrency.cancel-in-progress: true`, so avoid additional source pushes until #3365 completes to prevent cancelling the validation run.
- The Lexer already has focused tests for `advanceOpaque` splitting CRLF across one-byte segments and binary payload CR/LF boundaries. These are consolidated in `lexer/lexer_test.go`.

## Tasks
- [x] Archive this incremental plan before further source changes.
- [x] Confirm the latest CI run is queued against the current source commit and identify workflow cancellation behavior.
- [x] Confirm Parser and Lexer regression tests remain consolidated in their existing module test files.
- [ ] Wait for CI #3365 to start/finish; inspect test, coverage, race, fuzz, and vet outputs from the matching run.
- [ ] If #3365 fails, isolate failures by exact stack trace and fix source/tests in one grouped source commit, then allow its CI run to complete before another source push.
- [ ] Audit remaining Parser statement coverage and add focused cases to `parser/parser_test.go` without creating extra test files.
- [ ] Reach and verify 100.0% Lexer and Parser statement coverage.
- [ ] Keep `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` synchronized with verified outcomes.

## Status
No source change is made in this increment while CI #3365 is queued. This avoids triggering the workflow's cancel-in-progress behavior and losing the only current validation run. Coverage and CI success remain unverified.
