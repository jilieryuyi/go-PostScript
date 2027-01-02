# Parser BOS metadata validation coverage — increment 122 — 2026-12-18

Branch: main
Baseline: increment 121 test commit `400cfab38917b442d0f8d7236d6415e80ba7ba81`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P122-01 | Audit BOS record metadata validation branches in `binaryObjectNode` | Completed | Cover null/mark, integer, real scale, name sentinel/length, boolean, string, array-reference length, and unsupported type |
| P122-02 | Add table-driven regression coverage | Completed | Assert concrete `*SyntaxError`, source position, and exact diagnostic for each case |
| P122-03 | Keep tests grouped in Parser module | Completed | Extend `parser/parser_test.go`; no additional test file |
| P122-04 | Run gofmt, focused Parser tests, full suite, and coverage gate | Pending | Record only actual command output; CI failure does not block next increment |

## Rationale

Increment 121 closed source-level delimiter diagnostics. The next narrow Parser coverage gap is the metadata-validation switch in BOS record materialization. These checks protect the decoder-to-AST boundary and should be covered together in the existing Parser test module rather than creating fragmented test files.

## Implementation

Added `TestBinaryObjectNodeRejectsInvalidMetadata` to `parser/parser_test.go`. The table exercises 14 malformed records across BOS types 0, 1, 2, 3, 4, 5, 6, 7, 9, and 10, including the distinct type-3/type-6 system-name sentinel rules. Every case checks error type, exact source position, and diagnostic message.

Implementation commit: `400cfab38917b442d0f8d7236d6415e80ba7ba81`.

## Verification boundary

No Go test, gofmt, race, vet, fuzz, or coverage command has been executed in this turn. Do not mark tests as passed or claim Parser/Lexer 100.0% coverage. The repository's coverage gate remains the acceptance command; inaccessible or broken CI must be recorded but must not block subsequent implementation increments.
