# Increment 713 — arbitrary token stream array AST shape invariants

Date: 2026-12-19
Branch: main
Status: In progress

## Objective
Strengthen the existing arbitrary-token-stream AST validator with source-specific array shape invariants.

## Audit
- Empty ASCII composites and empty homogeneous arrays already have dedicated tests.
- BOS root counts, array-reference ranges, and malformed homogeneous payloads already have focused coverage.
- The shared arbitrary-stream fuzz validator does not yet cross-check materialized array child counts and element kinds against the originating token payload.

## Work
- [x] Archive this incremental plan before implementation.
- [ ] For BOS root arrays, assert child count equals TopLevelCount.
- [ ] For BOS array-reference nodes, assert child count equals reference Length.
- [ ] For homogeneous arrays, assert child count equals payload length and all children are numeric AtomNodes (Integer or Real).
- [ ] Preserve empty-array validity and existing generic recursive checks.
- [ ] Update development plan, status, and log.
- [ ] Execute gofmt/tests/fuzz only when an execution environment is available; report actual status.

## Constraints
- Reuse parser/parser_test.go and FuzzParserArbitraryTokenStreams.
- No new test file and no production changes.
- Do not duplicate existing focused edge-case tests.
