# Increment 1244 — Composite access permission matrix

Date: 2026-12-20
Branch: `main`

## Evidence
- Historical CI #3347 Race logs report failures in `TestCompositeAccessCannotBeReenabled`, `TestCompositeAccessEntryPointMatrix`, `TestCompositeSnapshotAccessLifecycle`, `TestEmptyCompositeSnapshotSemantics`, and nested empty-view access tests.
- Current `object/composite.go` reports `ReadOnly` composites as executable, while the consolidated access matrix and lifecycle tests specify that `ReadOnly` permits reading only and `ExecuteOnly` permits execution only.
- `TestArrayExecutableValuesAccessAndSnapshot` is inconsistent with that matrix: it includes `ReadOnly` among modes expected to allow executable snapshots. The string counterpart already excludes `ReadOnly`.
- The old CI log is from an earlier commit. The current object implementation has not changed since that baseline, so this permission mismatch is still present in current source. A fresh CI run is required after this source increment.

## Tasks
- [x] Archive the increment plan before editing source.
- [x] Align Array and String `CanExecute` with the access matrix: execution is permitted only for `ReadWrite` and `ExecuteOnly`.
- [x] Make access transitions monotonic with the same permission matrix; `ReadOnly -> ExecuteOnly` must be rejected because it adds execute permission.
- [x] Correct the stale Array executable-snapshot test fixture to exclude `ReadOnly`, matching the String test and the consolidated entry-point matrix.
- [ ] Run the complete object package tests and Race suite in CI; inspect all remaining object failures before starting another source increment.
- [ ] Continue with independent snapshot isolation and dictionary identity/capacity failures in subsequent increments.

## Validation
- Source changes are committed to `main`.
- Local Go execution is unavailable in this environment; do not claim package tests passed until GitHub Actions reports success.
