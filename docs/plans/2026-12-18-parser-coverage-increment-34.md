# Parser BOS metadata boundary matrix — increment 34 — 2026-12-18

> Branch: main
> Scope: boundary acceptance for fixed-point real metadata and explicit rejection of reserved BOS object types.
> Test organization: extend the existing parser/parser_test.go; do not add a test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P34-01 | Audit BOS object type dispatch and real scale validation | Completed (static audit) | Real scale limit is 31; unknown types use the unsupported-type diagnostic |
| P34-02 | Assert maximum valid real scale metadata (31) is accepted | Completed (test added) | Type 2, Length 31 materializes a Real atom |
| P34-03 | Assert reserved object type 7 is rejected | Completed (existing case retained and named) | Parse rejects unsupported type 7 |
| P34-04 | Assert reserved object type 8 is rejected | Completed (test added) | Parse rejects unsupported type 8 |
| P34-05 | Keep tests grouped in Parser module | Completed | Reuse parser/parser_test.go |
| P34-06 | Run Parser tests and generate coverprofile | Pending | Requires an allocated Go Actions runner |
| P34-07 | Archive incremental plan and status | Completed | Increment 34 recorded |

## Rationale

The parser validates Type 2 fixed-point scale metadata with an upper bound of 31. Existing tests covered rejection at 32 but did not assert acceptance at the exact upper boundary. The unsupported-type test covered Type 7 only; Type 8 is also reserved and now receives an explicit regression case. Production code is unchanged.

## Verification boundary

The source/test change and documentation are committed and read back from GitHub. Go tests and coverprofile remain pending while Actions jobs fail before runner allocation. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


### Runner result

- Go CI #1421 (run 50254562537) completed as failure before runner allocation: Jobs API reports runner_id=0 and steps=[]. No checkout, Go test, or coverage command ran. P34-06 remains pending; this is an infrastructure allocation failure, not a source test failure.
