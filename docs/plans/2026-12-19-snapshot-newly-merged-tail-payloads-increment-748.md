# Increment 748 — nested payloads in newly merged snapshot tails

- [x] Inspect Increment 747's tail-only copy optimization for the three mutable slice families.
- [x] Identify a targeted regression gap: nested mutable payloads that are reachable only from the newly uncovered suffix of an overlapping view.
- [ ] Add a grouped Parser test for overlapping `[]any` views whose newly uncovered tail contains a shared mutable byte payload.
- [ ] Add a grouped Parser test for overlapping `[]lexer.BinaryObject` views whose newly uncovered tail contains a shared mutable byte payload.
- [ ] Assert view alias topology, nested payload identity, and isolation from caller-owned storage.
- [ ] Keep all tests in `parser/parser_test.go`; do not add a separate test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, vet, and relevant snapshot benchmarks when a runnable Go environment is available. Do not claim unexecuted checks passed.
- [ ] Review CI independently; CI failures do not block the next increment.

## Completion
- Status: in progress.
- Implementation/tests: pending.
- Runtime verification: pending; no test pass claimed.
- Branch: `main`.
