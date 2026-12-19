# Increment 880 — nested BOS reference overflow and preflight boundaries

- [x] Inspect latest `main`, existing BOS regression tests, and reference validation logic.
- [x] Archive this plan before implementation.
- [ ] Add a deeply nested malformed array-reference regression using the platform maximum integer offset.
- [ ] Verify a valid encoded name visited earlier in that nested graph does not invoke Resolver before full preflight completes.
- [ ] Assert the exact syntax error position/message and parser state rollback.
- [ ] Cover zero-length references at the sequence boundary versus one-past-boundary.
- [ ] Keep all tests grouped in `parser/parser_test.go`.
- [ ] Update plan, development plan, status, and log; record CI/runtime validation honestly.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
