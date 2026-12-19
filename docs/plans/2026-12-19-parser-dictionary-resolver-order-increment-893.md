# Increment 893 — Resolver order across dictionary BOS operands

- [x] Re-read current `main`, Parser implementation, and adjacent dictionary/BOS regressions.
- [x] Archive this plan before implementation.
- [x] Added a focused regression with separate Type 3 and Type 6 BOS operands in dictionary key/value positions.
- [x] Asserted Resolver call order follows dictionary source order across the two envelopes.
- [x] Asserted Type 3 resolves to executable Name and Type 6 to non-executable ImmediatelyEvaluatedName.
- [x] Asserted dictionary operand structure and following ASCII literal-name sibling remain intact.
- [x] Kept the regression in `parser/parser_test.go`.
- [ ] Update this plan, status, total plan, and development log.
- [x] Inspected push workflow lookup; no workflow runs were returned.
- [ ] Do not claim runtime validation unless actually run.

## Completion
Implementation: source regression committed. Runtime validation: pending. CI: no workflow runs returned.
