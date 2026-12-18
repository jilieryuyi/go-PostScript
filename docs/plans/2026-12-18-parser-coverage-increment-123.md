# Parser BOS boundary metadata acceptance — increment 123 — 2026-12-18

Branch: main
Baseline test commit: `7cab233927b522a8376ca461753568faf70f722c`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P123-01 | Audit existing BOS tests after increment 122 | Completed | Confirm invalid metadata is covered; identify valid boundary acceptance gaps |
| P123-02 | Cover maximum legal real scale and system-name sentinel acceptance | Completed | Type 2 scale 31; Type 3 / Type 6 sentinel with resolved strings and encoded references |
| P123-03 | Assert materialized token kinds, source positions, and execution semantics | Completed | Verify encoded Type 3 literal/executable bit and Type 6 attribute behavior |
| P123-04 | Keep coverage in existing Parser module test file | Completed | Extend `parser/parser_test.go`, no new test file |
| P123-05 | Run focused tests, full suite, and coverage gate | Pending | No Go runtime execution available in this workflow; do not claim pass |

## Rationale

Increment 122 added malformed BOS metadata rejection cases. The complementary risk is over-rejection at valid boundary values. Existing dispatch tests cover ordinary records, but they do not explicitly protect the maximum accepted real scale (31) or the 0xffff name-table sentinel with resolved strings and encoded references for both name object types.

## Implementation

Added `TestBinaryObjectNodeAcceptsBoundaryMetadata` with six cases:
- Type 2 real at the maximum accepted scale (31).
- Type 3 resolved string with the 0xffff sentinel.
- Type 6 resolved string with the 0xffff sentinel.
- Type 3 encoded literal and executable system names.
- Type 6 encoded system name, whose own executable bit is ignored.

Assertions cover materialized token kinds, source positions, and execution flags.

Implementation commit: `7cab233927b522a8376ca461753568faf70f722c`.

## Verification boundary

No gofmt, focused Parser test, `go test ./...`, race, fuzz, vet, or coverage command has been executed in this turn. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted. CI failures with unavailable runner logs do not block the next increment.
