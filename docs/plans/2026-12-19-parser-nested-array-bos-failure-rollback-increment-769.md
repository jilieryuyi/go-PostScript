# Increment 769 — Nested Array BOS failure rollback fuzzing

- [ ] Extend the existing Parser fuzz coverage in `parser/parser_test.go`; do not add a test file.
- [ ] Generate one to several nested ordinary Array openers, followed by a BOS token whose object table contains several valid zero-length array references and one fuzz-selected invalid reference.
- [ ] Vary the invalid BOS root index, invalid negative/out-of-range offset, number of nested Arrays, and optional valid scalar prefix count.
- [ ] Assert Parse returns no partial Program and reports the exact BOS source position and expected reference error.
- [ ] Assert every enclosing Array rolls the cursor back to the outermost opener, parser depth returns to zero, and repeated Parse returns the same cached error.
- [ ] Keep the test grouped in parser/parser_test.go; no production changes unless the test exposes a real defect.
- [ ] Run gofmt, focused fuzz seeds/fuzzing, go test ./parser, go test ./..., race, and vet when a runnable environment is available; do not claim unexecuted checks passed.
- [ ] Record CI outcomes independently; CI failures do not block the next increment.

## Completion

- Status: planned.
- Branch: main.
- Runtime verification: pending.
