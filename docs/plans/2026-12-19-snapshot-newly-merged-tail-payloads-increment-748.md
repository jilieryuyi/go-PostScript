# Increment 748 — nested payloads in newly merged snapshot tails

- [x] Inspect Increment 747's tail-only copy optimization for the three mutable slice families.
- [x] Identify a targeted regression gap: nested mutable payloads that are reachable only from the newly uncovered suffix of an overlapping view.
- [x] Add a grouped Parser test for overlapping `[]any` views whose newly uncovered tail contains a shared mutable byte payload.
- [x] Add a grouped Parser test for overlapping `[]lexer.BinaryObject` views whose newly uncovered tail contains a shared mutable byte payload.
- [x] Assert view alias topology, nested payload identity, and isolation from caller-owned storage.
- [ ] Keep all tests in `parser/parser_test.go`; do not add a separate test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, vet, and relevant snapshot benchmarks when a runnable Go environment is available. Do not claim unexecuted checks passed.
- [ ] Review CI independently; CI failures do not block the next increment.

## Completion
- Status: implementation and regression tests completed; runtime verification pending.
- Implementation/tests: completed in `parser/parser_test.go` (two tests, both root orders).
- Runtime verification: pending; gofmt, focused/full tests, race, vet, and benchmarks have not been executed; no test pass claimed.
- Branch: `main`.

- Test commit: `b3d4fae3de912ca2059bd4e831501b87d5d0e8f9`.

- CI follow-up: Go CI run #2570 (`50455526862`) and Runner Diagnostic run #2184 (`50455526816`) both completed with failure for the test commit. Each job exposed `steps=null` and `logs_url=null`; no test output or root cause is available. These failures do not block the next increment.
