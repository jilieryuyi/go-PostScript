# Increment 1328 — Exact begin/end scope transition guard

## Review finding
The previous VM callback guard allowed any callback whose name was `begin` or `end` to mutate dictionary-stack membership without comparing the mutation shape. A caller can construct a custom `OperatorRegistry` and register callbacks under these names, so this was a bypass in the integrity guard.

## Implementation
- `begin`: allow either no membership change or exactly one appended dictionary, with all prior entries retaining pointer identity.
- `end`: allow either no membership change or exactly one removed final entry, with the remaining entries retaining pointer identity.
- Other operator names: require exact membership and identity preservation.
- Keep the existing post-callback entry validation and transaction rollback behavior.

## Regression tests
Added subtests to the existing `vm/vm_test.go`:
1. Custom `begin` replaces an existing stack entry.
2. Custom `begin` pushes two entries.
3. Custom `end` pops two entries.

Each asserts the specific integrity error, restored permanent dictionary entries, and cleared execution guard. Tests remain grouped in the existing VM test file.

## Checklist
- [x] Review name-based scope-operator exemption.
- [x] Implement exact scope-transition validation.
- [x] Add regression coverage without creating a new test file.
- [ ] Run focused VM tests and full suite.
- [ ] Verify race, fuzz, vet, formatting, and 100% Lexer/Parser statement coverage.
- [ ] Obtain current-source CI runner execution; run #3485 remains queued.

## Validation
Only source review and repository edits have been performed. No Go test, race, fuzz, vet, or coverage pass is claimed.
