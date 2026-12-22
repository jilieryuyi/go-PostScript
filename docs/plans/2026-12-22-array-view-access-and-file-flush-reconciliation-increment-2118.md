# Increment 2118 — Array-view access isolation and shared File EOF reconciliation

Date: 2026-12-22
Target: `main`

## Scope
Repair the VM managed-array no-access regression and reconcile the two shared ReadWrite File Flush availability failures. Keep related tests in the existing module test files.

## Findings
- `object.Array.Slice` shared one mutable accessState across all views, while the existing composite tests specify snapshot-at-creation access attributes. Restricting a nested view to NoAccess therefore also made its backing observer unreadable, preventing verification that failed `astore` preserved backing values.
- `operatorAstore` called `runtimeArray` (which snapshots through `Values`) before checking destination write permission. A write-only/no-access destination should be rejected by its write permission without attempting to read its contents.
- Current `object.File.Flush` drains a shared endpoint to EOF and latches `eof` plus deferred EOF; `BytesAvailable` returns -1 when EOF is latched and no wrapper pushback remains. The two reported VM cases are logically covered by this state path on current main. Their reported zero result is not reproducible from source inspection; no speculative File behavior change is made.

## Implementation
- [x] Give each Array Slice view an independent access-state snapshot while continuing to share the backing element storage.
- [x] Update Array access-state and Slice documentation to distinguish aliases from distinct views.
- [x] Check managed-array write permission in `operatorAstore` before calling `runtimeArray`.
- [x] Reuse existing access-snapshot and nested-view failure tests in `object/object_test.go` and `vm/vm_test.go`; no additional test files.
- [x] Audit the shared File Flush/BytesAvailable state transition against both reported VM test fixtures.
- [ ] Run focused object/VM tests and `go test ./... -count=1 -v -timeout 10s` on a synchronized local checkout.
- [x] Ignore CI results as requested.

## Commits
- `47dfeb0e3c5d0683d3bb274f04b2d82a1c30dac8` — independent Array view access snapshots.
- `de250c3c42c929c25dee9cb24b2bae4d78b578b1` — validate astore write access before reading.

## Status
Source changes committed to main. Runtime validation remains pending because the remote GitHub editing environment cannot execute Go tests. The shared File failures require a fresh test run against the exact updated main SHA before changing the already-consistent EOF logic.


## Superseded access-model note (Increment 2120)
The independent Array Slice access-state behavior and its associated commits were reverted. Array aliases and interval views share access restrictions. Do not use this archived increment's Array access model as current guidance. The File EOF audit remains a separate, unchanged finding.
