# Increment 2147 — Execute dictionary scope rollback and nested panic accounting

Date: 2026-12-22
Target: `main`

## Reported regressions
- `TestExecuteRestoresMultipleCallerDictionariesAfterConsecutiveEndFailure`: successful `end` operations removed caller-owned scopes, and a later language error failed to restore the entry dictionary chain.
- `TestExecuteRestoresMixedBeginEndScopesAfterLaterFailure`: a successful `end` inside a mixed scope sequence did not mark the transaction for restoration.
- `TestNestedRandomMutationBeforePanicRollsBackOnlyInnerTransaction`: the inner Execute's operator panic was not consistently recognized by its final error classification, so consumed steps were reset instead of retained.

## Implementation
- [x] Successful `end` marks dictionary rollback on a later Execute failure. Begin-only temporary scopes remain visible after ordinary errors, preserving the existing recoverable nested-scope contract.
- [x] Reintroducing the permanent system/user dictionary with `begin` marks rollback on a later failure, preserving an entry stack from which the permanent dictionary had been removed.
- [x] Successful `cleardictstack` retains its existing rollback-on-error behavior.
- [x] Capture `operatorPanicError` at the operator boundary and carry an explicit per-Execute panic-observed flag into deferred step accounting. This keeps nested panic dispatch charges even if intermediate wrappers alter the final error chain.
- [x] Reuse existing regressions in `vm/vm_test.go`; no new test file.
- [ ] Focused VM tests and full `go test ./... -count=1 -v -timeout 10s` pending in a synchronized local Go environment.
- [x] Ignore CI results as requested.

## Commit
- `5bbe8d79c8a2d0f600d4021a465576449985173d` — restore caller dictionary scopes and nested panic steps.

## Status
Code and plan are committed to `main`. Runtime tests were not executable through the remote GitHub editing tools; verification remains pending.
