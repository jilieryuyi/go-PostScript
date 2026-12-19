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
- [ ] Add the nested-composite Lexer-to-Parser integration regression.
- [ ] Review the test diff and verify all expected byte offsets and columns.
- [ ] Inspect CI for the test commit; report exact workflow state without claiming unexecuted local tests.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan.
- [ ] Execute gofmt and focused/full tests when a Go execution runner is available; no pass may be claimed without output.
