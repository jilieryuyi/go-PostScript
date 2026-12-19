# Increment 755 — atomic token payload validation fuzzing

- [ ] Audit `validateAtomPayload` and existing valid/invalid atomic-token regression tests.
- [ ] Add a bounded fuzz target that varies each supported atomic token kind against valid and invalid Go payload types.
- [ ] Cover Integer, Real, Name, LiteralName, ImmediatelyEvaluatedName, String, Boolean, EncodedName, Null, and Mark.
- [ ] Assert valid payloads produce one atom node and consume the token; invalid payloads return a syntax error without advancing the parser cursor.
- [ ] Assert repeated Parse calls preserve the cached result/error identity and cursor state.
- [ ] Keep the fuzz target in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, fuzz seeds, focused fuzzing, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted check may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
