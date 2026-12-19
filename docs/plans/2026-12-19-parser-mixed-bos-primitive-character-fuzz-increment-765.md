# Increment 765 — mixed BOS primitive and character record fuzzing

- [ ] Add a bounded fuzz target that interleaves every supported non-array BOS record type in one sequence: null, integer, real, ordinary/encoded name, boolean, string, immediately evaluated name, and mark.
- [ ] Vary numeric payloads, executable flags, UTF-8 character payloads, empty strings, and encoded system-name literal metadata while keeping record lengths valid.
- [ ] Assert every materialized top-level child preserves source order, mapped lexer kind, payload, and per-type executable semantics.
- [ ] Assert encoded names preserve their payload metadata; type-6 immediately evaluated names ignore ordinary executable/literal bits.
- [ ] Assert BOS root remains executable, EOF is excluded, and cursor/depth complete correctly.
- [ ] Keep fuzz coverage in `parser/parser_test.go`; no new test file or production change unless a defect is found.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
