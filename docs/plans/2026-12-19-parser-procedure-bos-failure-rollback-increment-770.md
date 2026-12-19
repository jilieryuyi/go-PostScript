# Increment 770 — Procedure BOS failure rollback fuzzing

- [ ] Extend the existing Parser fuzz suite in parser/parser_test.go; do not create a new test file.
- [ ] Generate one to four nested ordinary Procedure openers, followed by a BOS token with multiple zero-length Type 9 references and one selected invalid reference.
- [ ] Vary the failing root index, negative/out-of-range offset, and optional valid scalar prefix count.
- [ ] Assert Parse returns a nil Program and the expected SyntaxError at the BOS token source position.
- [ ] Assert every enclosing Procedure rolls the cursor back to the outermost Procedure opener, depth returns to zero, and repeated Parse returns the cached error identity.
- [ ] Preserve Procedure executable semantics for successful parsing; no production change unless a defect is exposed.
- [ ] Run gofmt, focused fuzz seeds/fuzzing, go test ./parser, go test ./..., race, and vet when a runnable environment is available; do not claim unexecuted checks passed.
- [ ] Record Actions outcomes separately; CI failures do not block the next increment.

## Completion

- Status: planned.
- Branch: main.
- Runtime verification: pending.
