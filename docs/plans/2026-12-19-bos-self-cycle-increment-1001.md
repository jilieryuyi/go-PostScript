# Increment 1001 — BOS self-cycle AST assertion correction

Date: 2026-12-19
Branch: `main`

## Finding
Historical Go CI output for `TestParseBinaryObjectSequenceSharedCyclicSubgraphAcrossRoots` showed the materialized AST contained a self-referential array node with one child, and that child was the empty cycle-closing array. The test treated the self-referential node itself as the closure and incorrectly required it to have no children.

The BOS object table makes the intended shape explicit: the shared array points to object 3; object 3 points back to object 3. Expansion therefore emits object 3 once, with a second object-3 node as the finite cycle closure. The parser's path guard correctly terminates on the second visit.

## Change

Updated the existing test in `parser/parser_test.go` to assert the two levels independently:
- self-referential array: ArrayNode with exactly one child;
- cycle-closing node: ArrayNode with zero children.

No production code changed. No test file was added.

## Checklist

- [x] Compare historical failure output with the BOS record graph.
- [x] Correct the AST shape assertion.
- [x] Commit directly on `main`.
- [ ] Focused Parser test and fresh Go CI validation.

## Verification

Test-only commit: `6ada3db3fb4a052d1791ee7bceeffd3fafcbfa94`.
Hosted runner status is pending/queued; no test pass is claimed.
