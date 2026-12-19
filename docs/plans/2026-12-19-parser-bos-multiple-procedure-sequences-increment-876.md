# Increment 876 — Multiple BOS sequences inside one Procedure

- [x] Inspect the latest `main` state and continue from Increment 875.
- [x] Prepare this incremental plan before implementation.
- [x] Extend the existing grouped Parser regression to place two BOS sequences inside one source-level Procedure, separated by ordinary operands.
- [x] Assert depth-first Resolver callback order across both sequences and preserve Type 3/Type 6 name semantics.
- [x] Assert the Procedure AST keeps both BOS arrays as separate ordered children and retains surrounding operands.
- [x] Keep all coverage in `parser/parser_test.go`; do not add a test file.
- [x] Runtime validation limitation recorded: this GitHub-only editing connection has no repository checkout, so `gofmt`, focused Parser tests, and `go test ./...` were not executed; no passing result is claimed.
- [x] CI recorded: Go CI run `50476081374` and Runner Diagnostic run `50476081351` both failed for test commit `c369f27a1e8fb535ea566940408a4b305127c713`. Both jobs reported `steps=[]` and `runner_id=0`; no test output or actionable root cause was exposed. This is not evidence of a code-test failure or pass.

## Completion
Implementation and source-level assertions: complete. Runtime validation: not executed. CI: failed before runner/job steps; root cause unknown.
