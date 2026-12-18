# Parser homogeneous-number-array validation — increment 124 — 2026-12-18

Branch: main
Implementation commit: `f9c1c9331ad66eec1295df93f0f8c2583b9c450b`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P124-01 | Audit homogeneous-array dispatch and existing Parser tests | Completed | Existing tests cover valid integer/real elements and depth budget; malformed payload branch lacked direct assertions |
| P124-02 | Cover invalid homogeneous-array payload representations | Completed | Nil and wrong concrete slice type return the expected SyntaxError |
| P124-03 | Cover invalid homogeneous-array element types | Completed | String, boolean, and nil elements are rejected with exact message |
| P124-04 | Cover valid empty array and depth-limit guard | Completed | Empty []any materializes an empty ArrayNode; direct parseObject at limit rejects at token position |
| P124-05 | Keep tests grouped in Parser module | Completed | Extend `parser/parser_test.go`; no extra test file |
| P124-06 | Run gofmt, focused Parser tests, full suite, and coverage gate | Pending | No local Go execution result is available in this turn; CI output to be checked |

## Rationale

Parser dispatch has a dedicated `HomogeneousNumberArray` path. Existing tests cover valid integer/real decoding and sibling depth accounting, but did not directly assert malformed payload and element diagnostics, nor the empty-array boundary. This increment closes those caller-visible branches without duplicating lexer decoder tests.

## Implementation

Added:
- `TestParseHomogeneousNumberArrayRejectsMalformedPayloads`: nil payload, wrong slice type, and invalid string / boolean / nil elements. Checks nil Program, concrete `*SyntaxError`, exact token position, and exact diagnostic.
- `TestParseHomogeneousNumberArrayEmptyAndDepthBoundary`: verifies an empty `[]any` becomes an empty ArrayNode and the depth guard returns the expected positioned SyntaxError.

Implementation commit: `f9c1c9331ad66eec1295df93f0f8c2583b9c450b`.

## Verification boundary

No gofmt, focused Parser test, `go test ./...`, race, fuzz, vet, or coverage command has been executed in this turn. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted. CI failure or missing logs does not block subsequent implementation increments.
