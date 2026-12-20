# Increment 1276 — VM systemdict and end semantics

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3421 Race/full-suite log reports `TestEndProtectsInitializedSystemDictionary`: the test expects the first `end` to remove `userdict`, leaving only `systemdict`; a second `end` must fail with `ErrDictStackUnderflow`.
- Current `ExecutionContext.permanentDictionaryDepth` requires both `systemdict` and `userdict` to remain at stack indices 0 and 1 and returns a protected depth of 2. This contradicts the explicit test contract and prevents the standard `end` operator from removing userdict.
- The permanent invariant should protect the base `systemdict` entry while retaining the userdict pointer as context metadata; userdict can be popped from the dictionary stack and later explicitly pushed again through the `userdict` operator.
- CI #3423 (run `50571629158`, source commit `156e8fe3`) is pending/queued. This source increment may supersede that run if it remains blocked; the earlier run must not be reported as passed.

## Tasks
- [x] Archive this plan before source/test changes.
- [x] Change permanent dictionary depth validation to require the systemdict base entry and protect depth 1, while validating that systemdict/userdict metadata is complete.
- [x] Keep `userdict` as a valid dictionary object even when it is not currently on the dictionary stack.
- [x] Preserve rollback and context-identity checks in `Interpreter.Execute` (no changes to that transaction path).
- [ ] Keep regression coverage in existing `vm/vm_test.go`; no new test file.
- [ ] Run focused VM tests and full CI (Race, coverage, Fuzz, Vet); record exact results.

## Scope exclusions
- Do not change loop/repeat/stopped budget semantics in this increment.
- Do not conflate nested begin/end lookup failures with permanent-base depth until separately traced.
- Do not weaken dictionary-stack integrity validation.

## Validation
- Evidence: CI #3421 `race-test.log`, failure at `vm_test.go:6093`.
- No local Go test execution claimed.


## Implementation
- Runtime commit: `37d743703bf5a50cc14b34a06fb232bf54db9f7d`.
- Regression test commit: `52cc3d38449ef4d9962f4af20142aa360db4c138`.
- `permanentDictionaryDepth` now protects only `systemdict`; the userdict pointer remains validated as initialized metadata and can be reintroduced via `userdict begin`.
- Existing `vm/vm_test.go` now verifies removing userdict, reintroducing the same dictionary, removing it again, and rejecting removal of systemdict.
- CI validation is pending; no local Go test run is claimed.
