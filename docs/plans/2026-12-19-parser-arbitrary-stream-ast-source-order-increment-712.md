# Increment 712 — arbitrary token stream AST sibling source order

Date: 2026-12-19
Branch: main
Status: In progress

## Objective
Strengthen the existing arbitrary-token-stream AST fuzz invariant: sibling nodes at each AST level must preserve nondecreasing source order.

## Audit
- Existing tests cover nested rollback, parser depth restoration, mixed-composite success, and top-level continuation.
- The arbitrary-token-stream fuzz validator checks node kinds, executable flags, depth, and non-inverted spans, but does not explicitly assert sibling source ordering.
- BOS-expanded children may legitimately share the same source span, so ordering must be nondecreasing rather than strictly increasing.

## Work
- [x] Archive this incremental plan before implementation.
- [ ] Extend existing FuzzParserArbitraryTokenStreams to assert nondecreasing Token.Start.Offset among top-level nodes and each node's children.
- [ ] Preserve equal offsets for BOS-expanded sibling nodes.
- [ ] Update development plan, status, and log.
- [ ] Run formatting/tests/fuzz only if an execution environment is available; report actual execution status.

## Constraints
- Reuse parser/parser_test.go and the existing fuzz target.
- No new test file and no production changes.
- Do not duplicate existing nested rollback or mixed-composite continuation tests.
