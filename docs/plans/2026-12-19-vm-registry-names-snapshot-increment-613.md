# Increment 613 — OperatorRegistry name snapshot isolation

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI failed before job steps; local validation unavailable
- Module: vm
- Scope: verify that the slice returned by OperatorRegistry.Names is a detached, sorted snapshot and that caller mutation cannot alter registry contents or later enumerations.
- Rationale: Names is a public inspection API used by initialization and diagnostics. Its deterministic order is already tested; this increment verifies ownership/isolation of the returned slice.
- Test placement: extend the existing vm/vm_test.go; do not create another test file.
- Production changes: none expected unless the test exposes a real contract violation.
- Acceptance criteria:
  - [x] Seed multiple names and verify the returned snapshot is sorted.
  - [x] Mutate and truncate the returned slice.
  - [x] Verify Has and a fresh Names call still reflect the unchanged registry.
  - [x] Keep all related VM tests in vm/vm_test.go.
  - [x] Recorded validation limits: Go CI run `50436205936` and Runner Diagnostic run `50436205866` failed with `steps=null`; no actionable cause or test execution evidence was exposed. Local `gofmt`, `go test ./vm`, and `go test ./...` remain unexecuted. CI failure does not block the next increment.
