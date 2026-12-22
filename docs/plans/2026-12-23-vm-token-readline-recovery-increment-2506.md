# Increment 2506 — VM Token/Readline recovery marker scope

## Goal
Verify that the readline CR-lookahead recovery marker applies to exactly the next successfully scanned file token, not merely to the next name token or to later tokens.

## Constraints
- Work directly on `main`.
- Keep related VM file-operator regressions together in `vm/vm_test.go`; do not create a new test file or fixture.
- Preserve current production behavior unless a reproducible defect is demonstrated.
- Ignore CI results; do not claim Go tests passed unless run locally.

## Checklist
- [x] Trace marker creation in `readline` and consumption in the `token` operator.
- [x] Confirm the existing regression verifies that the first recovered name is returned as a literal name.
- [x] Identify missing scope assertion: a non-name token must consume the marker, so a later name remains executable.
- [x] Add a grouped VM regression using a recovered stream containing an integer followed by a name.
- [x] Verify token values, kinds, completion flags, and file lifecycle.
- [x] Update the development plan, log, and status.
- [ ] Run the focused VM test and full Go suite locally; the connected GitHub repository interface does not provide a local Go shell, so runtime verification remains pending.

## Expected behavior
After readline fails during CR lookahead and leaves the recovery marker pending, the next `token` call scans integer `42`. The marker is consumed by that successful token even though it is not a name. A subsequent `token` call scans `dangerous` as an ordinary executable `NameKind`, not a `LiteralNameKind`.

## Status
Complete (static call-site audit and regression authoring) — the recovery marker is asserted to be consumed by the first successful token regardless of kind; runtime verification remains pending.
