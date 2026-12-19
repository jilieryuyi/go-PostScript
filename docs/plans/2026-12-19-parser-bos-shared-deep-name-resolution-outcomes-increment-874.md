# Increment 874 — shared deep BOS name resolution outcomes

Date: 2026-12-19  
Branch: main  
Status: **Plan archived; implementation in progress**

## Goal
Cover mixed Type 3/Type 6 name resolution when the same nested BOS subgraph is expanded through multiple parent paths. Verify per-occurrence Resolver outcomes (including a successful empty string and misses) are reflected independently in the expanded AST.

## Plan
- [x] Archive this plan before implementation.
- [ ] Add one focused test beside existing shared nested Resolver tests in parser/parser_test.go.
- [ ] Build a three-level BOS graph with two parent paths sharing a nested array that contains Type 3 and Type 6 references to the same system-name index.
- [ ] Return a successful empty string, a miss, and distinct later hit/miss outcomes from successive Resolver calls.
- [ ] Assert exact depth-first Resolver call order and independent AST values/token kinds/executable flags on both expanded paths.
- [ ] Assert successful empty-string resolution is not mistaken for a miss; unresolved Type 3 and Type 6 retain their respective token semantics.
- [ ] Keep tests grouped in parser/parser_test.go; add no new test file.
- [ ] Update cumulative plan/status/log and inspect latest CI runner diagnostics.
- [ ] Report runtime validation accurately; CI startup failure does not block progress.

## Acceptance
- The shared nested subgraph is expanded independently for each parent occurrence.
- Resolver is called once per encoded-name occurrence in depth-first AST order.
- A successful empty string is a hit; a miss preserves encoded payload and correct Type 3/Type 6 token kind.
- No runtime test or coverage success is claimed unless actually executed.
