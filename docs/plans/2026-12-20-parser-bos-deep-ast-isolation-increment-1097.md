# Increment 1097 — Deep AST isolation for shared BOS descendants

## Goal
Strengthen the shared-DAG AST independence contract at a deeper descendant level, beyond existing immediate-child/token-value mutation checks.

## Findings
- Existing TestParseBOSRepeatedRootReferencesMaterializeIndependentTrees checks independent repeated roots and mutates a direct leaf token value.
- Existing TestParseBOSSharedSiblingReferencesExpandIndependently checks sibling shared references and mutates a direct child token value.
- Existing tests cover broad shared DAG, cycle, resolver order, and snapshot isolation behavior.
- Missing focused assertion: two branches share a nested object graph; mutating a deep descendant's Children backing slice and leaf in one materialized branch must not affect the corresponding descendant in the other branch.
- This is an AST materialization ownership test; no claim is made about mutating AST while Parse is still running (the Program is not published until Parse returns).

## Incremental checklist
- [x] Reinspect shared-reference and AST mutation tests to avoid duplicating existing immediate-child coverage.
- [x] Archive this incremental plan before test changes.
- [x] Add one grouped regression in parser/parser_test.go using two sibling paths to a shared nested BOS object range.
- [x] Assert deep child slices have independent backing storage; mutate one branch's nested leaf and append to its child slice; verify the other branch remains unchanged.
- [ ] Keep tests in parser/parser_test.go; no production change unless the test reveals shared mutable storage.
- [ ] Inspect CI status and actual logs; do not claim test pass without execution evidence.
- CI discovery after test push is pending.

## Validation state
- Previous test commit: fd7a28ee218f424831ef963a13261ac7346f80e9.
- Test commit: `06aef645f9c6adc23244b9e64b92be3ccc16bc16`.
- Go CI #3202 (run 50528848939) had no jobs at last inspection.
- Runner Diagnostic #2816 (run 50528849006) remained queued without logs.