# Increment 1969 — Procedure access permissions and array views

## Scope
Complete procedure composite access behavior across read, write, and execute paths, using the existing procedure identity token so copied object handles share restrictive permissions.

## Findings and changes
- Procedure objects previously had no access state, so readonly/executeonly/noaccess rejected them as unsupported composite kinds.
- Added restrictive access state to object.Identity. Copies of the same procedure Object share the identity and therefore share access restrictions.
- readonly, executeonly, and noaccess now accept procedures; rcheck/wcheck report procedure permissions.
- Procedure reads (length, get, getinterval, array operations, bind, and forall source snapshots) reject executeonly/noaccess.
- Procedure writes (put, putinterval, copy destination, astore destination) require ReadWrite.
- Procedures remain executable under ReadWrite, ReadOnly, and ExecuteOnly; NoAccess procedures cannot be scheduled or used by control operators.
- getinterval on a procedure now returns a reference-backed Array view sharing the procedure's element storage while inheriting the procedure's current access mode. This prevents readonly procedure contents from becoming writable through the returned interval.
- Regression cases are grouped in vm/vm_test.go; no new test file was created.

## Progress
- [x] Add shared access state to procedure Identity and monotonic SetAccess.
- [x] Support procedure readonly/executeonly/noaccess.
- [x] Implement procedure rcheck/wcheck behavior.
- [x] Enforce read/write permissions in shared array operations and length.
- [x] Enforce procedure access in bind, forall, and control operators.
- [x] Reject execution of NoAccess procedures while preserving ExecuteOnly execution.
- [x] Preserve access mode and shared storage in procedure getinterval views.
- [x] Add grouped regression tests for aliases, readonly mutation rejection, executeonly read rejection/execution, noaccess execution rejection, and interval-view access.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted Go CI acceptance.

## Validation notes
Hosted GitHub Actions runs #5383–#5393 are queued at the latest poll. No local Go execution is claimed, and queued runs are not treated as passing.
- [x] Add explicit rcheck/wcheck matrix coverage for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess procedure states.
