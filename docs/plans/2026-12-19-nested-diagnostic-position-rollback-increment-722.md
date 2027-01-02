# Increment 722 — nested diagnostic position and rollback independence

Date: 2026-12-19
Branch: main
Status: Implemented and archived; execution validation pending

## Audit findings
Existing tests assert mismatched closer positions at top level and assert nested rollback independently, but the combined invariant was not explicitly covered: an error inside a nested composite must report the offending token's source position while the cursor rolls back to the outer opener, including a non-zero entry cursor.

## Work
- [x] Add table-driven cases for Array, Procedure, and Dictionary outer composites.
- [x] Exercise illegal-token and mismatched-closer failures inside a nested Array.
- [x] Give prefix, outer opener, inner opener, and failure token distinct source positions.
- [x] Assert SyntaxError.Position identifies the offending token, while Cursor rolls back to the non-zero outer opener.
- [x] Assert no partial Node and depth restoration to zero.
- [x] Keep tests in parser/parser_test.go; no production code or new test file.
- [x] Update incremental plans, status, and log.
- [ ] gofmt, focused test, package/full tests, race, and vet not executed; no pass claimed.

## Constraints
Continue on main. Error location and parser recovery cursor are separate contracts; do not change production behavior unless tests reveal a defect.
