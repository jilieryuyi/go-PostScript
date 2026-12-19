# Increment 1098 — Independent AST ownership for shared cycle-closure nodes

## Goal
Verify that cycle-closure nodes produced while expanding a shared cyclic BOS target are independently materialized for each sibling path, including their mutable Node fields and Children slices.

## Findings
- Existing TestParseBOSRepeatedCyclicSiblingReferencesExpandIndependently checks two sibling expansions and mutates a deep non-cycle leaf.
- Existing TestBOSSharedBranchesCloseCyclesWithoutLeakingTraversalState checks finite cycle closure for two branches.
- Existing depth/path tests cover cleanup and retry behavior after cycle/depth failures.
- Missing narrow assertion: mutate the actual empty cycle-closure Node in one sibling (including appending to its Children) and ensure the corresponding closure Node in the other sibling remains unchanged.

## Incremental checklist
- [x] Inspect existing cycle-sharing tests and identify the uncovered closure-node ownership boundary.
- [x] Archive this incremental plan before test changes.
- [ ] Add a focused regression adjacent to the existing repeated cyclic sibling test in parser/parser_test.go.
- [ ] Assert the two cycle-closure Nodes occupy distinct parent child slots and retain independent mutable fields/Children slices.
- [ ] Mutate one closure node's Kind/Token and append a child; verify the other closure remains an empty ArrayNode with unchanged token.
- [ ] Keep tests grouped in parser/parser_test.go; no new test file.
- [ ] Inspect CI and actual logs; do not claim test success without execution evidence.

## Validation state
- Increment 1097 test commit: 06aef645f9c6adc23244b9e64b92be3ccc16bc16.
- Go CI #3203 (run 50529061958) had no jobs at last inspection.
- Runner Diagnostic #2817 (run 50529061847) remained queued without logs.