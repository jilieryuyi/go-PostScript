# Parser BOS construction-time snapshot isolation — increment 127 — 2026-12-18

Branch: main
Test commit: `cbd3bb828426522ca27069e7ee927b6365c28e7c`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P127-01 | Audit construction-time snapshot coverage for nested BOS references | Completed | Existing tests covered scalar token copying and shared BOS identity, but did not mutate the caller-owned BOS header and object-table backing after New and before Parse |
| P127-02 | Add BOS header and object-table mutation regression test | Completed | Mutate all BOS header fields plus both object records after New; parser still materializes original referenced integer |
| P127-03 | Assert AST root retains detached construction-time BOS snapshot | Completed | Root token contains a non-caller BOS pointer, original metadata, reference record, and integer record |
| P127-04 | Keep test colocated in Parser test module | Completed | Added one focused test to `parser/parser_test.go`; no new test file and no production changes |
| P127-05 | Run gofmt, focused tests, full suite, and Lexer / Parser coverage gate | Pending | No actual Go execution output available in this turn |

## Rationale

The Parser promises a stable token snapshot after construction. Existing tests cover basic token copying and several clone graph identity cases, but they did not prove that a caller cannot mutate a BOS sequence header or the original object-table backing between `New` and `Parse`. This gap matters because BOS array references and materialization metadata are consumed later during parsing.

## Implementation

Added `TestNewDetachesBinarySequenceObjectGraphBeforeParse`:
- Build a BOS sequence whose top-level array references a later integer record.
- Construct the Parser, then mutate the caller-owned sequence header and replace both original object-table records.
- Parse and assert the nested array still contains the construction-time integer 17.
- Assert the AST root token retains a detached BOS pointer and the original header / object-table contents.

No production code change; no new test file.

## Verification boundary

gofmt, focused Parser tests, `go test ./...`, race, fuzz, vet, and independent Lexer / Parser coverage profiles have not been executed in this turn. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
