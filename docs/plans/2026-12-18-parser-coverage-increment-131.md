# Homogeneous array depth and mixed binary siblings — increment 131 — 2026-12-18

Branch: main
Test commit: `bd0800a3989627e9faa5784a17ff6b0df8276ab2`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P131-01 | Compare homogeneous-array depth guard with ASCII composite nesting | Completed | Confirmed HNA consumes one level: under one ASCII level, limit 1 rejects / 2 accepts; under two levels, limit 2 rejects / 3 accepts |
| P131-02 | Assert successful HNA AST values and depth restoration | Completed | Integer 23 and real 2.5 materialize correctly; Parser depth returns to zero |
| P131-03 | Assert over-limit error location and rollback | Completed | Rejection reports the HNA token start; enclosing Parse failure restores depth to zero |
| P131-04 | Cover interleaved HNA / BOS / HNA siblings | Completed | Three children materialize in source order and final cursor reaches EOF with depth zero |
| P131-05 | Keep tests grouped in Parser module | Completed | Added two focused tests to `parser/parser_test.go`; no new test file or production change |
| P131-06 | Run gofmt, focused tests, full suite, and independent coverage gate | Pending | No actual Go execution output available |

## Findings

The current Parser gives homogeneous arrays one composite level: the token is rejected when the enclosing `p.depth` is already at `maxDepth`. BOS additionally accounts for its sequence wrapper and referenced array records through the `p.depth+2` starting depth passed to `binaryObjectNode`. The different accounting is structural, not automatically a defect; this increment tests the homogeneous-array boundary independently and verifies mixed sibling cursor behavior.

## Verification boundary

gofmt, focused Parser tests, `go test ./...`, race, fuzz, vet, and independent Lexer / Parser coverage profiles have not been executed in this turn. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
