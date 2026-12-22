# Increment 2249 — Shared ReadWrite pushback write atomicity

## Goal
Fix the object package regressions where writes on a shared ReadWrite file destroy a queued pushback byte or discard deferred EOF state.

## Findings
- `File.Write` previously cleared both `canUnread` and `hasPending` before calling the writer.
- Invalid writer counts therefore discarded pushback despite the write being rejected.
- Positive partial writes to a shared endpoint reopened EOF but also lost the pushed-back byte, violating stream ordering.

## Implementation
- Invalidate `canUnread` when a non-empty write is attempted, but retain queued pushback until the writer count has been validated.
- For invalid counts, return the count error without changing EOF, pending error, or queued-byte state.
- For a valid write to a non-shared endpoint, discard wrapper pushback as before.
- For a positive shared write, reopen the EOF epoch and retain the pushed-back byte so it is read before newly appended data.
- Keep all regressions in `object/object_test.go`; no additional test file.

## Status
- [x] Production fix committed to `main`.
- [x] Existing negative-count and oversized-count regressions cover preservation of deferred EOF and pushback.
- [x] Existing partial-shared-write regression covers pushback ordering and EOF reopening.
- [ ] Focused object tests.
- [ ] Full `go test ./... -count=1 -v -timeout 10s`.
- Runtime verification is pending. The reported full-suite attempt separately failed to link the VM test package because the Windows disk was full. CI results are intentionally excluded.

## Commit
`dad9f1065dd43c018c84ad94eb37a64b0abe989c`
