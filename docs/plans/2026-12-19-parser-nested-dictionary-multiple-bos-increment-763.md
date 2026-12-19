# Increment 763 — nested dictionary operands with multiple BOS values

- [x] Add a deterministic parser regression with multiple BinaryObjectSequence values at different nested dictionary/array depths.
- [x] Include a BOS value with multiple declared top-level roots and a referenced nested array, plus a second BOS carrying executable name/string attributes.
- [x] Interleave dictionary keys, nested arrays, nested dictionaries, and trailing operands around BOS values.
- [x] Assert AST shape, operand order, BOS child order, executable attributes, source-token positions, and full cursor/depth completion.
- [ ] Keep the test in `parser/parser_test.go`; no new test file and no production change unless the regression exposes a defect.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: regression implemented; runtime verification pending.
- Runtime verification: pending; gofmt, focused tests, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `880cdf956a1b262a70e6cd06295a9a720fa63016`.

- CI result: Runner Diagnostic #2203 and Go CI #2589 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.
