# Increment 386 — VM known/where with encoded system-name aliases

## Goal
Verify that the VM dictionary membership operator `known` and dictionary-stack search operator `where` use the same resolved identity rules for EncodedName keys as the object Dictionary layer.

## Audit
- Existing VM tests cover ordinary name aliases, numeric aliases, null-key rejection, access permissions, and nearest-scope behavior.
- Increment 385 covers EncodedName aliases through the VM `copy` operator.
- The remaining integration gap is direct `known` and nested-scope `where` behavior for literal/executable EncodedName forms, ordinary canonical names, distinct system-name indices, and unknown encoded indices.

## Scope
- Add one combined regression to the existing `vm/vm_test.go`; do not create a new test file.
- Use PLRM system-name indices 42 (`currentshared`) and 75 (`get`), plus an unknown index for negative lookup.
- Place index 42 in both outer and inner dictionaries to verify nearest-scope shadowing; place index 75 only in outer to verify identity independence.
- Exercise `known` and `where` using literal/executable EncodedName representations and ordinary LiteralName keys.
- Verify missing `known` and `where` results are false.
- No production changes unless a regression is exposed.

## Checklist
- [x] Inspect current main HEAD, existing known/where tests, access checks, and EncodedName integration coverage.
- [x] Add one integration test to `vm/vm_test.go`; keep tests grouped in the existing VM test file.
- [x] Cover same-index encoded aliases and canonical-name lookup for `known`.
- [x] Cover nearest-scope resolution and distinct-index lookup for `where`.
- [x] Cover absent dictionary key and unknown encoded index negative results.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; repository connector does not provide a test runner, so validation remains unverified.
- [x] Update the cumulative plan, status, log, and standalone increment archive.
- [ ] Inspect push CI; infrastructure failures remain non-blocking.

## Validation targets
- Index 42 resolves to inner for all three lookup representations when both scopes contain it.
- Index 75 resolves to outer for all three lookup representations.
- `known` returns true for existing aliases and false for absent encoded identity.
- `where` returns false for an unknown encoded index.
- No new test file and no production-code changes.
