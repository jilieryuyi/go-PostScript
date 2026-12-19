# Increment 717 — composite opening-token fidelity

Date: 2026-12-19
Branch: main
Status: In progress

## Objective
Strengthen the existing arbitrary-token-stream Parser fuzz target to ensure ordinary composite AST nodes preserve the exact opening lexer.Token metadata.

## Audit
- The fuzzer already checks composite node kinds, executable flags, nesting depth, source-span ordering, and BOS-specific token metadata.
- Existing focused composite tests exercise parsing behavior, but the generic AST validator does not directly compare ordinary array/procedure/dictionary opening tokens with the parser's snapshotted input tokens.

## Work
- [x] Archive this incremental plan before implementation.
- [ ] For ordinary array, procedure, and dictionary nodes, locate the corresponding opening token in the parser snapshot by kind and source offset.
- [ ] Require exact Token equality, including Text, Value, Start, and End.
- [ ] Exclude BOS-materialized ArrayStart reference nodes, which are synthetic descendants and intentionally carry BOS metadata.
- [ ] Update development plan, status, and log.
- [ ] Record actual test/CI status; do not claim unexecuted validation.

## Constraints
- Reuse `parser/parser_test.go` and `FuzzParserArbitraryTokenStreams`.
- No new test file; no production changes unless a defect is demonstrated.
