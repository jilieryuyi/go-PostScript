# Increment 1906 — Userdict recovery after nested scope failure

## Goal
Verify the removable `userdict` scope can be reintroduced inside a failing execution without losing its permanent dictionary identity, and that rollback returns to the exact systemdict-only entry state.

## Scope
- Reuse the existing `vm/vm_test.go`.
- Remove userdict with `end`, preserving the protected systemdict base.
- Reintroduce the same userdict through `userdict begin` inside an execution that fails on an undefined name.
- Verify failure rollback restores the systemdict-only stack, preserves permanent dictionary metadata, and releases execution resources.
- Reuse the same interpreter to reintroduce the original userdict and complete another execution.

## Implementation
- [x] Added `TestExecuteRestoresRemovedUserDictionaryAfterNestedScopeFailure`.
- [x] Covered userdict removal, reintroduction, error rollback, permanent identity preservation, and same-interpreter recovery.
- [x] Reused `vm/vm_test.go`; no additional test file and no production code change.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and failure remediation.

## Progress
- Implementation: 100%.
- Validation: pending; no local Go execution is claimed.
- Test commit: `21c2090caa82fbc23dfc255dee85cd2085647c32`.
