# Increment 2332 — Close failure complete wrapper cleanup

## Goal
Exercise every retained File wrapper-state field and prove combined Flush/endpoint Close failures still clear all transient state.

## Scope
- Extend the existing combined-failure subtest in TestFileCloseFlushesOutputBeforeClosingResource in object/object_test.go.
- Seed EOF, deferred-error, pushback, coalescing, token-literalization, and unread state before Close.
- Verify all transient state is reset after both Flush and endpoint Close return errors.
- Keep coverage in the existing object test file; no production change and no new test file.

## Acceptance
- [x] Seed every transient wrapper-state field before a combined-failure Close.
- [x] Assert every transient field is cleared after Flush and endpoint Close fail.
- [x] Retain terminal-state, endpoint-release, exactly-once, output-publication, and repeated-Close assertions.
- [ ] Run focused lifecycle/combined-failure tests, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally; ignore CI.

## Status
Regression coverage expanded and statically reviewed. Local Go runtime validation pending.

## Implementation
- Test change: 4936f9f7dddff7c6819688950ed751bc92d2cee3.
