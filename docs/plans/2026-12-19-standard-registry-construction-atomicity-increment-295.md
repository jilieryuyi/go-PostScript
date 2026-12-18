# Increment 295 — standard registry construction and bootstrap atomicity

## Goal
Make standard operator registration failures observable without breaking the existing constructor API, and lock down dictionary bootstrap failure atomicity.

## Audit findings
- `NewStandardOperatorRegistry` currently discards every `Register` error with `_ =`. A future duplicate or invalid built-in entry would silently produce an incomplete registry.
- `InitializeDictionaries` constructs dictionaries locally and publishes stack entries/metadata only at the end. Its current malformed-registry failure path should be explicitly regression-tested.
- Existing callers rely on the no-error `NewStandardOperatorRegistry()` API; preserve source compatibility.

## Scope
- Add `NewStandardOperatorRegistryWithError() (*OperatorRegistry, error)`, using checked registrations and returning the first failure.
- Keep `NewStandardOperatorRegistry()` as a compatibility wrapper; panic with context only if the fixed built-in registry definition itself is invalid.
- Add tests for checked standard construction, expected built-in registration presence, and malformed registry initialization leaving dictionary stack and metadata untouched.
- Keep tests in existing `vm/vm_test.go`; do not add a test file.

## Checklist
- [x] Inspect current constructor and dictionary initialization behavior.
- [x] Archive this incremental plan before implementation.
- [ ] Add checked standard registry constructor and compatibility wrapper.
- [ ] Add standard registry completeness and bootstrap atomicity regressions.
- [ ] Run gofmt, focused tests, and `go test ./...` when an executable Go runner is available.
- [ ] Inspect CI workflow outcomes.
- [ ] Update development plan, status, and log.

## Validation policy
Never mark formatting or tests passed without execution evidence. CI/runner failures do not block subsequent development increments.
