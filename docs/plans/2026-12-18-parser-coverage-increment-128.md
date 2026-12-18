# Parser nested BOS failure rollback — increment 128 — 2026-12-18

Branch: main
Test commit: `2cf19d7b5b112f1f0ed2c7d5bdc5ce35c80e0a38`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P128-01 | Audit nested composite rollback coverage for BOS materialization errors | Completed | Existing rollback tests covered nested ASCII composites and illegal tokens, while binary object materialization failures were only asserted at the direct parseObject boundary |
| P128-02 | Add malformed BOS child case inside an ASCII array | Completed | Invalid BOS child payload causes parseComposite to fail and restore outer opening-token cursor and depth |
| P128-03 | Add malformed BOS child case inside an ASCII dictionary | Completed | Invalid BOS child payload causes parseDictionary to fail and restore outer opening-token cursor and depth |
| P128-04 | Keep tests grouped in Parser test module | Completed | Extend existing `TestNestedCompositeFailureRollsBackEveryEnclosingCursor` in `parser/parser_test.go`; no new test file or production change |
| P128-05 | Run gofmt, focused tests, full suite, and Lexer / Parser coverage gate | Pending | No actual Go execution output available in this turn |

## Rationale

BOS materialization has its own validation and cursor contract, and ASCII composite parsers have independent rollback / depth-restoration guarantees. Existing tests exercised each layer separately, but did not assert their composition: a malformed BOS nested inside an ASCII composite must roll back the enclosing array or dictionary as well.

## Implementation

Extended `TestNestedCompositeFailureRollsBackEveryEnclosingCursor` with:
- malformed BOS nested inside an array;
- malformed BOS nested inside a dictionary.

Each BOS has one declared integer record with a deliberately mismatched payload type. The existing shared assertions verify that parsing fails, the cursor returns to the outer opening token (zero), and composite depth returns to zero.

No production code change; no new test file.

## Verification boundary

gofmt, focused Parser tests, `go test ./...`, race, fuzz, vet, and independent Lexer / Parser coverage profiles have not been executed in this turn. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
