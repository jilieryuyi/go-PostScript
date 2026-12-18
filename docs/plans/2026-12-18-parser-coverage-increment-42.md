# Parser BOS materialized source-span invariant — increment 42 — 2026-12-18

> Branch: main
> Scope: preserve the enclosing binary object sequence token's source span on every recursively materialized BOS array and atom node.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P42-01 | Audit BOS recursive materialization source-position propagation | Completed | binaryObjectNode passes the root token span through recursive references |
| P42-02 | Add nested array / atom source-span regression | Completed | Test covers outer array, nested array, and leaf atom |
| P42-03 | Verify executable attributes remain distinct | Completed | Outer executable array and inner literal array are asserted independently |
| P42-04 | Keep Parser tests consolidated | Completed | Reuse parser/parser_test.go |
| P42-05 | Run Parser tests and generate coverprofile | Pending | Requires a functioning Go runner or local Go execution |
| P42-06 | Archive plan and rolling records | Completed | Increment 42 recorded |

## Verification boundary

The regression test and plan are committed on main. Go tests and coverprofile have not run. The test protects a semantic invariant; it does not establish 100% Parser coverage. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.

## Next increment

Continue source-guided Parser coverage work, prioritizing uncovered branches identified by an actual coverprofile once a runner is available. Do not infer coverage from test count.
