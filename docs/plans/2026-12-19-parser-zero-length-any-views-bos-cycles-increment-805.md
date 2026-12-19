# Increment 805 — Zero-length any-slice views in cyclic BOS graphs

- Branch: `main`
- Focus: verify zero-length `[]any` views with positive capacity preserve backing-array identity when mixed with differently offset empty and populated views.
- Include BOS references inside the shared backing array so the graph is cyclic and traversal order is observable.
- Cover multiple root-token orders, exact len/cap, shared element addresses, clone detachment, and independent Parser snapshots.
- Keep the regression in existing `parser/parser_test.go`; no new test file.
- Production changes only if a concrete defect is demonstrated.

## Checklist

- [x] Archive plan before implementation.
- [ ] Correct any discovered stale assertion in Increment 804 test and record the correction.
- [x] Add zero-length/different-offset `[]any` regression to existing parser tests.
- [x] Verify both root orders, alias identity, cycle closure, and cross-Parser isolation.
- [ ] Run gofmt, focused/parser/full tests, race, and vet when a runnable checkout is available.
- [x] Check CI for test commit `a736f10`; no push workflow runs were returned.
- [x] Mark implementation complete separately from runtime validation.
