# Increment 751 — nil and empty mutable payload snapshot semantics

- [x] Audit nil, non-nil empty, and zero-length-with-capacity payload handling in token snapshot discovery and cloning.
- [x] Add grouped tests for nil and non-nil empty `[]any`, `[]byte`, and `BinaryObjectSequence.Objects`.
- [x] Verify nilness, length, capacity, and preservation of the non-nil empty distinction across `New`.
- [x] Verify zero-length views with spare capacity remain detached and retain their capacity for all three slice families.
- [ ] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted check may be marked passed.
- [ ] Review CI independently; CI failures do not block further development.

## Completion
- Status: implementation and regression test completed; runtime verification pending.
- Runtime verification: pending; gofmt, focused tests, full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `4153c9f967c5cea3ef66de7219c2c5775bca99cf`.

- CI follow-up: Increment 750 Go CI #2575 and Runner Diagnostic #2189 failed; Increment 751 Go CI #2576 and Runner Diagnostic #2190 failed. All four jobs returned `steps=null` and `logs_url=null`, so the root cause remains unavailable. These failures do not block development.
