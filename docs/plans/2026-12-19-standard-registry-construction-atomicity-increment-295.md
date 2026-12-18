# Increment 295 — standard registry construction and bootstrap atomicity

## Goal
Make standard operator registration failures observable without breaking the existing constructor API, and lock down dictionary bootstrap failure atomicity.

## Audit findings
- `NewStandardOperatorRegistry` currently discards every `Register` error with `_ =`. A future duplicate or invalid built-in entry would silently produce an incomplete registry.
- `InitializeDictionaries` rejects invalid prerequisites before publishing permanent dictionaries. The insufficient-capacity and non-empty-stack rejection paths should be regression-tested.
- Existing callers rely on the no-error `NewStandardOperatorRegistry()` API; preserve source compatibility.

## Scope
- Add `NewStandardOperatorRegistryWithError() (*OperatorRegistry, error)`, using checked registrations and returning the first failure.
- Keep `NewStandardOperatorRegistry()` as a compatibility wrapper; panic with context only if the fixed built-in registry definition itself is invalid.
- Add tests for checked standard construction, expected built-in registration presence, and rejected bootstrap prerequisites leaving dictionary stack and metadata untouched.
- Keep tests in existing `vm/vm_test.go`; do not add a test file.

## Checklist
- [x] Inspect current constructor and dictionary initialization behavior.
- [x] Archive this incremental plan before implementation.
- [x] Add `NewStandardOperatorRegistryWithError` and retain the existing constructor as a compatibility wrapper that surfaces impossible built-in-definition errors.
- [x] Add standard registry completeness and bootstrap prerequisite atomicity regressions in existing `vm/vm_test.go`.
- [ ] Run gofmt, focused tests, and `go test ./...` when an executable Go runner is available.
- [x] Inspect CI workflow outcomes; both Go CI and Runner Diagnostic failed, but job logs/steps were unavailable, so the cause is not inferred.
- [x] Update development plan, status, and log.

## Validation policy
Never mark formatting or tests passed without execution evidence. CI/runner failures do not block subsequent development increments.


## Implementation record
- Added `NewStandardOperatorRegistryWithError() (*OperatorRegistry, error)`. All 88 fixed built-in registrations are checked and the first failure is returned with context.
- Preserved `NewStandardOperatorRegistry() *OperatorRegistry` for existing callers. It delegates to the checked constructor and panics only if the fixed built-in definition is invalid, rather than silently dropping registration errors.
- Added `TestStandardOperatorRegistryCheckedConstructionAndBootstrapRejections` in existing `vm/vm_test.go`: checks the 88-entry standard set and required core names, plus verifies too-small and non-empty dictionary-stack bootstrap preconditions are rejected without changing stack contents or dictionary metadata.
- No new test file and no change to the dictionary initialization algorithm.
- Constructor commit: `49c31514684ff53bc9e6f7715593b507230c7356`.
- Constructor comment commit: `61cf505b048c0f229dcdfe7b65007e73db648e8c`.
- Test commit: `665181c378d57b87d8832c466b64002efef35b18`.
- Test diagnostic cleanup: `04ccb68702b0a88844bab1d1ad45dcf9e4425f98`.

## Validation record
- gofmt, focused tests, and `go test ./...` have not been executed; no passing result is claimed.
- Push workflows were returned for the test commit: Go CI and Runner Diagnostic both concluded failure. Their job log download returned 404 and step summaries were empty, so the underlying failure cause could not be established from available evidence.
- CI failure does not block the next development increment.
