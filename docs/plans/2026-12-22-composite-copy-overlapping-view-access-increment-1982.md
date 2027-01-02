# Increment 1982 — Composite copy overlapping-view access

## Findings
- Array and String copy both use view-local access checks and detached source snapshots.
- Existing overlap coverage proved snapshot behavior, but only String had a successful ReadOnly-source overlap case; neither type explicitly covered a ReadOnly destination alias combined with an unreadable ExecuteOnly source.

## Changes
- Add grouped Array/String regressions using overlapping views over shared backing storage.
- Make source ExecuteOnly and destination ReadOnly; assert destination write-access error takes precedence over source read failure.
- Assert operand stack and shared backing contents remain unchanged on failure.
- Reuse vm/vm_test.go; no new test file and no production change.

## Progress
- [x] Review copy implementation and existing alias/snapshot tests.
- [x] Add Array and String overlapping-view destination-access precedence cases.
- [x] Assert failure atomicity for operands and shared backing storage.
- [x] Update development plan, status, log, and this archive.
- [ ] Local gofmt, focused/full tests, Race, Fuzz, Vet, and coverage.
- [ ] Hosted CI acceptance.

## Validation
- Commit is on main. Local Go commands were not available in this workflow.
- Hosted Actions runs #5424 and earlier remained queued at the last status check; queued is not a passing result.
