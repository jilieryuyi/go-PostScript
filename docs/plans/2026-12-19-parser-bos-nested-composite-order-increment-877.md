# Increment 877 — BOS inside nested Dictionary / Array / Procedure

- [x] Inspect current `main` and confirm Increment 876 is recorded.
- [x] Archive this incremental plan before implementation.
- [x] Add a source-level regression for a BOS sequence nested through Dictionary → Array → Procedure.
- [x] Include ordinary siblings at each enclosing level and verify the resulting AST node kinds and source order.
- [x] Verify Type 3 / Type 6 resolver callbacks occur in BOS object order and retain their distinct executable semantics.
- [x] Keep the regression adjacent to existing source-level BOS Parser tests in `parser/parser_test.go`; do not create a new test file.
- [x] Record runtime validation limitation: no local Go checkout is exposed through this GitHub editing connection; gofmt and Go tests were not executed.
- [x] CI status recorded: no workflow run for the Increment 877 commit was visible at documentation time; latest visible runs still targeted the older Increment 876 commit and failed before runner startup.

## Completion
Implementation and source assertions: complete. Runtime validation: not executed. CI: pending for this commit; latest visible older runs failed before runner startup.
