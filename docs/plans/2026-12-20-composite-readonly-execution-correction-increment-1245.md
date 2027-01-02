# Increment 1245 — Correct ReadOnly composite execution semantics

Date: 2026-12-20
Branch: `main`

## Evidence
- PostScript `ReadOnly` composites are readable and executable but not writable.
- Current consolidated regression `TestCompositeAccessModePermissionMatrix` explicitly requires ReadOnly Array and String values to remain executable.
- `TestCompositeSliceAccessSnapshotIndependence` also requires a ReadOnly root array to retain execute permission.
- The previous Increment 1244 interpretation incorrectly removed execute permission from ReadOnly and made `ReadOnly -> ExecuteOnly` fail, contradicting these established tests and the access-mode contract.

## Tasks
- [x] Archive this corrective plan before editing source.
- [x] Restore ReadOnly to Array and String `CanExecute`.
- [x] Restore ReadOnly in `accessCanRestrict` execute-permission calculation, allowing ReadOnly -> ExecuteOnly while still rejecting ExecuteOnly -> ReadOnly.
- [x] Restore ReadOnly in Array executable snapshot test cases.
- [ ] Run CI and inspect object tests, race tests, and full package results.
- [x] Amend the development plan, status, and log to explicitly record that Increment 1244's semantic change was corrected here; do not claim Increment 1244 passed CI.

## Validation
- The current CI #3367 targets the incorrect Increment 1244 implementation and must not be treated as validation of the correction.
- Local Go tests are unavailable in this environment. Wait for a fresh GitHub Actions run before marking test validation complete.
