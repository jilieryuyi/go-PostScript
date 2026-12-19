# Increment 717 — composite opening-token fidelity

Date: 2026-12-19
Branch: main
Status: Completed — implementation committed; execution validation pending

## Objective
Strengthen the existing arbitrary-token-stream Parser fuzz target to ensure ordinary composite AST nodes preserve the exact opening lexer.Token metadata.

## Audit
- The fuzzer already checks composite node kinds, executable flags, nesting depth, source-span ordering, and BOS-specific token metadata.
- Existing focused composite tests exercise parsing behavior, but the generic AST validator does not directly compare ordinary array/procedure/dictionary opening tokens with the parser's snapshotted input tokens.

## Work
- [x] Archive this incremental plan before implementation.
- [x] For ordinary array, procedure, and dictionary nodes, locate the corresponding opening token in the parser snapshot by kind and source offset.
- [x] Require exact Token equality, including Text, Value, Start, and End.
- [x] Exclude BOS-materialized ArrayStart reference nodes, which are synthetic descendants and intentionally carry BOS metadata.
- [x] Updated development plan, status, and log.
- [ ] gofmt, focused fuzz, package/full tests, race, and vet were not executed; no pass is claimed.

## Constraints
- Reuse `parser/parser_test.go` and `FuzzParserArbitraryTokenStreams`.
- No new test file; no production changes unless a defect is demonstrated.
