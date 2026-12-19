# Increment 1210 — VM execution-scope and marker lifecycle audit

- Branch: `main`
- Status: Static audit complete; CI validation in progress
- Goal: review bounded execution-stack scope scheduling, marker lifecycle, loop/repeat rescheduling, and cleanup invariants without introducing speculative changes.

## Work plan
- [x] Refresh Go CI #3301 and inspect runner/job steps.
- [x] Confirm runner startup and checkout are progressing; distinguish in-progress from passing.
- [x] Audit execution-stack bounded Push/Pop/Clear semantics and backing-slot clearing.
- [x] Audit batch scheduling capacity checks and source-order preservation.
- [x] Audit procedure-scope reservation atomicity and marker snapshot behavior.
- [x] Audit nearest-marker removal, including clearing discarded backing slots.
- [x] Audit Repeat/Loop/Stopped marker dispatch and execution-budget tick points.
- [x] Confirm execution tests remain consolidated in `vm/vm_test.go`.
- [ ] Inspect Go CI formatting and full test results when the corresponding steps complete.
- [ ] Inspect coverage reports and enforce both 100.0% Lexer/Parser requirements.
- [ ] Inspect race, all three fuzz targets, and vet; repair any actionable failures.
- [ ] Add focused tests to `vm/vm_test.go` only if a concrete uncovered branch or reproducible defect is identified.

## Findings
- `ExecutionStack.Pop` and `Clear` zero discarded slots, preventing stale object references from remaining in the backing array.
- `pushExecutionObjects` checks capacity for the entire batch before mutation and reverses insertion to preserve source execution order.
- `pushProcedureScope` validates marker shape, reserves the marker plus the full procedure body before mutation, and snapshots marker metadata while retaining the procedure object for subsequent Repeat child snapshots.
- `removeNearestMarker` clears the removed marker and all pending work above it before truncating the stack.
- Marker dispatch validates marker invariants and charges execution budget before rescheduling Repeat/Loop scopes or completing Stopped scopes.
- Static review found no concrete defect requiring an unvalidated source patch.

## Test organization
Keep all VM stack, scope, marker, loop, repeat, and stopped-context regression tests together in `vm/vm_test.go`. Do not create per-operator test files.

## Validation and delivery status
- [x] Incremental plan archived.
- [x] Static execution-stack lifecycle audit completed.
- [ ] CI #3301 is still running; formatting/tests/coverage/race/fuzz/vet results are not yet available as passing evidence.
- [ ] No source or test modifications in this increment; no test-pass claim.
