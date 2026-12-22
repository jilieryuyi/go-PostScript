# Increment 2332 — Close failure complete wrapper cleanup

## Goal
Exercise every retained File wrapper-state field and prove failed endpoint Close still clears all transient state.

## Scope
- Extend the existing close-error subtest in TestFileCloseLifecycleAndConcurrentRead in object/object_test.go.
- Seed EOF, deferred-error, pushback, coalescing, token-literalization, and unread state before Close.
- Verify all transient state is reset after the underlying Close returns an error.
- Keep coverage in the existing object test file; no production change and no new test file.

## Acceptance
- [x] Seed every transient wrapper-state field before a failing Close.
- [x] Assert every transient field is cleared after Close failure.
- [x] Retain existing terminal-state, endpoint-release, exactly-once, and post-close Read assertions.
- [ ] Run focused lifecycle test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally; ignore CI.

## Status
Regression coverage expanded and statically reviewed. Local Go runtime validation pending.

## Implementation
- Test change: 4936f9f7dddff7c6819688950ed751bc92d2cee3.
