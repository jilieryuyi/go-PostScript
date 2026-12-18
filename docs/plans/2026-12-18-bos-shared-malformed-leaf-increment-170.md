# Shared malformed BOS leaf through distinct parent paths — Increment 170

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P170-01 | Review existing shared-reference and malformed-payload tests | Completed | Cover the missing combination: distinct parents, same malformed leaf |
| P170-02 | Construct two independent array roots referencing one shared invalid integer record | Completed | Both roots reach object index 2 |
| P170-03 | Compare failure results across paths | Completed | Both traversals report identical malformed integer payload errors |
| P170-04 | Verify per-traversal cleanup | Completed | Both independently supplied path maps are empty after failure |
| P170-05 | Keep regression in parser module test file | Completed | parser/parser_test.go only |
| P170-06 | Archive plan and status | Pending | Commit plan and development log |
| P170-07 | Run Go formatting, tests and coverage | Pending | No Go runtime execution available through GitHub file operations |

## Regression detail

Added `TestBinaryObjectNodeSharedMalformedLeafProducesStableErrors`.
Two different array roots each reference the same malformed integer record. Each traversal is executed with its own path map. The test checks that:
- both traversals fail with the malformed integer payload diagnostic;
- both error strings are identical;
- each traversal unwinds all path marks it introduced.

This complements the previous failure rollback test by covering repeated access to a shared invalid record through separate parents.

No production code changes and no new test files.

## Verification

Test commit: f47e6682082946d94e5e2488265d0aaed3cf0ff6.
gofmt, focused/full Go tests, race/vet and coverage remain unexecuted; no success or 100% coverage claim is made.
