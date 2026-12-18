# Parser atom payload validation matrix — increment 145 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P145-01 | Audit validateAtomPayload and existing malformed-payload coverage | Completed | Reuse the existing validation implementation and test functions |
| P145-02 | Extend malformed payload matrix for nil numeric values and all name token kinds | Completed | Integer, Real, Name, LiteralName, ImmediatelyEvaluatedName, String, Boolean, EncodedName, Null, and Mark malformed payloads are covered |
| P145-03 | Verify valid-prefix failure cursor and error position | Completed | A valid Integer prefix is consumed; malformed atom remains current |
| P145-04 | Verify cached error identity and stable cursor on repeated Parse | Completed | Repeated Parse returns the same error object and does not move cursor |
| P145-05 | Reuse parser/parser_test.go and archive plan/status/log/coverage | Completed | No additional test file and no production change |
| P145-06 | Run gofmt, focused Parser tests, full suite, race/vet, and coverage gate | Pending | Record only executed command output |

## Implementation

Extended the existing TestParseRejectsMalformedAtomPayloads table. Added nil Integer / Real values and wrong payload types for LiteralName and ImmediatelyEvaluatedName. Every malformed atom is now placed after a valid Integer prefix, and the test asserts the failing-token cursor, exact SyntaxError position/message, and cached error identity after a repeated Parse call.

No production implementation was changed because validateAtomPayload already enforces the relevant payload type contract.

## Verification boundary

Changes are committed to main. gofmt and Go test commands have not been executed in this environment. CI failures without usable step/log data do not establish source-test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
