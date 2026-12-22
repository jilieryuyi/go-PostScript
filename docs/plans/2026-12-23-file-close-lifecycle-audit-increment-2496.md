# Increment 2496 — File.Close lifecycle and shared-endpoint teardown audit

## Goal
Audit the terminal lifecycle transition in `object/file.go` against the existing Object regression suite, with emphasis on output Flush ordering, endpoint Close, cached CloseError, state release, and lock serialization.

## Constraints
- Work directly on `main`.
- Keep any justified Object regression in `object/object_test.go`; do not create a separate test file.
- Ignore CI results.
- Do not claim tests passed unless executed locally.

## Checklist
- [x] Inspect `File.Close` and its lock/terminal-state transition.
- [x] Inventory success, Flush failure, endpoint Close failure, combined errors, repeated Close, shared endpoint, and post-Close API tests.
- [x] Inventory concurrent Close and in-flight Read/Write/Flush serialization tests.
- [x] Verify terminal cleanup covers endpoint references, shared identity, EOF/deferred errors, pushback, coalescing, unread eligibility, and readline recovery state.
- [x] Confirm existing tests cover CloseError success, nested error identity, first-close error caching, and idempotent endpoint operations.
- [x] No demonstrated coverage gap or production defect; avoid redundant tests and source edits.
- [ ] Local Go test execution remains pending because the connected repository interface does not provide a local Go shell; CI is ignored.

## Findings
`Close` holds the File mutex across output Flush and endpoint Close, attempts endpoint Close even after Flush failure, then releases host references and all wrapper input/recovery state. It caches the first operation's Flush/Close error (joining both when necessary); later Close calls are no-ops and preserve CloseError. Existing tests already cover the lifecycle matrix, including concurrency and shared endpoints.

## Status
Static lifecycle and regression audit complete. Runtime verification pending.
