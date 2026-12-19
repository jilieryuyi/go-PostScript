# Increment 1030 — Mixed nested composite parsing across Form Feed comments

Date: 2026-12-20
Branch: `main`
Base: `8c96f0057e994cd59c6e68dc6e9c9ce5d5be7b6b`

## Goal
Extend the Form Feed comment regression from individual composite types to a mixed nested structure. Exercise Array → Dictionary → Procedure nesting with the comment boundary inside the deepest Procedure.

## Scope
- Add one focused integration test to `parser/parser_test.go`; do not add a test file.
- Source shape: Array containing a Dictionary whose value is a Procedure; the Procedure has integer operands separated by a Form Feed-terminated comment; a top-level integer follows the Array.
- Assert exact Lexer token sequence/text and source spans, recursive AST kinds and child order, literal/executable flags, operand values, and trailing root.
- No production change unless a reproducible defect is found.

## Checklist
- [x] Inspect existing mixed-composite, Form Feed, and source-position coverage to avoid duplicating existing cases.
- [x] Archive this plan before implementation.
- [ ] Add nested Array → Dictionary → Procedure integration regression.
- [ ] Review token spellings, offsets, columns, and recursive AST assertions.
- [ ] Inspect CI for the test commit; report exact states and do not claim tests passed without logs.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan.
- [ ] Run gofmt and focused/full tests when an execution runner is available.
