# Increment 1029 — Form-feed comments in Dictionary and Procedure

Date: 2026-12-20
Branch: `main`
Base: `0e970122e4ed11b931812a8f6a4327b4761a699e`

## Goal
Complete the composite-comment regression matrix by checking Form Feed comment termination inside Dictionary and Procedure objects, complementing the Array regression from Increment 1028.

## Scope
- Add one table-driven test function in the existing `parser/parser_test.go`.
- Dictionary case: preserve key/value operands around a Form Feed-terminated comment.
- Procedure case: preserve executable procedure operands around the same comment boundary.
- In both cases assert token order and exact byte-oriented source spans, AST kind/children/value order, and a following top-level integer root.
- No new test file. No production change unless a concrete defect is exposed.

## Checklist
- [x] Inspect existing Dictionary/Procedure trivia tests and confirm they cover LF/CRLF but not Form Feed within operand streams.
- [x] Archive this plan before implementation.
- [ ] Add combined Dictionary/Procedure integration regression.
- [ ] Review exact expected token offsets and AST shape.
- [ ] Inspect CI and report pending/running/failing states without claiming unexecuted tests.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan.
- [ ] Run gofmt and focused/full tests when an execution runner is available; do not claim success without test output.
