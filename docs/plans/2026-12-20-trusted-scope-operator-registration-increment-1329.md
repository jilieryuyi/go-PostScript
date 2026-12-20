# Increment 1329 — Trusted scope-operator registration

## Review finding
Increment 1328 validated the shape of begin/end mutations but still authorized any callback with those names to perform one append/pop. A custom registry callback could therefore mimic a valid stack transition without being the core PostScript operator.

## Implementation
- Add explicit trusted scope-operator metadata to `OperatorRegistry`.
- Register the standard `operatorBegin` and `operatorEnd` functions through the internal trusted-registration method.
- During execution, allow one-step stack transitions only when the registry marks that operator name as trusted.
- Custom registries that register `begin` or `end` remain ordinary extension callbacks and cannot mutate stack membership.

## Regression tests
Extend the existing `TestExecuteRejectsMalformedBeginEndScopeMutations` in `vm/vm_test.go` with:
1. Custom begin pushes exactly one dictionary.
2. Custom end pops exactly one dictionary.
Existing replacement and multi-entry mutation cases remain.

## Checklist
- [x] Add trusted scope-operator metadata.
- [x] Mark only standard begin/end implementations trusted.
- [x] Use metadata in VM execution integrity checks.
- [x] Add custom-registry single-step regression cases.
- [ ] Run focused VM tests and full suite.
- [ ] Verify race, fuzz, vet, formatting, and 100% Lexer/Parser statement coverage.
- [ ] Obtain current-source CI execution; prior run #3486 was queued.

## Validation
Repository changes committed; no Go test or CI pass is claimed.
