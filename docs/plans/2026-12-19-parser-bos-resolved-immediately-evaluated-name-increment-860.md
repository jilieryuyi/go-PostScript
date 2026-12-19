# Increment 860 — Resolved BOS immediately-evaluated names

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress; runtime validation pending**

## Goal
Complete the public system-name resolver integration matrix for BOS Type 6 records. The existing deterministic test covers an unresolved Type 6 record; add a resolved Type 6 record to verify that the canonical name is retained while the AST continues to represent an immediately-evaluated name and does not become executable based on the encoded executable bit.

## Plan
- [x] Archive this plan before implementation.
- [ ] Extend existing `TestParseSourceWithSystemNameResolverHandlesBOSHitAndMiss` in `parser/parser_test.go`; do not add a test function or file.
- [ ] Add a Type 6 record whose resolver lookup succeeds and whose encoded executable bit is set.
- [ ] Assert resolver invocation order includes the resolved Type 6 index.
- [ ] Assert the resolved Type 6 AST token kind, canonical string value, and non-executable AST flag.
- [ ] Update cumulative development plan, development status, and development log.
- [ ] Run formatting and tests if an execution environment becomes available; report validation honestly.

## Acceptance
- Existing test is extended in place; no additional test file or function.
- Resolved Type 6 record keeps `lexer.ImmediatelyEvaluatedName` kind and the canonical resolver value.
- The Type 6 record's encoded executable bit does not set the AST executable flag.
- Existing Type 3 hit/literal and Type 6 miss assertions remain intact.
- Runtime validation is not overstated.
