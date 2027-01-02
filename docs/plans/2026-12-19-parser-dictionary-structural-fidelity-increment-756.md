# Increment 756 — dictionary literal structural fidelity

- [x] Audit dictionary parser tests and confirm pair/key validation is intentionally deferred to execution.
- [x] Add table-driven tests proving empty, odd-operand, non-name-key, nested-value, and mixed-key dictionaries are parsed as ordered structural operands without parser-level pair validation.
- [x] Add failure cases for mismatched closers and unterminated dictionaries, asserting full cursor rollback and depth restoration.
- [x] Add a bounded fuzz target for dictionary operand streams, checking child count/order and preservation of each child token/value.
- [ ] Keep all tests in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests/fuzz seeds, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: regression tests and fuzz target implemented; runtime verification pending.
- Runtime verification: pending; gofmt, focused tests/fuzz, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `3ca05e1ec606ec71d80f854262a4ec2cd68a93bb`.

- CI result: Go CI #2582 and Runner Diagnostic #2196 failed; jobs had `steps=null` and `logs_url=null`, with no actionable diagnostic.
