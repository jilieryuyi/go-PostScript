# Increment 315 — ReadOnly nested dictionary store failure isolation

## Goal
Validate the integrated VM behavior when a ReadOnly inner dictionary shadows a writable outer definition and a PostScript `store` attempts to update the shadowing entry.

## Audit
- Existing tests cover nested lookup/load/where/store success, scope shadowing, ReadOnly operator rejection, and dictionary-stack rollback on Execute errors.
- The combined boundary is not explicit: a ReadOnly inner dictionary must remain the nearest visible definition; a failed `store` must not fall through and mutate the writable outer dictionary.
- The failed execution must restore the dictionary stack to its entry state, while retaining the operator's unconsumed operands according to current operator atomicity semantics.

## Scope
- Add one integration test to existing `vm/vm_test.go`; no new test file.
- Seed userdict with an outer value and a nested ReadOnly dictionary with the same key and a different value.
- Execute `begin`, executable-name lookup, then `store` of a replacement value.
- Assert store fails, the inner and outer values are unchanged, the dictionary stack is restored, and failed store operands remain.
- Reuse the interpreter to prove the outer definition is visible after rollback.
- No production changes unless a concrete regression is exposed.

## Checklist
- [x] Audit existing nested-scope, ReadOnly access, store atomicity, and Execute rollback coverage.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestInterpreterReadOnlyShadowedStoreFailsWithoutOuterFallback` to existing `vm/vm_test.go`; no new test file. to `vm/vm_test.go`.
- [ ] Run gofmt, focused VM test, and `go test ./...`; not executed in this session, so runtime validation remains unverified.
- [x] CI follow-up for test commit `fb84ddd3`: Go CI run `50361485575` and Runner Diagnostic run `50361485580` both failed; jobs `155364399026` and `155364399472` returned empty `steps: []`. No test command ran and no test output exists; classify as runner/job startup infrastructure failure, not a code-test failure.
- [ ] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The test must prove that ReadOnly shadowing is respected, failed store is atomic, outer scope is not mutated, stack rollback is correct, and the interpreter can be reused.
