# Increment 763 — nested dictionary operands with multiple BOS values

- [ ] Add a deterministic parser regression with multiple BinaryObjectSequence values at different nested dictionary/array depths.
- [ ] Include a BOS value with multiple declared top-level roots and a referenced nested array, plus a second BOS carrying executable name/string attributes.
- [ ] Interleave dictionary keys, nested arrays, nested dictionaries, and trailing operands around BOS values.
- [ ] Assert exact AST shape, operand order, BOS child order, executable attributes, source-token positions, and full cursor/depth completion.
- [ ] Keep the test in `parser/parser_test.go`; no new test file and no production change unless the regression exposes a defect.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
