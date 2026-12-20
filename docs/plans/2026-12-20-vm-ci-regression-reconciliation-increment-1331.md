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
- [x] Correct the identified VM test fixtures/assertion order in existing `vm/vm_test.go`: repeat count/procedure ordering, operand pop order, budget boundaries, marker-removal assertions, and custom-registry lookup keys.
- [x] Reconcile the clear-dictionary, repeated-reference, and mixed-scope tests with the systemdict-only protected base.
- [ ] Update callback-mutation tests to assert the established integrity error and rollback behavior.
- [ ] Confirm gofmt and vet now pass on run #3493; #3491 exposed field alignment and an invalid `ExecutionStack.At` test call, both corrected in `24678690`.
- [ ] Run focused VM tests and full CI; inspect the next diagnostic artifact.
- [x] Address additional evidence-backed VM test contract mismatches: canonical-name result indices, unknown encoded-name error behavior, copy-result stack retention, and noaccess-array operand preservation.
- [ ] Address remaining VM failures based on exact evidence; do not weaken runtime integrity checks.
- [ ] Keep all VM tests in `vm/vm_test.go`; no one-test-per-file fragmentation.

## Implementation update
- Registered core `cleardictstack` as a trusted scope operator and added a strict transition rule: it may only shrink the dictionary stack to a valid permanent depth while preserving the exact retained prefix.
- Added a private initialized-userdict identity to `ExecutionContext`; `permanentDictionaryDepth` now detects replacement of the exported `UserDictionary` metadata even after userdict has been popped from the dictionary stack.
- Corrected VM test fixtures for PostScript repeat operand order, operand-stack result order, execution-budget boundaries, marker-removal expectations, and systemdict lookup in tests using custom registries.
- Updated clear-dictionary expectations to preserve systemdict only, consistent with increment 1276. Related tests remain in `vm/vm_test.go`.
- Source commit: `a78de995fcf84824084731f8b6d00fa75d0c0bd3`; formatting follow-up: `0689a43d0f76036ca0e356044db6dd3fc4fdde08`; test-contract updates: `0ba80e16f6978156eb6793464831fe60df38aa01`, `d7efde91d828744fc39d8fec749dce989d2a538d`.

## Validation
Current-source gofmt, Lexer/Parser 100.0% statement coverage, three fuzz jobs, and vet passed in run #3487. Full tests and race job failed because tests failed. New code commits have triggered subsequent CI runs, but the newest run #3491 is pending/queued with no executed validation result yet. No full-suite or race pass is claimed.
