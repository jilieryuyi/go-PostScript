# Increment 804 — Cross-overlapping BOS tables and any-slice views

- Branch: `main`
- Focus: test a transitive overlap chain of three BOS object-table slices whose distinct entries point into overlapping `[]any` views; the shared graph also contains BOS back-references.
- Run all six root-token permutations through `New` and assert object-table overlap, nested any-slice overlap, exact element identities, cycle closure, and detachment from source storage.
- Keep the regression in existing `parser/parser_test.go`; do not add a test file.
- Production changes only if a concrete defect is exposed.
- CI failures do not block development.
- Validation must be reported honestly; do not claim commands were run without a source checkout.

## Checklist

- [x] Archive plan before implementation.
- [x] Add cross-overlap regression to existing parser tests.
- [x] Verify all six root orders preserve the same alias topology and cycles.
- [ ] Run gofmt, focused test, parser/full tests, race, and vet; local source checkout is unavailable, so runtime validation remains pending.
- [x] Check CI and archive the result; no push workflow runs returned for final test commit `994cc8e`.
- [x] Mark implementation complete separately from runtime validation.
