# Increment 237 — Parser AST equivalence across BOS byte-order variants

## Goal
Verify the public ParseSource resolver API produces equivalent ASTs for equivalent BOS name records encoded with all four normal BOS byte-order/header variants.

## Planned work
- [ ] Inspect existing Lexer byte-order coverage and reuse its documented record layout without duplicating low-level Lexer tests.
- [ ] Add a Parser end-to-end table test for token type codes 128, 129, 130, and 131.
- [ ] Include Type 3 executable/literal and Type 6 records, with a deterministic resolver.
- [ ] Compare complete ASTs across variants and assert resolver indices / call count.
- [ ] Keep test in `parser/parser_test.go`; no extra test file or production change unless a defect is found.
- [ ] Update plan, development plan/status/log, and Parser coverage.
- [ ] Report test execution and CI status accurately.

## Status
In progress.
