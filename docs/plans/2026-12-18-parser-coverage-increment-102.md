# Preserve caller-owned binary reference path marks — increment 102 — 2026-12-18

> Branch: `main`
> Baseline: `9a868b4afefd4f5fb290ec5f156cac814bc03025`
> Target: extend existing `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P102-01 | Review reference-path ownership and existing failure/retry coverage | Completed | Identify missing caller-prepopulated path-map case |
| P102-02 | Seed a caller-owned ancestor mark and expand a sibling cycle against it | Implemented, pending execution | Cycle closes without claiming ownership of the seeded mark |
| P102-03 | Force a later sibling failure and verify transient marks are removed only | Implemented, pending execution | Path map retains exactly the caller-owned ancestor mark |
| P102-04 | Repair the malformed sibling and retry with the same map | Implemented, pending execution | Retry succeeds, cycle closes, sibling value is preserved |
| P102-05 | Reuse the existing Parser test function and file | Completed | No new test file or top-level test function |
| P102-06 | Execute focused/full tests and independent coverage | Pending | Requires actual Go command output and coverprofiles |
| P102-07 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Rationale

Increment 101 verified that recursive path marks are cleaned after a later sibling fails and that retrying with an empty caller-owned map works. It did not verify ownership boundaries when the caller supplies a map that already contains an active ancestor. The recursive materializer must remove only marks added by its own stack frames; deleting a pre-existing mark can corrupt an enclosing traversal, while retaining transient marks can poison later retries.

## Implementation record

Extended `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure`. The test seeds index 0 as a caller-owned ancestor, expands index 1 through a child that references index 0, then encounters a malformed later sibling. It asserts that failure cleanup leaves exactly the original index-0 mark. After repairing the sibling to integer 17, it retries with the same map and verifies finite cycle closure, the integer sibling, and preservation of the caller-owned mark. No production code changes, no new test file, and no new top-level test function.

## Verification boundary

The test change is committed but execution-unverified until Go test output is available. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted. CI infrastructure failures do not block subsequent increments; no test pass is claimed.
