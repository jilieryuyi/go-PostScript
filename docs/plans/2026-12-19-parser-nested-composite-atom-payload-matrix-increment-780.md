# Increment 780 — Nested composite atom-payload type matrix

- [x] Archive this plan before implementation on main.
- [ ] Add `FuzzParserNestedCompositeAtomPayloadMatrix` to the existing `parser/parser_test.go`; do not create a new test file.
- [x] Exercise invalid payloads for Real, Name, LiteralName, ImmediatelyEvaluatedName, String, Boolean, EncodedName, Null, and Mark tokens within generated mixed composite nesting.
- [x] Vary composite depth, nesting rotation, token kind, and malformed payload shape while preserving a valid top-level prefix.
- [x] Assert the exact diagnostic, source position, nil partial Program, failing top-level opener rollback, zero depth, and cached error identity.
- [x] Kept production code unchanged; this increment adds coverage only.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [x] Record CI results independently; CI failures do not block the next increment. Go CI (run `50460300073`) and Runner Diagnostic (run `50460300068`) both failed; both job records contain no steps or logs URL, so root cause is unverified.

## Completion

- Status: implemented; runtime verification pending.
- Branch: main.
- Test organization: extend the existing parser module test file.
