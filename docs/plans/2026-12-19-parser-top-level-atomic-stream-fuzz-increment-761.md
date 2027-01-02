# Increment 761 — fuzzed top-level atomic root sequences

- [x] Add a bounded fuzz target generating valid top-level streams from all supported atomic token kinds.
- [x] Vary payload values, encoded-name literal/executable metadata, text, and source spans while keeping payload types valid.
- [x] Assert Parse succeeds, preserves exact root count/order/token metadata, and assigns the expected executable flag to each atom.
- [x] Assert EOF is consumed but excluded from Program.Nodes and parser depth remains zero.
- [ ] Keep fuzzing in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: fuzz target implemented; runtime verification pending.
- Runtime verification: pending; gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `1f5ba5a8238a9f32890a7d910b81d085cd3a367b`.

- CI result: Go CI #2587 and Runner Diagnostic #2201 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.
