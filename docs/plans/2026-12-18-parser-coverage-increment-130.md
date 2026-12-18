# Parser BOS depth across nested ASCII composites — increment 130 — 2026-12-18

Branch: main
Test commit: `2ed4885e169408300811af5c8e3064a1b1be9cd4`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P130-01 | Audit existing BOS and ASCII composite depth tests | Completed | Existing tests covered BOS subsidiary-array depth and an empty BOS inside an ASCII array, but not a non-empty BOS reference graph at combined nested ASCII boundaries |
| P130-02 | Add one-level ASCII + BOS subsidiary-array boundary cases | Completed | Limit 2 rejects and reports the BOS token position; limit 3 accepts the BOS root/reference graph |
| P130-03 | Add two-level ASCII + BOS subsidiary-array boundary cases | Completed | Limit 3 rejects and reports the BOS token position; limit 4 accepts the complete nested AST |
| P130-04 | Assert successful materialization and exact depth error location | Completed | Successful cases contain referenced array integer 37; rejected cases return SyntaxError at BOS start |
| P130-05 | Keep tests grouped in Parser test module | Completed | Add one focused test to `parser/parser_test.go`; no new test file or production change |
| P130-06 | Run gofmt, focused tests, full suite, and Lexer / Parser coverage gate | Pending | No actual Go execution output available in this turn |

## Rationale

Existing tests separately cover nested ASCII composites, BOS subsidiary-array depth, and empty BOS tokens inside ASCII arrays. The missing cross-product was a non-empty BOS array-reference graph inside one or more ASCII composite levels. This increment verifies the combined depth budget at exact accept/reject boundaries and checks the diagnostic position.

## Implementation

Added `TestParseBinaryObjectSequenceDepthAcrossNestedASCIIComposites` with a BOS root array referencing a subsidiary array containing integer 37. The same graph is placed under one and two ASCII array levels:
- one ASCII level: max depth 2 rejects, 3 accepts;
- two ASCII levels: max depth 3 rejects, 4 accepts.

Rejected cases assert a `*SyntaxError` at the BOS token start. Accepted cases assert the nested referenced-array AST and integer payload.

No production code change; no new test file.

## Verification boundary

gofmt, focused Parser tests, `go test ./...`, race, fuzz, vet, and independent Lexer / Parser coverage profiles have not been executed in this turn. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
