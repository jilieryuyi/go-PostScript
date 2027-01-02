# Increment 1028 — Form-feed comments inside composite objects

Date: 2026-12-20
Branch: `main`
Base: current main after Increment 1027 documentation commits

## Goal
Extend the Form Feed comment boundary regression from top-level roots into a nested Array, proving comments are skipped without changing composite structure, AST child order, or source spans.

## Scope
- Add one focused integration test to the existing `parser/parser_test.go`.
- Source shape: Array containing integer 1, a comment terminated by Form Feed, integer 2, then a following top-level integer 3.
- Assert exact Lexer token sequence and source positions, Parser Array child order/values, delimiter token preservation, and following root.
- No new test file. No production change unless the regression demonstrates a real defect.

## Checklist
- [x] Inspect existing Form Feed, comment, composite, and source-position coverage to avoid duplicate tests.
- [x] Archive this plan before implementation.
- [x] Add the nested-composite Lexer-to-Parser integration regression.
- [x] Review the test diff and verify expected byte offsets and columns for `[1% comment\\f2] 3`: Array `[0,1)`, integers `[1,2)` and `[12,13)`, closing bracket `[13,14)`, trailing integer `[15,16)`, EOF at offset 16.
- [x] Inspect CI for test commit `dbd3b99f217e77ad62278f6bd2f3ac9f18d8c16b`: Go CI #3094 (`50514022701`) is pending with zero jobs allocated; Runner Diagnostic #2708 (`50514022669`) is queued with one queued job (`Go validation on ubuntu-slim`) and no logs/steps. Combined status has no entries. No executable test output is available; no pass is claimed.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan.
- [ ] Execute gofmt and focused/full tests when a Go execution runner is available; no pass may be claimed without output.
