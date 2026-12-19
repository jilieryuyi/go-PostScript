# Increment 780 — Nested composite atom-payload type matrix

- [x] Archive this plan before implementation on main.
- [ ] Add `FuzzParserNestedCompositeAtomPayloadMatrix` to the existing `parser/parser_test.go`; do not create a new test file.
- [ ] Exercise invalid payloads for Real, Name, LiteralName, ImmediatelyEvaluatedName, String, Boolean, EncodedName, Null, and Mark tokens within generated mixed composite nesting.
- [ ] Vary composite depth, nesting rotation, token kind, and malformed payload shape while preserving a valid top-level prefix.
- [ ] Assert the exact diagnostic, source position, nil partial Program, failing top-level opener rollback, zero depth, and cached error identity.
- [ ] Keep production code unchanged unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record CI results independently; CI failures do not block the next increment.

## Completion

- Status: planned; implementation and runtime verification pending.
- Branch: main.
- Test organization: extend the existing parser module test file.
