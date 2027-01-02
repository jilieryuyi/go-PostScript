# Increment 595 — Repeat iteration marker budget exhaustion

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: vm
- Scope: exercise execution-budget exhaustion specifically at the Repeat continuation marker, after one complete body iteration but before scheduling the next iteration.
- Rationale: increment 594 covers straight-line dispatch exhaustion. Repeat uses an internal control marker that consumes budget and reschedules procedure work; the transition must not leak marker state or execute a partial next iteration.
- Test placement: extend existing `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [x] Execute a three-iteration Repeat with a budget that permits the setup and exactly one complete body iteration but not its continuation marker.
  - [x] Assert `errors.Is(err, ErrExecutionLimit)` and exact step/budget accounting.
  - [x] Assert exactly the first iteration's operand side effects remain and later iterations do not run.
  - [x] Assert execution stack length and backing references are cleared.
  - [x] Assert caller-owned execution stack and sentinel are restored.
  - [x] Assert subsequent Execute cannot proceed with exhausted budget and does not leave stale markers.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through current GitHub connection, no pass claimed.
  - [x] CI checked for test commit `66002e8ef2b94885140c1761ca8eedcc6878accf`: Go CI run `50432814014` failed; Runner Diagnostic run `50432813917` also failed. Both jobs expose `steps=null`/`logs_url=null`, and fetching the Go job log returned BlobNotFound, so the root cause is unavailable. No combined status checks were reported. CI failure is recorded and does not block the next increment.

- Test commit: `66002e8ef2b94885140c1761ca8eedcc6878accf`.
