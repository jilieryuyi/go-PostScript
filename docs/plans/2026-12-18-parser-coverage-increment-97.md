# Nested empty BOS reference at object-table end — increment 97 — 2026-12-18

> Branch: `main`
> Baseline: `c9c5ae077639f0a3070a398ed375e60800e90608`
> Target: extend existing `TestParseBinaryObjectSequenceReferenceGraphTraversal` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P97-01 | Review existing exact-end empty-reference and graph tests | Completed | Existing tests cover top-level empty/end references and graph traversal separately |
| P97-02 | Add a nested zero-length reference whose offset equals object-table length | Implemented, pending execution | Parent materializes empty child and valid following sibling |
| P97-03 | Assert empty child has no descendants and sibling payload is preserved | Implemented, pending execution | AST shape and scalar value assertions |
| P97-04 | Keep regression in existing graph traversal test | Completed | No new test file or test function |
| P97-05 | Run gofmt, focused Parser test, full suite and coverprofiles | Pending | Requires actual Go command output |
| P97-06 | Measure Lexer and Parser statement coverage | Pending | Publish actual percentages; do not claim 100% without profile evidence |
| P97-07 | Archive plan, log, status and coverage evidence | Completed | All documents updated on main |

## Rationale

The repository already tests empty references at the sequence boundary and cyclic/shared object graphs, but those concerns are largely exercised independently. This increment covers their composition: a nested array reference with zero length and an offset exactly equal to the object-table length, followed by a sibling scalar in its parent range. It checks that the legal empty boundary node neither consumes a record nor interferes with sibling materialization.


## Implementation record

Extended existing `TestParseBinaryObjectSequenceReferenceGraphTraversal` with a nested empty array reference whose offset equals `len(seq.Objects)` and whose length is zero. The parent also contains an integer sibling after that empty reference. Assertions verify the nested node is an empty ArrayNode and the sibling remains integer 73. No production changes, no new test function, no new test file.

## Verification boundary

Code is committed but not execution-verified. No local Go runtime output, gofmt result, test result, or coverprofile is available in this increment. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 97

- Go CI Run `50288226051` (#1611), Job `155111486061`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50288226007` (#1225), Job `155111485104`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. Regression remains execution-unverified; runner/infrastructure failure does not block further development. No test pass is claimed.
