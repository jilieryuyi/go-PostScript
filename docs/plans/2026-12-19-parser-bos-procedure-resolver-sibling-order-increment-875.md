# Increment 875 — BOS in Procedure preserves sibling order and resolver semantics

Date: 2026-12-19  
Branch: main  
Status: **Implementation complete; runtime validation pending**

## Goal
Verify source-level BOS embedded inside a PostScript Procedure composes correctly with ordinary ASCII operands before and after it, preserving Procedure structure, sibling order, and encoded system-name resolution semantics.

## Plan
- [x] Archive this plan before implementation.
- [x] Add one source-level test in parser/parser_test.go adjacent to existing BOS-in-Dictionary tests.
- [x] Construct a Procedure containing an ASCII literal-name prefix, a BOS array with Type 3 executable and Type 6 immediately-evaluated names, and ASCII operands after the BOS.
- [x] Assert ProcedureNode shape, child ordering, BOS child structure, and Type 3/Type 6 token/executable semantics.
- [x] Assert Resolver callbacks occur only for the BOS names and in encoded object order.
- [x] Assert the parser completes at EOF without cursor/depth leakage.
- [x] Keep tests grouped in parser/parser_test.go; add no new test file.
- [x] Update cumulative plan/status/log and inspect latest CI runner diagnostics.
- [x] Report runtime validation accurately; CI startup failure does not block progress.

## Acceptance
- The BOS remains a single array child within the Procedure.
- ASCII siblings remain ordered around the BOS child.
- Type 3 and Type 6 names retain their distinct AST semantics.
- Resolver callback order matches BOS materialization order.
- No unexecuted test or formatting command is reported as passing.
