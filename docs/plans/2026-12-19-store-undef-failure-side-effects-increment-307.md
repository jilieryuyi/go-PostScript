# Increment 307 — Store and undef side effects across Execute failure

## Goal
Extend the dictionary-content failure contract beyond `def`: verify that completed `store` updates and `undef` deletions remain committed when a later object in the same Execute fails.

## Audit
- Existing operator tests cover nearest-definition replacement for `store` and direct dictionary deletion for `undef`.
- Increment 306 covers persistence of a completed `def` after a later undefined-name error.
- No regression currently joins `store`/`undef` with Execute-level failure cleanup and interpreter reuse.

## Scope
- Add one table/subtest-oriented regression to existing `vm/vm_test.go`; do not create a new test file.
- Store case: update an existing permanent userdict entry, then fail on an undefined executable name; verify the updated value persists and resolves on a later Execute.
- Undef case: delete an existing userdict entry, then fail on an undefined executable name; verify the deletion persists and later lookup still reports `ErrUndefinedName`.
- In both cases verify dictionary-stack entry identities, permanent dictionary metadata, empty operand/execution stacks, and context cleanup.
- No production change unless the regression exposes a semantic inconsistency.

## Checklist
- [x] Audit existing store, undef, and Execute failure coverage.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestExecuteFailurePreservesCompletedStoreAndUndefEffects` to existing `vm/vm_test.go`.
- [ ] Run gofmt, focused VM test, and `go test ./...` if execution is available; otherwise keep validation explicitly unverified.
- [x] Inspect GitHub Actions: Go CI run 50358329655 and Runner Diagnostic run 50358329817 both failed; jobs returned `steps: null`, log downloads returned HTTP 404 BlobNotFound, and no test output is available. CI failure is non-blocking.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The regression distinguishes dictionary-stack rollback from dictionary-content rollback for replacement and deletion operations, not only new definitions.


## CI follow-up
- Go CI run 50358329655 and Runner Diagnostic run 50358329817 both concluded `failure`.
- Jobs 155353473780 and 155353473269 returned `steps: null`; log downloads returned HTTP 404 BlobNotFound. No test output is available and failure cause is unknown.
- Local gofmt, focused VM test, and `go test ./...` remain unexecuted/unverified.
