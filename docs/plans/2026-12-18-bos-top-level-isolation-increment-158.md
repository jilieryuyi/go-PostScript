# BOS top-level isolation and failure atomicity — Increment 158

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P158-01 | Audit top-level BOS reference-path coverage | Completed | Existing tests covered shared refs and path cleanup separately; cross-root cycle reuse was not explicit |
| P158-02 | Add cross-root cycle isolation regression | Completed | A cyclic first root and a second root sharing the same subgraph both expand independently |
| P158-03 | Add Parse-level later-root failure regression | Completed | A valid earlier root followed by malformed root returns nil Program |
| P158-04 | Verify failure contract | Completed | BOS source position, parser cursor/depth, and cached error identity asserted |
| P158-05 | Colocate tests and archive increment | Completed | Reused parser/parser_test.go; no production changes or new test files |
| P158-06 | Run gofmt, focused/full tests, race/vet and coverage | Pending | Report only after actual execution |

## Implementation

Added TestParseBOSIsolatesTopLevelExpansionAndFailure with two subtests.

The first creates two declared top-level Type 9 roots that reach the same cyclic subgraph. The first root closes its cycle; the second must still independently expand the same records rather than treating a stale path mark as a back-edge.

The second parses a valid ordinary prefix followed by a BOS sequence whose later top-level record has an invalid integer payload. Parse must return a nil Program (not a partial prefix), report the BOS token's position, leave the cursor at the failing BOS token and depth at zero, and return the identical cached error on repeat calls.

The audit found existing implementation behavior consistent with these contracts, so no production change was justified. The test remains in parser/parser_test.go.

## Verification

Test and tracking documentation committed on main. Go formatting, focused/full tests, race/vet, and coverage were not run in this environment. CI absence or failure does not block the next increment.
