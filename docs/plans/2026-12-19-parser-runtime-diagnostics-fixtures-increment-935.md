# Increment 935 — Parser runtime diagnostic fixture alignment

## Goal
Remove test-fixture failures that occur before the intended Parser diagnostic is reached, while preserving strict token source-span validation.

## Scope
- Keep tests grouped in `parser/parser_test.go`.
- Give synthetic tokens valid source spans in mismatched-closer and parser precondition fixtures.
- Align unknown-token diagnostic expectations with the stable error message format.
- Do not weaken production source-span validation merely to accommodate incomplete fixtures.
- Re-run CI and use the resulting failure list to choose the next narrow repair.

## Checklist
- [x] Review latest CI #2870 / Runner Diagnostic #2484: formatting passes; test suite and 100% coverage gate fail.
- [ ] Repair synthetic token spans in the targeted parser diagnostic fixtures.
- [ ] Align unknown-token error expectations.
- [ ] Update development plan, status, log, and this plan.
- [ ] Check CI; failures do not block further development.

## Validation
Latest CI reports Lexer statement coverage 99.4% and Parser statement coverage 0.0%. Do not claim the Parser coverage target is met until measured at 100%.
