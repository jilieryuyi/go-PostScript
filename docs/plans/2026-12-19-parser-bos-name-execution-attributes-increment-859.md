# Increment 859 — BOS name execution-attribute edge cases

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Extend the existing deterministic BOS system-name resolver regression to cover the two name-attribute edges not asserted by the preceding increment: a resolved literal Type 3 name and a Type 6 record whose encoded executable bit is set but must not make the resulting immediately-evaluated name executable in the AST.

## Plan
- [x] Archive this plan before implementation.
- [x] Extend the existing `TestParseSourceWithSystemNameResolverHandlesBOSHitAndMiss` in `parser/parser_test.go`; do not add another test function or file.
- [x] Include a resolved literal Type 3 record and a Type 6 record with its high executable bit set.
- [x] Assert resolver invocation order for all records.
- [x] Assert literal Type 3 becomes a non-executable `lexer.LiteralName`.
- [x] Assert Type 6 remains an immediately-evaluated name and its record executable bit does not set the AST executable flag.
- [x] Update cumulative development plan, development status, and development log.
- [ ] Runtime formatting and tests remain pending; no pass or coverage result is claimed.

## Acceptance
- Existing test is extended in place; test-file count does not increase.
- Executable and literal Type 3 name attributes are distinguished after resolver success.
- Type 6's executable bit is ignored for AST execution semantics.
- Resolver call order and all three resulting child nodes are asserted.
- Runtime validation is not overstated.
