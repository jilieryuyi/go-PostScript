# Increment 752 — same-start capacity and root-order invariance

- [ ] Audit same-start slice-region ordering and clone lookup for `[]any`, `[]byte`, and `[]lexer.BinaryObject`.
- [ ] Add one grouped regression test that supplies same-start views with different capacities in both narrow-first and wide-first token orders.
- [ ] Assert each clone retains its own length/capacity while shared capacity slots preserve identical backing offsets.
- [ ] Assert mutations through overlapping capacity tails are shared by snapshot views but isolated from caller-owned storage.
- [ ] Include a nested mutable payload reachable only through the wider view's capacity tail, and verify it is cloned exactly once and shared.
- [ ] Keep tests in `parser/parser_test.go`; do not create another test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Review CI separately; CI failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
