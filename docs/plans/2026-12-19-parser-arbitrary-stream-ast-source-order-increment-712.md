# Increment 712 — arbitrary token stream AST sibling source order

Date: 2026-12-19
Branch: main
Status: Completed — implementation committed; execution validation pending

## Objective
Strengthen the existing arbitrary-token-stream AST fuzz invariant: sibling nodes at each AST level must preserve nondecreasing source order.

## Audit
- Existing tests cover nested rollback, parser depth restoration, mixed-composite success, and top-level continuation.
- The arbitrary-token-stream fuzz validator checks node kinds, executable flags, depth, and non-inverted spans, but does not explicitly assert sibling source ordering.
- BOS-expanded children may legitimately share the same source span, so ordering must be nondecreasing rather than strictly increasing.

## Work
- [x] Archive this incremental plan before implementation.
- [x] Extended existing FuzzParserArbitraryTokenStreams to assert nondecreasing Token.Start.Offset among top-level nodes and each node's children.
- [x] Preserve equal offsets for BOS-expanded sibling nodes.
- [x] Updated development plan, status, and log.
- [ ] gofmt, focused fuzz, package/full tests, race, and vet were not executed; no pass is claimed.

## Constraints
- Reuse parser/parser_test.go and the existing fuzz target.
- No new test file and no production changes.
- Do not duplicate existing nested rollback or mixed-composite continuation tests.
