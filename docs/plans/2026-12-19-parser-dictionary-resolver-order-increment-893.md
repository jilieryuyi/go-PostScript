# Increment 893 — Resolver order across dictionary BOS operands

- [x] Re-read current `main`, Parser implementation, and adjacent dictionary/BOS regressions.
- [x] Archive this plan before implementation.
- [ ] Add a focused regression with separate Type 3 and Type 6 BOS operands in dictionary key/value positions.
- [ ] Assert Resolver call order follows dictionary source order across the two envelopes.
- [ ] Assert Type 3 resolves to executable Name and Type 6 to non-executable ImmediatelyEvaluatedName.
- [ ] Assert dictionary structure and following ASCII sibling remain intact.
- [ ] Keep the test in `parser/parser_test.go`.
- [ ] Update this plan, status, total plan, and development log.
- [ ] Inspect CI without allowing missing/failing CI infrastructure to block progress.
- [ ] Do not claim runtime validation unless actually run.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
