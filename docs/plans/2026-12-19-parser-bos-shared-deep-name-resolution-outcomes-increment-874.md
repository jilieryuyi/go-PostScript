# Increment 874 — shared deep BOS name resolution outcomes

Date: 2026-12-19  
Branch: main  
Status: **Implementation complete; runtime validation pending**

## Goal
Cover mixed Type 3/Type 6 name resolution when the same nested BOS subgraph is expanded through multiple parent paths. Verify per-occurrence Resolver outcomes (including a successful empty string and misses) are reflected independently in the expanded AST.

## Plan
- [x] Archive this plan before implementation.
- [x] Add one focused test beside existing shared nested Resolver tests in parser/parser_test.go.
- [x] Build a three-level BOS graph with two parent paths sharing a nested array that contains Type 3 and Type 6 references to the same system-name index.
- [x] Return a successful empty string, a miss, and distinct later hit/miss outcomes from successive Resolver calls.
- [x] Assert exact depth-first Resolver call order and independent AST values/token kinds/executable flags on both expanded paths.
- [x] Assert successful empty-string resolution is not mistaken for a miss; unresolved Type 3 and Type 6 retain their respective token semantics.
- [x] Keep tests grouped in parser/parser_test.go; add no new test file.
- [x] Update cumulative plan/status/log and inspect latest CI runner diagnostics.
- [x] Report runtime validation accurately; CI startup failure does not block progress.

## Acceptance
- The shared nested subgraph is expanded independently for each parent occurrence.
- Resolver is called once per encoded-name occurrence in depth-first AST order.
- A successful empty string is a hit; a miss preserves encoded payload and correct Type 3/Type 6 token kind.
- No runtime test or coverage success is claimed unless actually executed.
