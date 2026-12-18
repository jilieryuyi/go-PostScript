# BOS declared top-level root materialization — Increment 162

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P162-01 | Audit top-level count semantics | Completed | Only the declared number of roots is materialized; trailing object-table records may be unreachable |
| P162-02 | Cover ignored malformed trailing record | Completed | One declared valid root succeeds even when a later, undeclared record has an invalid payload |
| P162-03 | Cover exact object-table count | Completed | A count equal to the object-table length materializes every root in order |
| P162-04 | Keep tests colocated | Completed | Reuse parser/parser_test.go; no new test file |
| P162-05 | Archive incremental plan and status | Completed | Plan and project status updated on main |
| P162-06 | Run Go formatting and validation | Pending | Execute gofmt, focused/full tests, race/vet and coverage in a Go-enabled environment |

## Findings

The BOS top-level count is the number of root objects to materialize, not a requirement that every object-table record be independently validated as a root. Object records beyond that declared root prefix can remain unreachable (for example, records referenced by another object). The parser should therefore materialize only the declared roots and validate records as they are traversed.

## Regression coverage

Added `TestParseBOSUsesOnlyDeclaredTopLevelRoots` to the existing `parser/parser_test.go`:
- A single declared integer root succeeds even though the second, unreachable record has an invalid integer payload.
- A count equal to the object-table length materializes both integer roots in their original order.

## Verification

Test commit: 0c5cae7a8846231213beb1c2a26e91025526dd50.

The GitHub integration can commit and inspect files but did not execute Go commands. Formatting, focused/full tests, race/vet, and coverage remain pending. No CI success or 100% coverage is claimed.
