# BOS repeated-root AST independence — Increment 163

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P163-01 | Audit repeated references across declared roots | Completed | Two root records may reference the same object-table range |
| P163-02 | Verify each root is independently materialized | Completed | Both roots contain the expected array and integer leaf |
| P163-03 | Verify mutable AST isolation | Completed | Mutating one root's leaf Token.Value does not affect the other root |
| P163-04 | Keep tests colocated | Completed | Reuse parser/parser_test.go; no new test file |
| P163-05 | Archive incremental plan and status | Pending | Commit plan and development status on main |
| P163-06 | Run Go formatting and validation | Pending | Execute gofmt, focused/full tests, race/vet and coverage in a Go-enabled environment |

## Findings

BOS roots are expanded independently by calling binaryObjectNode for each declared root. The active-path map is intended for cycle detection within one expansion, not for AST interning across roots. The new regression verifies the externally observable requirement: repeated references yield independently mutable AST branches.

## Regression coverage

Added `TestParseBOSRepeatedRootReferencesMaterializeIndependentTrees` to `parser/parser_test.go`:
- Two top-level Type 9 objects reference the same one-element object-table range.
- Both roots must materialize as one-child arrays with integer value 37.
- Mutating the first root's leaf value to 99 must leave the second root's value at 37.
- No additional test file and no production code changes.

## Verification

Test commit: 265f8888c19e0dd0db05790cde04cd567975a486.

The GitHub integration can commit and inspect files but did not execute Go commands. Formatting, focused/full tests, race/vet, and coverage remain pending. No CI success or 100% coverage is claimed.
