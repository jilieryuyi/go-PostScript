# BOS reference-path rollback on nested failure — Increment 169

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P169-01 | Inspect existing reference-path and failure rollback coverage | Completed | Add a distinct test for preservation of caller-owned preexisting marks |
| P169-02 | Build nested array traversal ending in malformed atom payload | Completed | Root and child array marks are both active before the leaf validation fails |
| P169-03 | Verify traversal-owned marks are removed | Completed | Newly introduced child mark is absent after error |
| P169-04 | Verify caller-owned marks are restored exactly | Completed | Existing false mark and unrelated true mark remain unchanged |
| P169-05 | Keep test grouped in parser test module | Completed | Add to parser/parser_test.go only |
| P169-06 | Archive plan and development status | Pending | Commit both records to main |
| P169-07 | Execute Go formatting/tests/coverage | Pending | Requires Go-enabled execution; GitHub operations alone do not run Go commands |

## Regression detail

Added `TestBinaryObjectNodeFailureRestoresPreexistingReferencePathMarks`.
The object graph is a two-array chain ending in a malformed integer payload. The supplied path map deliberately contains `0:false` and `77:true`. On failure, the test requires:
- the original false entry at key 0 to remain present and false;
- the unrelated true entry at key 77 to remain present and true;
- the traversal-added key 1 to be removed;
- the map to contain exactly the two caller-owned entries.

This verifies deferred cleanup does not simply clear the map and does not leak active recursion marks after an error.

## Scope and verification

Test commit: 0007a66c69a0981ef20707f8c389e5e05d865ad7.
No production changes and no new test files. Go formatting, focused/full tests, race/vet and coverage are not executed; no pass or 100% coverage claim is made.
