# Increment 1063 — Mixed ASCII/binary token EOF contract

## Objective
Correct the stale Lexer regression in `TestLexMixedASCIIAndBinaryToken` exposed by Go CI #3155. `Lexer.All()` includes a terminal EOF token, so the test must account for five tokens rather than treating the four payload tokens as the complete result.

## Scope
- Update the existing `TestLexMixedASCIIAndBinaryToken` in `lexer/lexer_test.go`.
- Assert the four decoded payload tokens and the terminal EOF token separately.
- No production change and no new test file.

## Acceptance criteria
- [ ] Test checks Name(add), Integer(7), Integer(123), Integer(8), and EOF in order.
- [ ] Focused Lexer test and full Lexer suite pass on a runnable Go CI job.
- [ ] Continue CI failure triage; do not infer other failures are fixed.
- [ ] Incrementally update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md.
