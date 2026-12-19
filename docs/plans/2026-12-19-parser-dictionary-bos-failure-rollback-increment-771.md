# Increment 771 — Dictionary BOS failure rollback fuzzing

- [ ] Archive this plan before implementation on main.
- [ ] Add `FuzzParserNestedDictionaryBOSErrorRollback` to the existing `parser/parser_test.go`; do not create another test file.
- [ ] Generate one to four nested Dictionary openers, then a BOS object table containing multiple zero-length Type 9 references and one selected malformed reference.
- [ ] Vary invalid root index, negative/out-of-range offset, and optional valid scalar prefixes.
- [ ] Assert Parse returns nil Program, the exact BOS SyntaxError/source position, rollback to the outermost Dictionary opener, depth zero, and cached error identity on retry.
- [ ] Preserve Dictionary structural semantics; no production changes unless a defect is exposed.
- [ ] Run gofmt, focused fuzz seeds/fuzzing, go test ./parser, go test ./..., race, and vet when a runnable environment is available; do not claim unexecuted checks passed.
- [ ] Record Actions results separately; CI failures do not block further development.

## Completion

- Status: planned.
- Branch: main.
- Runtime verification: pending.
