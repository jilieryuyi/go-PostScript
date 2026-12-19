# Increment 871 — Verify cycle-closure depth preflight before Resolver callbacks

Date: 2026-12-19  
Branch: main  
Status: **Plan archived; implementation in progress**

## Goal
Exercise the interaction between BOS cycle-closing references, the maximum nesting-depth boundary, and callback-free Resolver preflight. A cycle-closing array is still subject to the depth limit; an over-depth later root must prevent callbacks for earlier valid names.

## Plan
- [x] Archive this plan before implementation.
- [ ] Extend the existing grouped Resolver regression with a valid encoded-name root followed by a self-referential Type 9 root.
- [ ] Assert the over-depth cycle closure fails before any Resolver callback and leaves Parser state unchanged.
- [ ] Assert the exact cycle-closure depth boundary succeeds and invokes Resolver once in AST materialization order.
- [ ] Verify the resulting finite cycle-closure AST shape and resolved name value.
- [ ] Keep tests in parser/parser_test.go; add no new test file.
- [ ] Update development plan, status, and log incrementally.
- [ ] Inspect CI/runner status; infrastructure failures do not block development.
- [ ] Report runtime validation status accurately.

## Acceptance
- Cycle closure cannot bypass maxDepth.
- Preflight detects an over-depth later cycle before any earlier resolver side effect.
- At the exact allowed boundary, materialization succeeds with the expected finite cycle representation.
