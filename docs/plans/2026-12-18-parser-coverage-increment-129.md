# Parser successful nested BOS cursor commit — increment 129 — 2026-12-18

Branch: main
Test commit: `8be96ab95ab5055f16d9f3f8df38d82f24e7a8a3`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P129-01 | Audit successful BOS parsing inside ASCII composites | Completed | Existing success cursor tests covered direct composite atoms but not a BOS child followed by sibling content |
| P129-02 | Add successful nested BOS case inside an array followed by a sibling atom | Completed | Assert BOS child materializes integer 7, sibling is parsed, cursor commits past closing delimiter, EOF remains current, and depth returns to zero |
| P129-03 | Add successful nested BOS value inside a dictionary | Completed | Assert dictionary cursor commits past closing delimiter, BOS child materializes integer 7, EOF remains current, and depth returns to zero |
| P129-04 | Keep coverage grouped in Parser tests | Completed | Add one focused test to `parser/parser_test.go`; no new test file or production change |
| P129-05 | Run gofmt, focused tests, full suite, and Lexer / Parser coverage gate | Pending | No actual Go execution output available in this turn |

## Rationale

Increment 128 added malformed BOS rollback coverage for enclosing ASCII arrays and dictionaries. The complementary success path was not covered: successful BOS materialization must advance exactly one token, allow the enclosing parser to continue with siblings / closing delimiters, and leave the parser at the expected post-composite position.

## Implementation

Added `TestCompositeParsersCommitCursorAfterNestedBOS` with:
- an ASCII array containing a BOS child followed by a sibling integer;
- an ASCII dictionary containing a literal-name key and a BOS value.

Both cases verify the nested BOS AST contains the expected integer 7, the enclosing parse commits its cursor past the closing delimiter, EOF remains current, and composite depth is restored to zero.

No production code change; no new test file.

## Verification boundary

gofmt, focused Parser tests, `go test ./...`, race, fuzz, vet, and independent Lexer / Parser coverage profiles have not been executed in this turn. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
