# Parser BOS empty-reference boundary and fuzz seeds — increment 35 — 2026-12-18

> Branch: main
> Scope: lock down the legal empty reference interval at the end of a BOS object sequence and improve deterministic fuzz corpus reachability.
> Test organization: extend parser/parser_test.go; do not add a test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P35-01 | Audit BinaryArrayReference interval validation | Completed (static audit) | Offset equal to object count is legal only for zero length; greater offsets are rejected |
| P35-02 | Add direct acceptance test for empty end interval | Completed (test added) | Offset=len(Objects), Length=0 returns an empty ArrayNode |
| P35-03 | Add deterministic fuzz seed for ordinary child reference | Completed (seed added) | Fuzz seed selector 161 reaches Type 9 / child range / valid top-level count |
| P35-04 | Add deterministic fuzz seed for self-reference | Completed (seed added) | Fuzz seed selector 172 reaches Type 9 / self-cycle / valid top-level count |
| P35-05 | Add deterministic fuzz seed for empty end interval | Completed (seed added) | Fuzz seed selector 62 reaches Type 9 / empty end interval / valid top-level count |
| P35-06 | Keep tests in existing Parser module file | Completed | Reuse parser/parser_test.go |
| P35-07 | Run Parser tests and fuzz seeds; generate coverprofile | Pending | Requires an allocated Go Actions runner |
| P35-08 | Archive plan and rolling records | Completed | Increment 35 recorded |

## Rationale

BOS array references are half-open intervals. The exact end boundary (Offset == len(Objects), Length == 0) is a valid empty interval; an offset beyond the end remains invalid even with zero length. Existing tests emphasized invalid ranges but did not assert this valid endpoint. Three FuzzParserArbitraryTokenStreams seeds are added to make ordinary child traversal, self-cycle termination, and the empty end interval deterministically reachable during seed execution.

## Verification boundary

The test source and plan are committed and read back from GitHub. Go test/fuzz execution and coverprofile remain pending while Actions jobs fail before runner allocation. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


### Runner outcome

- Go CI #1422 (run 50254909268) failed before runner allocation. Jobs API reports runner_id=0 and steps=[]. No checkout, test, fuzz seed, or coverage command executed. P35-07 remains pending; this is an infrastructure allocation failure, not a source test result.
