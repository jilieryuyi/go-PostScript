# Increment 756 — dictionary literal structural fidelity

- [ ] Audit dictionary parser tests and confirm pair/key validation is intentionally deferred to execution.
- [ ] Add table-driven tests proving empty, odd-operand, non-name-key, nested-value, and mixed-key dictionaries are parsed as ordered structural operands without parser-level pair validation.
- [ ] Add failure cases for mismatched closers and unterminated dictionaries, asserting full cursor rollback and depth restoration.
- [ ] Add a bounded fuzz target for dictionary operand streams, checking child count/order and preservation of each child token/value.
- [ ] Keep all tests in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests/fuzz seeds, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
