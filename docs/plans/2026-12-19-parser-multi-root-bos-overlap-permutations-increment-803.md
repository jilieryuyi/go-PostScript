# Increment 803 — Multi-root traversal permutations over overlapping BOS tables

- Branch: `main`
- Focus: verify Parser construction with three root BOS references whose object-table slices form a transitive overlap chain, while those shared table entries reference one nested `[]any` graph containing all three BOS nodes and overlapping `[]byte` views.
- Run all six token-root permutations through `New` to ensure slice-region discovery is independent of root traversal order.
- Assertions: all roots resolve to distinct cloned BOS nodes; their object-table views retain offsets, lengths, capacities, and shared backing; the shared nested `[]any` remains one clone; its BOS back-references close to the correct cloned nodes; byte views retain overlap; source and independent Parser snapshots remain isolated.
- Test organization: add one focused test to existing `parser/parser_test.go`; no new test file.
- Production changes only if a concrete defect is exposed.
- Validation: gofmt, focused test, `go test ./parser`, `go test ./...`, race, vet. Do not mark unexecuted checks passed.
- CI failures do not block development.

## Checklist

- [x] Archive plan before implementation.
- [x] Add six-order multi-root regression to existing parser test file.
- [x] Verify overlapping object-table, nested any-slice, and byte-slice identities.
- [ ] Run formatting and Go validation; source is not checked out in the local runtime, so runtime validation remains pending.
- [x] Record CI outcome and update plan/status; no push workflow run was returned for final test commit `ebfa779`.
- [x] Mark implementation complete separately from runtime validation.
