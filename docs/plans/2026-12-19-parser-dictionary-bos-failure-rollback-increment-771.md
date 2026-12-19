# Increment 771 — Dictionary BOS failure rollback fuzzing

- [x] Archived this plan before implementation on main.
- [x] Add `FuzzParserNestedDictionaryBOSErrorRollback` to the existing `parser/parser_test.go`; do not create another test file.
- [x] Generate one to four nested Dictionary openers, then a BOS object table containing multiple zero-length Type 9 references and one selected malformed reference.
- [x] Vary invalid root index, negative/out-of-range offset, and optional valid scalar prefixes.
- [x] Assert Parse returns nil Program, the exact BOS SyntaxError/source position, rollback to the outermost Dictionary opener, depth zero, and cached error identity on retry.
- [ ] Preserve Dictionary structural semantics; no production changes unless a defect is exposed.
- [ ] Run gofmt, focused fuzz seeds/fuzzing, go test ./parser, go test ./..., race, and vet when a runnable environment is available; do not claim unexecuted checks passed.
- [x] Recorded Go CI and Runner Diagnostic failures for the implementation commit; both jobs expose no step details/logs through the available Actions response. CI failures do not block further development.

## Completion

- Status: implemented; runtime verification pending.
- Branch: main.
- Runtime verification: pending; no local Go execution was available in this workflow. Go CI and Runner Diagnostic both failed; job step details/logs were unavailable.
- Implementation commit: `0feefac712ccb9e39aac112fd5728258ee1136b1`.
