# Increment 751 — nil and empty mutable payload snapshot semantics

- [ ] Audit nil, non-nil empty, and zero-length-with-capacity payload handling in token snapshot discovery and cloning.
- [ ] Add grouped tests for nil and non-nil empty `[]any`, `[]byte`, and `BinaryObjectSequence.Objects`.
- [ ] Verify nilness, length, capacity, and preservation of the non-nil empty distinction across `New`.
- [ ] Verify zero-length views with spare capacity remain detached and retain their capacity for all three slice families.
- [ ] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted check may be marked passed.
- [ ] Review CI independently; CI failures do not block further development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
