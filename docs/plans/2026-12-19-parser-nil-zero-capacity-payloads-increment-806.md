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
- [ ] Verify empty headers retain nilness and len/cap across root orders and Parser instances.
- [ ] Run gofmt, focused/parser/full tests, race, and vet when a runnable checkout is available.
- [ ] Check CI and record exact outcome.
- [ ] Mark implementation complete separately from runtime validation.
