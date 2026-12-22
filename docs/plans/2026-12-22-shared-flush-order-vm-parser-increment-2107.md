# Increment 2107 — Shared Flush error ordering and VM parser diagnostic

## Scope
Repair the latest shared ReadWrite file regressions and reconcile the repeated VM parser diagnostic against current main.

## Changes
- [x] Keep published shared-endpoint output bytes unread when an input-side deferred non-EOF error is pending: output Flush runs, then the deferred input error is returned without a recovery probe consuming newly published bytes.
- [x] Preserve the queued pushback byte and deferred input error across repeated shared Flush attempts; end `canUnread` eligibility after the failed Flush while retaining `hasPending`.
- [x] Correct `TestFileFlushRecoversAfterDataAndErrorFromSameRead` to model four distinct host reads: initial byte, data-plus-error during Flush, remaining data, and EOF. This matches the test's stated four-read contract.
- [x] Add an explicit trailing comma to the multiline VM `t.Run` argument list at the reported parser location; a minimal Go 1.23 parser/gofmt check confirms this form is valid.
- [ ] Run `go test ./object`, `go test ./vm`, and `go test ./...`; full repository execution remains unavailable in this remote-edit workflow.
- [ ] Continue on the next complete set of test diagnostics.

## Status
Changes committed directly to main. No claim of passing repository tests. Hosted CI intentionally ignored.
