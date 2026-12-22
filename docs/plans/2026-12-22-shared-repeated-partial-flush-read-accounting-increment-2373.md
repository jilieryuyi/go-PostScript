# Increment 2373 — Shared repeated partial Flush read accounting

## Goal
Make the repeated-partial-Flush regression distinguish the initial input read from bytes consumed after output publication, without resetting the fixture's cumulative host-read history.

## Scope
- Existing test group in `object/object_test.go` only.
- No production behavior changes.
- No new test file.

## Findings
`sharedFlushAppendStream.Read` appends every byte returned by the underlying reader to `readBytes`. The initial read of `a` is therefore correctly part of the cumulative history. The subsequent pushback delivery is wrapper state and must not cause another underlying read.

## Changes
- Record `initialReadBytes` after the initial data-bearing read and assert the initial history is exactly `a`.
- Keep the cumulative history intact through UnreadByte, Write, and both partial Flush attempts.
- After the combined `abc` read, assert the appended suffix is exactly `bc` and the complete underlying history is `abc`.
- Retain the existing assertions for publication prefixes (`b`, then `bc`), staged suffixes, retained pushback/coalescing, delayed data-bearing EOF, and open-file state.

## Progress
- [x] Inspect the existing fixture and confirm `readBytes` is cumulative host Reader consumption.
- [x] Update the regression to assert initial and appended consumption separately.
- [x] Update `DEVELOPMENT_PLAN.md` with Increment 2373 and its status.
- [ ] Run the focused regression locally.
- [ ] Run `go test ./object -count=1` locally.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` locally.

## Validation
Static review completed. Runtime validation has not been performed in this environment; do not infer test success from CI. CI results are intentionally ignored per project instructions.

## Commit
`feb70ab5893e3f53bda410c31c1f8b5e770ab44c` — test change.
`1e07e20178841fb369981352de4107c9b535d9c1` — development plan update.

## Completion
Approximately 80%; implementation and documentation are committed, local Go test execution remains pending.