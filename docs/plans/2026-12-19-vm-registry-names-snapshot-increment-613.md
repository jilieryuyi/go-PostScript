# Increment 613 — OperatorRegistry name snapshot isolation

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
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
  - [ ] Record formatting/test/CI outcomes honestly; CI failure must not block the next increment.
