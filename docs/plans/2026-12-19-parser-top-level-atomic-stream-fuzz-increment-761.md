# Increment 761 — fuzzed top-level atomic root sequences

- [ ] Add a bounded fuzz target generating valid top-level streams from all supported atomic token kinds.
- [ ] Vary payload values, encoded-name literal/executable metadata, text, and source spans while keeping payload types valid.
- [ ] Assert Parse succeeds, preserves exact root count/order/token metadata, and assigns the expected executable flag to each atom.
- [ ] Assert EOF is consumed but excluded from Program.Nodes and parser depth remains zero.
- [ ] Keep fuzzing in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
