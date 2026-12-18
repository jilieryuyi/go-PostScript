# BOS object metadata validation — increment 81 — 2026-12-18

> Branch: `main`
> Baseline: `7df6109dc19f58d666ed29f629b88e915079490f`
> Scope: direct validation of binary object record metadata in `binaryObjectNode`.
> Test organization: extend `parser/parser_test.go`; do not add a new test file.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P81-01 | Audit BOS object metadata checks for types 0–10 | Completed (static review) | Enumerate length/scale/sentinel checks |
| P81-02 | Add table-driven invalid metadata tests for null, mark, integer, real, names, boolean and string records | Implemented, pending execution | Each malformed record returns SyntaxError at the supplied source position |
| P81-03 | Keep all parser tests in the existing parser test file | Completed | No new test file |
| P81-04 | Run gofmt and focused parser tests | Pending | Actual Go command output required |
| P81-05 | Run full tests and generate Parser/Lexer coverprofiles | Pending | Actual Go command output and coverprofile required |
| P81-06 | Verify 100.0% Parser and Lexer statement coverage | Pending | `go tool cover -func` reports 100.0% for each package |
| P81-07 | Archive plan, log, and status | In progress | All three records committed on main |

## Implementation record

Static review found explicit metadata validation branches in `binaryObjectNode` that were not represented by a single focused table test: null/mark/integer/boolean zero-length metadata, real fixed-point scale upper bound, ordinary and encoded system-name metadata, and string byte-length consistency. Add only direct malformed-record cases; do not alter production behavior without a demonstrated defect.

## Verification boundary

The previous Go CI and runner diagnostic jobs repeatedly failed before exposing steps or logs. CI infrastructure failure is not treated as a source test failure, but neither is it accepted as test success. Execution and coverage remain pending until reproducible Go output is available.
