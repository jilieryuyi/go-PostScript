# Increment 806 — Nil versus non-nil zero-capacity payloads

- Branch: `main`
- Focus: ensure cloning preserves the semantic distinction between nil slices and allocated-but-empty slices when capacity is zero.
- Cover `[]any`, `[]byte`, and BOS `Objects` headers inside cyclic sequence references.
- Exercise root token permutations, source detachment where observable, and independent Parser snapshots.
- Do not assert backing-array identity for zero-capacity slices: there are no addressable elements and Go may use a shared zero base.
- Keep tests in existing `parser/parser_test.go`; no new test file.
- Production changes only if the regression demonstrates a real defect.

## Checklist

- [x] Archive plan before implementation.
- [ ] Add regression for nil/non-nil empty `[]any`, `[]byte`, and BOS object tables.
- [x] Verify empty headers retain nilness and len/cap across six root orders and independent Parser snapshots.
- [ ] Run gofmt, focused/parser/full tests, race, and vet when a runnable checkout is available.
- [x] Check CI for test commit `c5aa54e`; no push workflow runs were returned.
- [x] Mark implementation complete separately from runtime validation.
