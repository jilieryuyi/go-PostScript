# Repeated cyclic BOS sibling references — Increment 165

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P165-01 | Review existing BOS graph traversal and cycle-path tests | Completed | Identify same cyclic target referenced repeatedly within one parent as a focused path-local case |
| P165-02 | Add repeated cyclic sibling regression | Completed | Both sibling references independently expand the same cyclic array and close only their own back-edge |
| P165-03 | Verify independent AST storage | Completed | Mutating one sibling's leaf does not affect the other sibling |
| P165-04 | Keep tests colocated | Completed | Add test to parser/parser_test.go; no new test file |
| P165-05 | Archive incremental plan and status | Pending | Commit plan and update DEVELOPMENT_STATUS |
| P165-06 | Run Go formatting and validation | Pending | Execute gofmt, focused/full tests, race/vet and coverage in a Go-enabled environment |

## Regression coverage

Added `TestParseBOSRepeatedCyclicSiblingReferencesExpandIndependently`:
- One parent array contains two distinct array records, both referencing the same cyclic array object.
- The cyclic array references itself and also contains an integer leaf.
- Each sibling must materialize a separate cycle-closing empty array followed by integer 53.
- AST child storage must be independent; changing the first sibling's integer leaf must not affect the second.

## Scope

No production code changes and no new test files. Existing cycle detection remains path-local; this increment adds a precise regression for repeated cyclic references among siblings in a single parent.

## Verification

Test commit: dcaf1f67c62a720180c41d16cebcec4b51bae73f.

The GitHub integration can commit and inspect repository contents but did not execute Go commands. Formatting, focused/full tests, race/vet, and coverage remain pending. No CI success or 100% coverage is claimed.
