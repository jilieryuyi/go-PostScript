# Increment 1043 — Define Resolver callback re-entry boundary

Date: 2026-12-20
Branch: `main`

## Goal
Make the Parser's Resolver callback re-entry contract explicit and protect the supported nested-use case. `Parser.Parse` is single-flight via `sync.Once`; recursively calling `Parse` on the same Parser from its own Resolver callback cannot complete. The API documentation should state this constraint, while a callback may safely parse a different Parser instance.

## Scope
- Document the same-Parser recursive Parse restriction on `NewWithSystemNameResolver`.
- Add one grouped regression test to existing `parser/parser_test.go`: a Resolver for Parser A invokes Parser B.Parse, then returns a name for A.
- Verify both parses succeed, callback order/count is stable, and each AST contains the expected independently resolved value.
- Do not introduce goroutine-ID detection, timeouts, or production synchronization changes: Go has no supported goroutine identity primitive for distinguishing same-goroutine recursion from ordinary concurrent Parse calls.
- Record CI state; queued CI does not block progress.

## Checklist
- [x] Inspect Parse single-flight implementation and existing Resolver/concurrency tests.
- [x] Archive this plan before implementation.
- [ ] Document the same-Parser re-entry restriction.
- [ ] Add nested independent-Parser regression in existing `parser/parser_test.go`; no new test file.
- [ ] Verify nested parse results, Resolver invocation count/order, and outer AST.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [ ] Inspect CI jobs/logs and record exact status.
