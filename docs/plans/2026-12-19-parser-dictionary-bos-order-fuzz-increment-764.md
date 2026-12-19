# Increment 764 — fuzz dictionary BOS operand ordering

- [ ] Add a bounded fuzz target generating dictionaries with repeated BOS values as direct operands and as values nested inside arrays.
- [ ] Vary BOS integer payloads, dictionary key order, operand count, and nested-array trailing siblings.
- [ ] Assert every key/value operand remains in source order and each BOS expands to the expected child tree.
- [ ] Assert nested BOS values do not consume following array/dictionary siblings, EOF is excluded, and cursor/depth finish correctly.
- [ ] Keep fuzz coverage in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
