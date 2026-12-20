# Increment 1387 — Parser composite grammar and nesting audit

Date: 2026-12-20
Branch: `main`
Scope: ASCII arrays, procedures, dictionaries, composite delimiter matching, depth accounting, and interaction with binary object sequence arrays.

## Goals
- Verify the parser's structural grammar and AST attributes against PostScript Language Reference, Third Edition, Chapter 3.
- Verify empty/nested composites, mismatched closers, unterminated composites, sibling depth reset, and configured depth boundaries.
- Verify binary object sequence expansion shares the same nesting budget and safely terminates cyclic references.
- Add only demonstrated missing regression cases to the existing `parser/parser_test.go`; do not create another Parser test file.
- Keep CI status separate from semantic audit status.

## Incremental checklist
- [x] 1387.1 Inventory parser composite entry points and existing grouped regression tests.
- [x] 1387.2 Cross-check array, procedure, and dictionary grammar and literal/executable attributes against PLRM Chapter 3 — arrays/dictionaries constructed by their operators are literal; brace-delimited procedures are executable arrays; the AST preserves structural operands.
- [x] 1387.3 Audit delimiter mismatch, EOF handling, dictionary operand preservation, and top-level stream termination — mismatched closers fail, EOF before a closer fails, dictionaries preserve source operand order without enforcing execution-time key/value pairing, and preflight requires exactly one terminal EOF.
- [x] 1387.4 Audit depth accounting across ASCII composites, homogeneous arrays, BOS arrays, sibling roots, and cycles — shared max-depth checks cover all composite forms; sibling roots reuse depth; cycle-closing references remain finite while still counting against depth/node budgets.
- [x] 1387.5 No missing assertion established in the reviewed scope; existing consolidated Parser tests cover the audited cases. No speculative source patch or redundant test added.
- [ ] 1387.6 Reconcile CI #3550 and run the full validation gates when a runner executes.

## Initial findings
- Parser tests are already consolidated in `parser/parser_test.go`; existing tests cover basic/nested composites, mismatched and unterminated delimiters, empty dictionaries, depth boundaries, sibling composites, BOS/ASCII nesting, shared references, and cycles.
- `parseComposite` and `parseDictionary` both restore depth and cursor on failure using deferred rollback.
- The full token stream is preflighted for EOF placement, token kinds, payloads, spans, and source-coordinate ordering before AST materialization.
- No source or test changes are made before the PLRM cross-check establishes a concrete gap.

## Specification references

- Adobe, *PostScript Language Reference*, Third Edition, Chapter 3, “Arrays,” “Procedures,” “Dictionaries,” and “Literal and Executable”: https://files.connor.zip/blog/resources/pdfs/adobe-postscript-language-reference.pdf
- PLRM describes `[`/`]` as array-construction operators yielding a literal array, `{`/`}` as delimiters for an executable array (procedure), and `<<`/`>>` as dictionary-construction syntax yielding a literal dictionary. The parser intentionally preserves dictionary operands in source order; validating key/value arity or executing constructor operators is outside structural parsing.

## Guardrails
- Work only on `main`.
- Keep Parser tests in `parser/parser_test.go`.
- Preserve structural dictionary operands in source order; key/value semantics belong to execution.
- Preserve the parser's configured depth limit and transactional failure behavior.
- CI #3550 remains queued for source SHA `9c36ddc9f64fd0ba62f718cd12f3444a65d68d1b`; do not claim it passed. Continue non-conflicting audit/documentation work without waiting indefinitely.
