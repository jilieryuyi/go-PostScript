# Increment 284 — unify permanent dictionary-stack invariants

## Goal
Centralize permanent dictionary-stack validation so `end` and `cleardictstack` enforce the same invariant and never pop or erase a damaged permanent base.

## Audit findings
- `ExecutionContext` stores systemdict/userdict identities separately from the dictionary stack.
- `operatorEnd` currently computes permanent depth from non-nil pointers but does not verify that the corresponding stack entries still match those pointers.
- `operatorClearDictStack` validates identities independently, with slightly different partial-initialization behavior.
- The initialized runtime currently has exactly two permanent dictionaries; do not add globaldict or a LanguageLevel switch in this increment.

## Scope
- Add one ExecutionContext helper that validates the permanent dictionary metadata as an all-or-nothing pair and verifies stack positions 0 and 1 by pointer identity.
- Use the helper in both `end` and `cleardictstack`.
- Preserve custom/uninitialized contexts with no permanent metadata.
- Ensure a partial metadata pair or corrupted/missing permanent stack entry fails before any stack mutation.
- Add tests for end on a corrupted systemdict/userdict base, clear on partial metadata, and consistent behavior with a valid initialized base.
- Keep all tests in `vm/vm_test.go`.

## Checklist
- [x] Audit existing metadata and duplicated operator checks.
- [x] Implement shared permanent-base validation helper.
- [x] Refactor `end` and `cleardictstack` to use it.
- [x] Add regression tests for partial/corrupted permanent metadata and atomicity.
- [x] Archive status and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; no local execution output is available.
- [ ] Inspect CI steps; runner failures remain non-blocking.

## Validation policy
Do not claim test success without actual execution output. Empty GitHub Actions job steps are infrastructure failures, not test results.
