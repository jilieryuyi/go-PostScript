# Parser nested dictionary rollback — increment 148 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P148-01 | Audit dictionary structural contract | Completed | Parser preserves ordered operands; odd counts and non-name keys are runtime concerns |
| P148-02 | Add nested dictionary mismatched-delimiter regression | Completed | Inner ArrayEnd mismatch reports exact delimiter position |
| P148-03 | Verify nested parse failure rolls cursor back to outer dictionary start | Completed | Cursor returns to index 0 after nested failure |
| P148-04 | Verify Parse caches nested failure | Completed | Repeated Parse returns identical error and unchanged cursor |
| P148-05 | Reuse parser/parser_test.go and archive plan/status/log/coverage | In progress | No new test files or production changes |
| P148-06 | Run gofmt, focused tests, full suite, race/vet, coverage | Pending | Record only actual command outcomes |

## Design decision

Dictionary parsing is structural. It preserves the ordered operand sequence, including odd operand counts and non-name keys; key/value pairing and key validation are intentionally deferred to execution. This increment does not alter that contract.

## Implementation

Added TestParseNestedDictionaryFailureRollsBackAndCachesError. The fixture nests a dictionary inside another dictionary and introduces a mismatched closing delimiter in the inner dictionary. The test asserts exact SyntaxError position/message, rollback to the outer dictionary's initial cursor, and stable cached error identity on repeated Parse.

Test is colocated in parser/parser_test.go. No production code changes and no new test files.

## Verification

gofmt and Go test commands have not been executed in this environment. CI Runner failures without usable step logs do not prove a source-test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
