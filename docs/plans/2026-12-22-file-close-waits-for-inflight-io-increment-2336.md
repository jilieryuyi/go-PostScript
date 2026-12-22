# Increment 2336 — File.Close waits for in-flight endpoint I/O

## Goal
Verify the documented File mutex contract: Close must not release or close host endpoints while a Read or Write call is still executing.

## Scope
- Reuse `object/object_test.go`; do not add a new test file.
- Inspect existing blocking I/O fixtures before adding helpers; reuse them if possible.
- Cover a blocked Read followed by Close, and a blocked Write followed by Close.
- Assert Close remains blocked until the in-flight operation is released, the endpoint is closed exactly once, and no endpoint operation begins after terminal cleanup.
- Keep access-mode and endpoint ownership expectations explicit.
- Make no production change unless a regression demonstrates a real violation.

## Acceptance
- [x] Strengthen the existing TestFileCloseWaitsForInFlightRead and consolidate blocked Read/Write cases in TestFileCloseWaitsForInFlightReadAndWrite, reusing existing blocking reader/writer fixtures.
- [ ] Run focused tests repeatedly (including `-count=50`) to check synchronization stability (not executable through the connected GitHub repository interface).
- [ ] Run `go test ./object -count=1` (not executed; no local repository shell is available).
- [ ] Run `go test ./... -count=1 -v -timeout 10s` (not executed; no local repository shell is available).
- [x] Ignore CI results; record that local execution is unavailable through the connected repository interface.
- [x] Update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and development log with implementation progress and the validation limitation.

## Initial status
- [x] Audited `object/file.go`: Read, Write, and Close all hold the same mutex across endpoint I/O; the intended serialization is explicit in the API comments.
- [x] Confirmed current plan through Increment 2335 and that concurrent Close/CloseError coverage already exists.
- [x] Read/Write-versus-Close blocking regression coverage added; source behavior remains unchanged.
- [x] Assert Close and the underlying closer remain pending while each endpoint operation is blocked; release the I/O and verify it completes before Close.
- [ ] Run focused tests repeatedly (including `-count=50`), object package tests, and the full Go suite locally when a local Go execution environment is available.
- Status: regression implementation complete; runtime verification pending.
