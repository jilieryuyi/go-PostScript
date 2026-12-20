# Increment 1352 — VM execution-stack test/API audit

Date: 2026-12-20  
Branch: `main`

## Scope

Continue VM validation while canonical CI #3513 is waiting for a hosted runner. Inspect the VM execution-stack API and the consolidated VM tests, especially the regression area touched in Increment 1349.

## Findings

- CI #3513 (run 50587078538, source SHA `79cb02931297d5a954613daac3827827d317a59d`) remains `queued`; its sole `test` job is queued and has no steps, start time, or logs.
- The current `vm/execution.go` defines the execution-stack operations used by the relevant tests: `Len`, `Push`, `Pop`, `pushProcedureScope`, `hasMarker`, `removeNearestMarker`, and `removeThroughMarker`.
- The two invalid multi-value assignments to `stack.values[index]` fixed in Increment 1349 remain corrected. The current test assertions use single-value bindings.
- The execution-stack cleanup tests inspect cleared backing slots and retained outer markers after nested scope removal; the inspected implementation clears removed slots before truncating the slice.
- Operand-stack `At` calls in VM tests match the existing two-result method API; they are not the invalid slice-index pattern fixed previously.
- VM tests remain consolidated in `vm/vm_test.go`; no additional test file was introduced.

## Plan and completion

- [x] Recheck canonical CI #3513 run and latest job/step state.
- [x] Inspect current execution-stack API definitions.
- [x] Reinspect Increment 1349 regression assertions in vm/vm_test.go.
- [x] Check remaining test references to stack.At against the API shape.
- [x] Confirm VM test grouping remains unchanged.
- [x] Archive this incremental audit.
- [ ] Obtain actual current-source CI execution and logs.
- [ ] Fix any newly reproduced compile, behavioral, race, fuzz, coverage, or vet failures.
- [ ] Complete full test suite and required 100% Lexer/Parser statement coverage before marking validation complete.

## Decision

No new VM source or test change is justified by this static review. In particular, do not modify the source merely to create another CI run while the current source revision's run is still queued. Static inspection is not a substitute for executing tests.
