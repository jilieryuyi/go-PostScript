# Increment 1632 — File EOF after final data

## Goal
Verify that an input file is implicitly closed when an operator consumes the final data and encounters EOF before completing its requested operation.

## Scope
- `readstring`: destination larger than the remaining source.
- `readhexstring`: destination larger than the decoded source.
- `readline`: final line without an EOL marker.
- File-form `token`: final token terminated by physical EOF.

## Implementation
- Add one table-driven regression to `vm/vm_test.go`.
- Reuse `vmCountingCloser`; do not add test files.

## Acceptance
- Each operator completes without surfacing EOF as an execution error.
- The file reports closed and the underlying closer is called exactly once.
- Existing immediate-EOF and deferred non-EOF error tests remain valid.
- Hosted CI is inspected and failures are fixed without halting later increments.

## Progress
- [x] Final-data EOF regression added.
- [ ] Hosted CI acceptance.
