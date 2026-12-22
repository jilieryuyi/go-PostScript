# Increment 2148 — Dictionary rollback for resolved end operators

Date: 2026-12-22
Target: `main`

## Reported regressions
- `TestExecuteRestoresCallerDictionaryRemovedByEndAfterLaterFailure`
- `TestExecuteRestoresMultipleCallerDictionariesAfterConsecutiveEndFailure`
- `TestExecuteRestoresMixedBeginEndScopesAfterLaterFailure`

All three show a successful end transition was not setting the Execute-level rollback marker, so a later undefined-name error left the live dictionary depth changed.

## Root cause and correction
- The rollback marker depended on the registered scope-operator classification path.
- A PostScript operator can also be resolved from a dictionary as an Operator object before dispatch. The rollback decision must therefore be based on the actual successful before/after stack transition, not registry metadata.
- [x] Independently detect a successful `end` as exactly one dictionary removed with all remaining entries preserving identity and order.
- [x] Mark the Execute dictionary snapshot for restoration on a later error.
- [x] Keep unauthorized stack mutations under the existing integrity-error path.
- [x] Reuse the three existing regressions in `vm/vm_test.go`; no new test file.
- [ ] Run focused tests and full Go suite in a synchronized local Go environment.
- [x] Ignore CI results as requested.

## Commit
- `f99be3d4cf26e1a833f54743efc52b0323f4c242` — mark successful end scope rollback from stack transition.

## Status
Fix and plan committed to main; runtime verification remains pending because remote GitHub file editing does not execute Go tests.
