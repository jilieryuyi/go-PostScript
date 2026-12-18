# Parser binary-token cursor invariants — increment 126 — 2026-12-18

Branch: main
Implementation commit: `0cc4cc91945d3d9a70459c8b3fbb21d5accabe87`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P126-01 | Audit parser cursor assertions for binary-backed array tokens | Completed | BOS / homogeneous payload tests checked diagnostics but did not directly assert cursor stability on failure and exact single-token consumption on success |
| P126-02 | Cover malformed BOS and homogeneous payload cursor behavior | Completed | Nil BOS, invalid referenced BOS record, wrong homogeneous payload type, and invalid homogeneous element preserve cursor at index zero |
| P126-03 | Verify repeated malformed parseObject call is stable | Completed | Same error diagnostic is returned and cursor remains unchanged |
| P126-04 | Verify successful binary-backed parse consumes one token only | Completed | BOS and homogeneous arrays advance exactly once and leave EOF current |
| P126-05 | Keep tests grouped in parser module | Completed | Extend `parser/parser_test.go`; no new test file |
| P126-06 | Run gofmt, focused tests, full suite, and coverage gate | Pending | No local Go execution output available in this turn |

## Rationale

The parser's binary-backed token paths materialize arrays directly rather than using the composite parser's cursor rollback guard. Their error and success cursor contracts should be explicit: failures must not consume input, and successful materialization must consume exactly the one source token. The new tests exercise both BOS and homogeneous-number-array dispatch.

## Implementation

Added:
- `TestParseObjectBinaryPayloadFailuresPreserveCursor`: four malformed cases; checks error, unchanged cursor, and stable repeated diagnostic.
- `TestParseObjectBinaryPayloadSuccessConsumesExactlyOneToken`: BOS and homogeneous-number-array success cases; checks ArrayNode, one-token cursor advance, and EOF remains current.

No production code changes; no additional test file.

## Verification boundary

gofmt, focused Parser tests, `go test ./...`, race, fuzz, vet, and independent Lexer / Parser coverage profiles have not been executed in this turn. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
