# Increment 520 — Store effects after a later execution failure

## Goal
Cover the `store` operator's persistent dictionary mutations when a later operator in the same program fails.

## Checklist
- [x] Inspect `operatorStore` and Execute's deferred rollback boundary.
- [x] Add table-driven tests to existing `vm/vm_test.go` for storing an absent key and replacing an existing key.
- [x] Execute `/key 520 store` followed by a sentinel-failing operator.
- [x] Assert dictionary-stack identity and entries are restored, while the dictionary object retains the store result.
- [x] Keep tests grouped in the existing VM test file; no new test file.
- [x] No production change.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [ ] Record CI outcome after the source commit.

## Findings
- `operatorStore` resolves the nearest dictionary containing the key, or falls back to the current dictionary if absent, then calls `Dictionary.Put`.
- Execute's rollback restores dictionary-stack structure, not dictionary object contents.
- Thus both a new `store` binding and a replacement survive a later operator error. This is current behavior, not a new transaction guarantee.

## Implementation
- Added `TestExecuteStoreMutationSurvivesLaterOperatorFailure` with absent-key and existing-key subtests.
- Source commit: `3977aad433ceb30044a55874faf338b5f83454ac`.
- Local formatting and Go tests: not executed; no passing result is claimed.
- CI: pending.
