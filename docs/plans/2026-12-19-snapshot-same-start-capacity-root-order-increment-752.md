# Increment 752 — same-start capacity and root-order invariance

- [x] Audit same-start slice-region ordering and clone lookup for `[]any`, `[]byte`, and `[]lexer.BinaryObject`.
- [x] Add one grouped regression test that supplies same-start views with different capacities in both narrow-first and wide-first token orders.
- [x] Assert each clone retains its own length/capacity while shared capacity slots preserve identical backing offsets.
- [x] Assert mutations through overlapping capacity tails are shared by snapshot views but isolated from caller-owned storage.
- [x] Include a nested mutable payload reachable only through the wider view's capacity tail, and verify it is cloned exactly once and shared.
- [ ] Keep tests in `parser/parser_test.go`; do not create another test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Review CI separately; CI failures do not block development.

## Completion
- Status: implementation and regression test completed; runtime verification pending.
- Runtime verification: pending; gofmt, focused tests, full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `a2c85437feb46885eb2f08e9b81b3e2680543c0d`.
