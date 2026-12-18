# Parser BOS sibling-cycle expansion — increment 93 — 2026-12-18

> Branch: `main`
> Baseline: `da20d6c8fa23d69fb5cf846cb46f3e008246db46`
> Target: extend existing `TestBinaryObjectNodeSharedAndCyclicReferences` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P93-01 | Review existing shared-DAG and cycle regression coverage | Completed | Existing fixture tests shared nested roots and a direct self-cycle |
| P93-02 | Add a combined shared-sibling plus self-cycle fixture to the existing test | Implemented, pending execution | Root references the same cyclic child record twice |
| P93-03 | Assert both sibling expansions independently contain a finite cycle-closing leaf | Implemented, pending execution | Each sibling has one nested array child and that child has one empty cycle-closing array |
| P93-04 | Ensure test remains in existing Parser test function/file | Completed | No new test function or file |
| P93-05 | Run gofmt, focused Parser test, full suite | Pending | Requires actual Go command output |
| P93-06 | Generate Lexer and Parser coverage profiles | Pending | Requires actual profile artifacts |
| P93-07 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both report 100.0%; otherwise list exact uncovered statements |
| P93-08 | Archive plan, log, status and coverage evidence | Completed | All records committed to main |

## Implementation rationale

The recursive expansion uses a path-local visited-index set. A cycle-closing record should be emitted as a finite leaf, but its path marker must be removed on return so that a sibling reference to the same record is expanded independently rather than mistaken for a cycle.

The combined fixture is deliberately different from a simple shared DAG and a simple cycle: the root references the same self-cyclic array twice. This exercises the interaction between sibling expansion and cycle-path cleanup without changing production code.

## Verification boundary

The regression is committed but not execution-verified until Go command output is available. No coverage profile is claimed for this increment. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 93

- Go CI Run `50287185913` (#1607), Job `155107962973`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50287185862` (#1221), Job `155107961978`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. Regression remains execution-unverified; runner/infrastructure failure does not block the next increment. No test pass is claimed.
