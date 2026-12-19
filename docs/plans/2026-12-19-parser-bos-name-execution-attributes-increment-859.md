# Increment 859 — BOS name execution-attribute edge cases

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress; runtime validation pending**

## Goal
Extend the existing deterministic BOS system-name resolver regression to cover the two name-attribute edges not asserted by the preceding increment: a resolved literal Type 3 name and a Type 6 record whose encoded executable bit is set but must not make the resulting immediately-evaluated name executable in the AST.

## Plan
- [x] Archive this plan before implementation.
- [ ] Extend the existing `TestParseSourceWithSystemNameResolverHandlesBOSHitAndMiss` in `parser/parser_test.go`; do not add another test function or file.
- [ ] Include a resolved literal Type 3 record and a Type 6 record with its high executable bit set.
- [ ] Assert resolver invocation order for all records.
- [ ] Assert literal Type 3 becomes a non-executable `lexer.LiteralName`.
- [ ] Assert Type 6 remains an immediately-evaluated name and its record executable bit does not set the AST executable flag.
- [ ] Update cumulative development plan, development status, and development log.
- [ ] Run formatting and tests if an execution environment becomes available; report validation honestly.

## Acceptance
- Existing test is extended in place; test-file count does not increase.
- Executable and literal Type 3 name attributes are distinguished after resolver success.
- Type 6's executable bit is ignored for AST execution semantics.
- Resolver call order and all three resulting child nodes are asserted.
- Runtime validation is not overstated.
