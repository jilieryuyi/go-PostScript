# Increment 884 — BOS mixed Procedure/Dictionary/Array nesting

- [x] Inspect current `main`, composite parsing, BOS materialization, and existing grouped tests.
- [x] Archive this plan before implementation.
- [ ] Add an end-to-end token-stream test for Procedure → Dictionary → Array → BOS → nested BOS arrays with Type 3/Type 6 resolution.
- [ ] Assert exact AST nesting, source ordering, Resolver call ordering, and executable semantics at each level.
- [ ] Add malformed BOS in the same mixed nesting shape and assert Resolver preflight isolation plus full outer Procedure rollback.
- [ ] Keep tests in `parser/parser_test.go`; avoid new test files.
- [ ] Update plan, development plan, status, and development log; inspect CI runner diagnostics.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
