# Restore explicit false caller-owned path entries — increment 103 — 2026-12-18

Branch: main
Baseline: c13993f25f86cb7d95e8240021f5ba83edccf196
Scope: Parser binary-array recursion path-map ownership.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P103-01 | Review path-mark ownership after increment 102 | Completed | Identify pre-existing false map-entry loss |
| P103-02 | Preserve prior value and key existence around recursive mark | Implemented, pending execution | Restore explicit false entries; delete only newly introduced keys |
| P103-03 | Add failure-path regression using caller-owned false mark | Implemented, pending execution | Failure preserves key and false value |
| P103-04 | Add successful traversal regression using same false-mark map | Implemented, pending execution | Success also preserves key and false value |
| P103-05 | Keep tests grouped in existing Parser module test file | Completed | Extend existing path-restoration test only |
| P103-06 | Execute gofmt, focused and full tests | Pending | Requires actual Go output |
| P103-07 | Archive plan, log, status and coverage record | Completed | Incremental artifacts committed to main |

## Finding

Increment 102 proved that a caller-owned true ancestor mark survives recursion. The path map is a Go map, however, and key presence is distinct from its boolean value. If the caller supplies an explicit index:false entry, the current recursion temporarily overwrites it with true and the existing deferred delete removes the caller's key. This violates exact caller-state restoration.

## Implementation

Capture both the previous boolean value and whether the key existed before setting the active mark. On return, restore the previous value when the key existed; otherwise delete the transient key. Cycle detection remains based on path[index], so false entries are not treated as active cycles.

The existing TestBinaryObjectNodeRestoresReferencePathAfterChildFailure is extended with failure and successful retry cases using the same map seeded with map[int]bool{0:false}. No new test file or top-level test function.

## Verification boundary

Changes are pending Go execution. Do not claim gofmt, focused/full tests, or coverage passed until actual output is available. Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
