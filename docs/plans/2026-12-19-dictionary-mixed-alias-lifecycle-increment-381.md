# Increment 381 — Mixed dictionary key-alias lifecycle and order

## Goal
Exercise name/string and integer/real aliases together through CopyFrom, Delete, reinsertion, and lookup. Verify existing destination key representations and positions survive replacement, newly copied keys are canonicalized and appended, deleted keys reinsert at the tail, and Entries snapshots remain detached.

## Checklist
- [x] Inspect existing string/name alias, numeric alias, delete/reinsert, CopyFrom ordering, and snapshot tests to isolate the missing cross-family integration.
- [x] Add a single combined regression test to object/object_test.go; keep tests grouped in the existing module test file.
- [x] Verify CopyFrom replaces existing values in place without changing destination key representation.
- [x] Verify a new String key from source is stored as a canonical LiteralName and appended after destination-only entries.
- [x] Delete the name and numeric entries using equivalent alternate key representations.
- [x] Reinsert through ImmediateName and Integer representations and verify both entries move to the tail.
- [x] Verify all string/name and integer/real aliases resolve to the reinserted values at full capacity.
- [x] Verify the pre-operation Entries snapshot remains unchanged.
- [x] Keep production code unchanged and avoid creating helper test files.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified in this environment.
- [x] Inspect push CI: Runner Diagnostic run 50381314054 and Go CI run 50381314117 failed with empty job step lists; no test command executed, classify as runner infrastructure failure and continue.

## Scope
Test-only integration coverage across two key-equivalence families and the combined CopyFrom/delete/reinsert ordering lifecycle.
