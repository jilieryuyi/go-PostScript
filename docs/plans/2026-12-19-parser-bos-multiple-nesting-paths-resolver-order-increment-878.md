# Increment 878 — BOS across multiple nesting paths and depth-first Resolver order

- [x] Inspect current `main`; Increment 877 is recorded and committed.
- [x] Archive this plan before implementation.
- [ ] Add one source-level fixture containing multiple BOS sequences on distinct nested paths inside a shared outer composite.
- [ ] Assert the complete AST shape and child order across both paths.
- [ ] Assert Resolver callbacks follow depth-first source expansion order, not grouping by composite type.
- [ ] Assert Type 3 executable and Type 6 immediately-evaluated semantics on both paths.
- [ ] Keep coverage in `parser/parser_test.go`, adjacent to source-level BOS nesting tests.
- [ ] Update plan/status/log and record CI/runtime validation accurately.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
