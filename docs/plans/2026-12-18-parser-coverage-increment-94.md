# BOS top-level recursion path isolation — increment 94 — 2026-12-18

> Branch: `main`
> Baseline: `5490c84f1b9c96b7f7a314189903dbf147522c3e`
> Target: extend existing `TestParseBinaryObjectSequenceHandlesMutualAndSharedArrayReferences` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P94-01 | Inspect Parser BOS top-level loop and shared path map lifecycle | Completed | One path map is reused across top-level records; recursive calls defer path cleanup |
| P94-02 | Add a top-level self-cycle followed by a second top-level reference to the same record | Planned | Both top-level records refer to object-table index 0 |
| P94-03 | Assert second top-level reference expands the previously visited target, rather than treating it as an immediate cycle | Planned | Second root contains a nested cycle-closing child |
| P94-04 | Keep regression in existing Parser test function/file | Planned | No new test function or file |
| P94-05 | Run gofmt and focused Parser test | Pending | Requires actual Go command output |
| P94-06 | Run full suite and independent Lexer / Parser coverage | Pending | Requires actual test output and coverprofiles |
| P94-07 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both profiles report 100.0%; otherwise list uncovered statements |
| P94-08 | Archive plan, log, status and coverage evidence | Planned | All records committed on main |

## Implementation rationale

The Parser creates one recursion-path map per BOS token and reuses it for the sequence's top-level records. The recursive helper must remove every index it adds, including when a cycle closes. A regression with a self-referential first top-level record followed by a second top-level record that references the first record checks that top-level siblings do not inherit stale path state.

No production code change is planned unless the regression demonstrates a defect.
