# Increment 1331 — Reconcile VM CI regressions by contract

## CI evidence
- Current-source Go CI run #3487 / 50582411346 checked out source HEAD `ffb39d07d260fd9ef508246d99bc5d4ff64351b5`.
- Passed: runner setup, gofmt, Lexer coverage, Parser coverage, the 100.0% Lexer/Parser coverage enforcement gate, all three fuzz jobs, and `go vet`.
- Failed: `go test ./...` and the race-suite invocation. The race log contains the same failing tests and no `WARNING: DATA RACE` report; treat this as test failures, not evidence of a data race.
- Failing packages: Parser and VM. Lexer and Object pass.
- Diagnostic artifact `go-ci-diagnostics-3487.zip` was downloaded and inspected. Detailed failures are captured below and must be fixed or explicitly reconciled with the documented contract.

## Parser failure clusters
1. Parse API/error-state and diagnostic contracts: end-to-end unsupported binary token classification; cursor state for preflight versus runtime failures; cached failure/resolver invocation behavior; changed array-reference diagnostic wording.
2. BOS snapshot/aliasing: nested cyclic BOS graph clones lose transitive overlap for zero-length byte and `[]any` views; resolver mutation cases reject payloads unexpectedly.
3. Resolver parity: public API and explicit pipeline AST comparison includes separately cloned BOS pointer identities; failure behavior and resolver side-effect expectations diverge.
4. Source positions: opaque BOS payload newlines are not reflected consistently in BOS end and adjacent token positions.

## VM failure clusters
1. Control scheduling/budget test contracts: loop/repeat/stopped budgets do not line up with the number of ticks required; two repeat/stopped fixtures place operands in the wrong PostScript order; initial scheduling fixture reuses the interpreter-owned execution stack as the context's previous stack.
2. Execution-marker tests: a marker is popped and then the test attempts to remove it a second time; candidate-kind removal expectations need to distinguish preserved entries below the selected marker.
3. Dictionary-stack base semantics: increment 1276 intentionally protects only systemdict, but several older tests still expect systemdict+userdict as a two-entry permanent base. Reconcile those tests with the archived contract; separately preserve checks for corrupted metadata.
4. Callback integrity/error precedence: tests that deliberately mutate dictionary-stack membership from extension callbacks still expect later errors, although increment 1326 now rejects that mutation at the callback boundary. Preserve rollback and callback-error priority.
5. Remaining VM behavior: nested dictionary lookup ordering, execstack snapshot ordering, encoded system-name index coverage, composite access/capacity, and dictionary rollback lookup must be individually traced before changing production code.

## Checklist
- [x] Retrieve and inspect current-source CI diagnostic artifact.
- [x] Confirm gofmt and 100.0% Lexer/Parser coverage gates passed on the current source.
- [x] Confirm all three fuzz jobs and vet passed on the current source.
- [x] Confirm race job failed from test failures; no race warning was present.
- [x] Archive this plan before making VM changes.
- [ ] Correct the clearly invalid VM test fixtures/assertion order in existing `vm/vm_test.go`.
- [ ] Reconcile tests that conflict with documented systemdict-only permanent-base semantics.
- [ ] Update callback-mutation tests to assert the established integrity error and rollback behavior.
- [ ] Run focused VM tests and full CI; inspect the next diagnostic artifact.
- [ ] Address remaining VM failures based on exact evidence; do not weaken runtime integrity checks.
- [ ] Keep all VM tests in `vm/vm_test.go`; no one-test-per-file fragmentation.

## Validation
Current-source gofmt, Lexer/Parser 100.0% statement coverage, three fuzz jobs, and vet passed in run #3487. Full tests and race job failed because tests failed. No full-suite or race pass is claimed.
