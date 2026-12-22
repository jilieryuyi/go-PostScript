# Increment 2146 — Shared File Flush stable EOF state

Date: 2026-12-22
Target: `main`

## Scope
Resolve the three reported shared ReadWrite File Flush regressions without changing unrelated File lifecycle behavior. Keep all regressions in the existing `object/object_test.go`.

## Findings
- A successful input Flush drains the endpoint through EOF and clears wrapper pushback, but previously set `pendingErr=nil`. The existing regression tests require an explicit terminal `io.EOF` result to remain pending until the next Read.
- A data-bearing deferred EOF is different: its last byte may still be eligible for UnreadByte, and BytesAvailable must continue to report wrapper pushback or the known deferred state.
- The reported duplicate `recoveredOperatorPanic` declaration is already absent from current `main`; Increment 2145 removed the duplicate classification and consolidated the result.

## Implementation
- [x] Preserve `pendingErr=io.EOF` after successful input Flush.
- [x] Distinguish completed Flush EOF from data-bearing deferred EOF in `BytesAvailable()` using the cleared unread/pushback state.
- [x] Keep retry behavior: a shared writer Flush that publishes bytes invalidates stale EOF before input draining.
- [x] Reuse existing shared Flush tests in `object/object_test.go`; no new test file.
- [ ] Run focused File tests and `go test ./... -count=1 -v -timeout 10s` in a synchronized local Go environment.
- [x] Ignore CI results as requested.

## Commits
- `d54f8d19597e568411d23359f1bb763e5e72cc10` — preserve stable EOF after shared File Flush.

## Status
Source patch and plan are committed to `main`. Runtime test execution is unavailable through the remote GitHub editing tools; local verification remains pending. The duplicate VM declaration is already fixed in the current main HEAD by Increment 2145.
