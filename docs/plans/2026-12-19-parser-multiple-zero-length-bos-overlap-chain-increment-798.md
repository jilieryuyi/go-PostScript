# Increment 798 — Multiple zero-length BOS views as a transitive overlap chain

- Branch: `main`
- Focus: parser token-snapshot cloning of overlapping `BinaryObjectSequence.Objects` views.
- Scope: extend the existing one-empty-view transitive bridge case to two consecutive zero-length views; verify all root discovery orders.
- Tests: add one bounded fuzz target and its seed corpus to `parser/parser_test.go`; do not create a new test file.
- Assertions: preserve each view's len/cap, shared backing identity across all adjacent capacity ranges, A→bridge1→bridge2→C→A cycle edges, source detachment, and isolation between independent Parser snapshots.
- Production code: change only if the new regression exposes a concrete defect; do not refactor working clone logic speculatively.
- Validation: gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet. Never mark an unexecuted check as passed.
- CI: inspect available workflow results; record missing jobs/logs or infrastructure failures without blocking independent work.

## Checklist

- [x] Archive this plan before implementation.
- [x] Add the grouped parser fuzz regression in `parser/parser_test.go`.
- [x] Review the test and expected slice geometry against the clone-region algorithm.
- [ ] Run formatting and Go validation; not executed, runtime validation remains pending.
- [x] Record CI lookup and update `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md`; no push workflow run was returned.
- [x] Mark implementation complete after the test commit; runtime validation remains pending.
