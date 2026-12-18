# Increment 330 — Nested-scope dictionary alias resolution

## Goal
Exercise canonical dictionary key identity across nested dictionary scopes, including nearest-match selection, undef reveal, store update, and def syntax boundaries.

## Audit
- Existing tests cover nested name shadowing and undef/store with identical LiteralName keys.
- Increment 329 covers cross-representation aliases within one dictionary and null-key failures across VM operators.
- The missing regression surface is cross-representation alias identity across multiple scopes and operator transitions.

## Scope
- Add tests only to existing vm/vm_test.go; do not create a new test file.
- Put an outer definition through StringKind and an inner shadow through NameKind/LiteralNameKind aliases.
- Verify executable-name lookup and where select the inner dictionary.
- Undef through a different alias and verify lookup reveals the outer definition.
- Store through another alias and verify it updates the nearest remaining outer entry, not the now-empty inner dictionary.
- Verify def continues to require LiteralNameKind, while store remains valid for scalar string keys.
- Keep implementation unchanged unless the tests expose a production defect.

## Checklist
- [x] Inspect existing nested-scope tests and operator semantics.
- [x] Add cross-scope name alias regression test in existing vm/vm_test.go.
- [x] Add def-vs-store key-form regression test in existing vm/vm_test.go.
- [ ] Run gofmt, focused tests, and go test ./...; not executed. Validation remains unverified.
- [x] Update this plan, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md.
- [x] Inspect CI runs; initial test commit failed with no job logs, and corrected commit currently has no associated workflow runs.

## Validation
- Alias-equivalent keys in inner and outer dictionaries shadow according to dictionary stack order.
- undef of the inner alias reveals the outer value.
- store after undef updates the nearest outer alias and does not create a new inner entry.
- def rejects non-literal names without consuming operands or mutating dictionaries.
