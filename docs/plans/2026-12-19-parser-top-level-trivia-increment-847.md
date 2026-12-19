# Increment 847 — top-level trivia and root source spans

Date: 2026-12-19  
Branch: `main`  
Status: **In progress**

## Goal
Strengthen the public `ParseSource` integration boundary for comments and whitespace between top-level objects. Confirm trivia is skipped without creating AST nodes and source spans still point to the original root lexemes.

## Plan
- [x] Archive this plan before implementation.
- [ ] Add one table-driven test to existing `parser/parser_test.go`; do not create another test file.
- [ ] Cover leading comments, comments between atomic/composite roots, trailing comments, and mixed CRLF/LF line endings.
- [ ] Verify root count/order/kinds, original token text, byte offsets, and line/column positions.
- [ ] Run formatting and available tests; clearly distinguish executed checks from unverified checks.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md`.

## Acceptance
- Trivia never becomes an AST root.
- The three source roots retain their original order and token spans.
- Tests remain grouped in the existing Parser test file.
