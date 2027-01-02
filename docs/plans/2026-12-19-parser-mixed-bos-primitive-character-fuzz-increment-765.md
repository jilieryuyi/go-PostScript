# Increment 765 — mixed BOS primitive and character record fuzzing

- [x] Add a bounded fuzz target that interleaves every supported non-array BOS record type in one sequence: null, integer, real, ordinary/encoded name, boolean, string, immediately evaluated name, and mark.
- [x] Vary numeric payloads, executable flags, UTF-8 character payloads, empty strings, and encoded system-name literal metadata while keeping record lengths valid.
- [x] Assert every materialized top-level child preserves source order, mapped lexer kind, payload, and per-type executable semantics.
- [x] Assert encoded names preserve their payload metadata; type-6 immediately evaluated names ignore ordinary executable/literal bits.
- [x] Assert BOS root remains executable, EOF is excluded, and cursor/depth complete correctly.
- [ ] Keep fuzz coverage in `parser/parser_test.go`; no new test file or production change unless a defect is found.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: fuzz target implemented; runtime verification pending.
- Runtime verification: pending; gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commits: `8ece18517d2bb1b7b4f35f8e9ad84bb24a0a55f9`, `ffcba62af6a6f77ded232f412a7559ac8d63f34f`.

- CI result: Runner Diagnostic #2206 and Go CI #2592 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.
