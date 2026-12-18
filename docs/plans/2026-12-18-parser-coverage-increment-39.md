# Parser BOS lazy object-record validation — increment 39 — 2026-12-18

> Branch: main
> Scope: distinguish unreferenced object-table tail records from records materialized through top-level entries or array references.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P39-01 | Audit top-level count and recursive materialization flow | Completed (static audit) | parseObject materializes only declared roots; binaryObjectNode follows array references |
| P39-02 | Verify unreferenced unsupported tail record is not materialized | Completed (test added) | valid top-level atom parses despite unused Type 7 tail record |
| P39-03 | Verify referenced unsupported tail record is rejected | Completed (test added) | top-level array referencing Type 7 returns error and no partial Program |
| P39-04 | Verify top-level AST remains bounded by declared count | Completed (test added) | only declared root appears in AST |
| P39-05 | Keep tests consolidated | Completed | Reuse parser/parser_test.go |
| P39-06 | Run Parser tests and generate coverprofile | Pending | Requires an allocated Go Actions runner or local execution |
| P39-07 | Archive plan and rolling records | Completed | Increment 39 recorded |

## Rationale

A BOS object table can contain records outside the declared top-level range that are reachable through array references. Such records must be validated when materialized, but an unreferenced tail record must not leak into the top-level AST or cause eager validation. The new paired test locks down this reachability boundary for unsupported object type 7.

## Verification boundary

The test source and plan are committed and read back from GitHub. Go test execution and coverprofile remain pending until a runner executes the workflow. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


## Runner outcome

- Go CI #1426 (run 50255934093) failed before runner allocation. Jobs API reports runner_id=0 and steps=[]. No checkout or Go test command executed. P39-06 remains pending; this is an infrastructure allocation failure, not a source test result.
