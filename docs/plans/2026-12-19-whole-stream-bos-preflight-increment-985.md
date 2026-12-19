# Increment 985 — Whole-stream BOS preflight before resolver callbacks

- [ ] Add a shared, non-mutating BOS sequence validator that checks envelope metadata and all declared top-level reachable object graphs with the existing depth and materialization budgets.
- [ ] Run BOS validation for every BOS token across the complete token snapshot before parsing starts or any ordinary EncodedName resolver callback can execute.
- [ ] Derive the enclosing ASCII composite depth while scanning structural tokens so nested BOS depth boundaries match normal parsing.
- [ ] Preserve current semantics: validate only declared/reachable records, retain depth-first materialization order, and do not call the Resolver during preflight.
- [ ] Keep the per-BOS materialization validation in parseObject or safely reuse the shared validator; preserve cursor rollback and error positions.
- [ ] Extend the existing Parser resolver-preflight test in parser/parser_test.go; no new test file.
- [ ] Review CI #3022 rerun and Runner Diagnostic #2636; CI delays do not block implementation.
- [ ] Update this plan, DEVELOPMENT_STATUS, and DEVELOPMENT_LOG with actual evidence; do not claim tests pass without runner output.

## Baseline

- Branch: main; starting HEAD: e06632527a45c0a6f1d58b2171fb012f2185bc2b.
- parse() validates token kinds, spans, coordinates, and primitive payloads for the full stream before parsing.
- BOS graph preflight currently happens inside parseObject() for each BOS token, immediately before materializing that BOS with the Resolver. This protects records within one BOS token, but a preceding ordinary EncodedName token can already have invoked the Resolver before a later BOS token's malformed reachable record is discovered.
- Existing binaryObjectNodeWithResolverBudget(..., resolver=nil, ...) already performs graph shape, reference-range, depth, cycle, and expansion-budget checks without Resolver side effects.
- Existing Parser depth semantics use p.depth + 2 for BOS roots; the whole-stream pass must reproduce enclosing ASCII composite depth.
- Local Go execution is unavailable in this workflow; no test/format pass will be claimed without CI evidence.
