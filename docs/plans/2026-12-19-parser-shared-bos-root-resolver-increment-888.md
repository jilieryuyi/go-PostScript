# Increment 888 — shared BOS sequence roots and Resolver isolation

- [x] Inspect current `main`, Parser BOS expansion, and existing repeated/shared-root regressions.
- [x] Archive this increment plan before implementation.
- [ ] Add a regression where multiple top-level BOS tokens share the same underlying sequence and encoded system-name record.
- [ ] Verify each token root expands independently and invokes Resolver once per encountered reference, in token source order.
- [ ] Verify Resolver results are captured independently in each AST root even when the same encoded index is reused.
- [ ] Verify each AST root retains its own token source span and parser advances through all roots.
- [ ] Keep the test in `parser/parser_test.go`; no new test file.
- [ ] Update the development plan, status, and log incrementally.
- [ ] Inspect CI; infrastructure failures do not block development.
- [ ] Run gofmt and Go tests only if a local Go runtime is available; do not claim unexecuted validation.

## Completion
Implementation/source assertions: pending. Runtime validation: pending. CI: pending.
