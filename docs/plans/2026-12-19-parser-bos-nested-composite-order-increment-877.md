# Increment 877 — BOS inside nested Dictionary / Array / Procedure

- [x] Inspect current `main` and confirm Increment 876 is recorded.
- [x] Archive this incremental plan before implementation.
- [ ] Add a source-level regression for a BOS sequence nested through Dictionary → Array → Procedure.
- [ ] Include ordinary siblings at each enclosing level and verify the resulting AST node kinds and source order.
- [ ] Verify Type 3 / Type 6 resolver callbacks occur in BOS object order and retain their distinct executable semantics.
- [ ] Keep the regression adjacent to existing source-level BOS Parser tests in `parser/parser_test.go`; do not create a new test file.
- [ ] Record runtime validation honestly; this GitHub editing connection does not expose a local Go checkout.
- [ ] Record CI independently; runner failures do not block the next increment.

## Completion
Implementation and source assertions: pending. Runtime validation: pending. CI: pending.
