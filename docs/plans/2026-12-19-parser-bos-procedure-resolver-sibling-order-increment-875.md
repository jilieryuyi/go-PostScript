# Increment 875 — BOS in Procedure preserves sibling order and resolver semantics

Date: 2026-12-19  
Branch: main  
Status: **Plan archived; implementation in progress**

## Goal
Verify source-level BOS embedded inside a PostScript Procedure composes correctly with ordinary ASCII operands before and after it, preserving Procedure structure, sibling order, and encoded system-name resolution semantics.

## Plan
- [x] Archive this plan before implementation.
- [ ] Add one source-level test in parser/parser_test.go adjacent to existing BOS-in-Dictionary tests.
- [ ] Construct a Procedure containing an ASCII literal-name prefix, a BOS array with Type 3 executable and Type 6 immediately-evaluated names, and ASCII operands after the BOS.
- [ ] Assert ProcedureNode shape, child ordering, BOS child structure, and Type 3/Type 6 token/executable semantics.
- [ ] Assert Resolver callbacks occur only for the BOS names and in encoded object order.
- [ ] Assert the parser completes at EOF without cursor/depth leakage.
- [ ] Keep tests grouped in parser/parser_test.go; add no new test file.
- [ ] Update cumulative plan/status/log and inspect latest CI runner diagnostics.
- [ ] Report runtime validation accurately; CI startup failure does not block progress.

## Acceptance
- The BOS remains a single array child within the Procedure.
- ASCII siblings remain ordered around the BOS child.
- Type 3 and Type 6 names retain their distinct AST semantics.
- Resolver callback order matches BOS materialization order.
- No unexecuted test or formatting command is reported as passing.
