# Increment 1019 — Composite EOF diagnostics after trailing comments

Date: 2026-12-20
Branch: `main`
Base: `4c9c7ebc5c42d09aef0d5343f066f2d671e39600`

## Goal
Extend the existing composite EOF diagnostic matrix to cover trailing comments and mixed line endings, ensuring unterminated Array, Procedure, and Dictionary errors remain anchored at the true EOF position.

## Scope
- Extend the existing `TestParseNestedCompositeEOFDiagnostics` table in `parser/parser_test.go`.
- Cover CR, LF, and CRLF comment termination after open composite structures.
- Assert exact EOF byte offset, line, column, and expected closing-delimiter diagnostic.
- Keep tests grouped in the existing Parser test file; no new test file.
- No production changes unless a regression exposes a concrete defect.

## Checklist
- [x] Inspect latest `main`, existing nested composite EOF tests, and prior increment/CI status.
- [x] Archive this plan before implementation.
- [x] Add focused trailing-comment EOF cases to the existing table.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [x] Inspect CI: CI for test commit `46682fd3b14a2e267117d14e3d945a61fb610b33`: Go CI #3084 (`50512398778`) is pending with zero jobs allocated; Runner Diagnostic #2698 (`50512398777`) is queued with one queued job and no logs/steps. Combined status has no entries. No executable test output is available; no pass is claimed.
- [x] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan with implementation outcome.

## Guardrails
- Preserve current grammar and error wording.
- Error positions must equal the Lexer EOF position (including CRLF as one line break).
- Avoid duplicate tests already covered by the existing matrix.

Test commit: `46682fd3b14a2e267117d14e3d945a61fb610b33`.
- [ ] Executable validation pending; no test pass is claimed.
