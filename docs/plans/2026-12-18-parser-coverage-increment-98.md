# Repeated end-boundary empty BOS references — increment 98 — 2026-12-18

> Branch: `main`
> Baseline: `f2c7171ed295bc3a54c705af1319da5895caf030`
> Target: extend existing `TestParseBinaryObjectSequenceReferenceGraphTraversal` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P98-01 | Review prior nested empty-boundary coverage | Completed | One nested zero-length reference at object-table end is covered |
| P98-02 | Add two distinct object records referencing the same empty end boundary | Implemented, pending execution | Both references materialize as empty array nodes |
| P98-03 | Verify the two materialized empty nodes are independent | Implemented, pending execution | Mutating one node's child slice does not affect the other |
| P98-04 | Keep regression in existing graph traversal test | Completed | No new test function or test file |
| P98-05 | Run gofmt, focused Parser test, full suite and coverprofiles | Pending | Requires actual Go command output |
| P98-06 | Measure Lexer and Parser statement coverage | Pending | Report measured values; 100.0% only with profile evidence |
| P98-07 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Rationale

Increment 97 covered one nested empty reference at the exact end of the object table. This increment checks repeated references to that same legal zero-length boundary from distinct object records. It also checks AST ownership: independently materialized empty arrays must not share mutable child-slice state.


## Implementation record

Extended existing `TestParseBinaryObjectSequenceReferenceGraphTraversal` with two distinct array records that both reference the same legal zero-length boundary at offset 4 (the object-table length). Both must materialize as empty arrays, and the following sibling integer 73 must remain intact. The test then appends a child to the first materialized node and verifies the second remains empty, proving independent AST slice ownership. No production changes, no new test function, no new test file.

## Verification boundary

Code is committed but not execution-verified. No local Go runtime output, gofmt result, test result, or coverprofile is available. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 98

- Go CI Run `50288478771` (#1612), Job `155112342884`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50288478629` (#1226), Job `155112341685`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. Regression remains execution-unverified; runner/infrastructure failure does not block further development. No test pass is claimed.
