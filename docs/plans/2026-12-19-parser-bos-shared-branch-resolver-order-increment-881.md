# Increment 881 — shared BOS branches and Resolver traversal order

- [x] Inspect latest `main` and existing shared/cyclic BOS and Resolver tests.
- [x] Archive this plan before implementation.
- [ ] Add a shared nested-array reference test where two sibling branches point to the same object range; verify both AST branches materialize independently in source order.
- [ ] Add repeated encoded-name references in shared branches and assert deterministic Resolver callback order and count.
- [ ] Verify resolver substitutions preserve Type 3 executable and Type 6 immediately-evaluated semantics in both branches.
- [ ] Keep tests grouped in `parser/parser_test.go`.
- [ ] Update the plan, development plan, status, and log; record runtime and CI state accurately.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
