# Increment 380 — Numeric alias delete and CopyFrom lifecycle

## Goal
Add an integration regression for the interaction between numeric key aliases, deletion/compaction, CopyFrom source normalization, reinsertion order, and subsequent alias replacement at full logical capacity.

## Checklist
- [x] Inspect existing numeric alias merge, signed-zero, delete/reinsert, and snapshot tests to identify the untested combined lifecycle.
- [x] Add one focused integration test to object/object_test.go; keep module tests consolidated.
- [x] Delete an Integer key through its equivalent Real key and verify order compaction and backing-array reuse.
- [x] Merge a legacy source snapshot containing Integer/Real aliases and verify deterministic last-value-wins behavior.
- [x] Verify the first source alias representation is retained for the appended key and destination-only order is preserved.
- [x] Verify Get and Put through either numeric representation resolve to the same entry at full capacity.
- [x] Verify a pre-delete Entries snapshot remains detached from later operations.
- [x] Keep production code unchanged.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified in this environment.
- [x] Inspect push CI: Go CI run 50381028462 and Runner Diagnostic run 50381028549 failed with empty job step lists; no test command executed, classify as runner infrastructure failure and continue.

## Scope
Test-only integration coverage for the combined numeric alias deletion, CopyFrom normalization, and reinsertion lifecycle.
