# Increment 764 — fuzz dictionary BOS operand ordering

- [x] Add a bounded fuzz target generating dictionaries with repeated BOS values as direct operands and as values nested inside arrays.
- [x] Vary BOS integer payloads, dictionary key order, operand count, and nested-array trailing siblings.
- [x] Assert every key/value operand remains in source order and each BOS expands to the expected child tree.
- [x] Assert nested BOS values do not consume following array/dictionary siblings, EOF is excluded, and cursor/depth finish correctly.
- [ ] Keep fuzz coverage in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: fuzz target implemented; runtime verification pending.
- Runtime verification: pending; gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `cd3e01790c5907c3ac760810ac81b47fbdf6570a`.

- CI result: Runner Diagnostic #2204 and Go CI #2590 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.
