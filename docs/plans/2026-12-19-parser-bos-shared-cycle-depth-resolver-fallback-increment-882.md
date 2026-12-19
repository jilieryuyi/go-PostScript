# Increment 882 — shared BOS cycles, depth isolation, and Resolver fallback

- [x] Inspect current `main`, BOS materialization, depth/cycle handling, and existing grouped tests.
- [x] Archive this plan before implementation.
- [ ] Add deterministic shared-branch cyclic-reference coverage, asserting finite cycle closure and no cross-branch state leakage.
- [ ] Add a shared target reached at different nesting depths; verify configured depth boundary is applied to each traversal path.
- [ ] Add Resolver miss coverage for repeated Type 3 and Type 6 references, asserting encoded fallback values and deterministic callback order.
- [ ] Keep related tests in `parser/parser_test.go`; do not scatter module tests.
- [ ] Update plan, development plan, status, and development log; inspect CI runner diagnostics.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
