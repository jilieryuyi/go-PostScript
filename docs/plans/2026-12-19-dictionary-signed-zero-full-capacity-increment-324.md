# Increment 324 — Signed-zero key identity and full-capacity CopyFrom

## Goal
Lock down the representation and capacity invariants when CopyFrom merges numerically equal signed-zero keys.

## Audit
- Increment 323 covers -0.0 deleting +0.0 and merging source -0.0 into destination +0.0.
- The existing merge test checks numerical zero equality but does not inspect the IEEE-754 sign bit of the retained destination key.
- It also has spare capacity, so it does not prove that an alias replacement consumes zero additional slots.

## Scope
- Extend existing `object/object_test.go`; do not create another test file.
- Add table-driven cases for destination +0.0/source -0.0 and destination -0.0/source +0.0.
- Fill destination to capacity before CopyFrom; a source containing only the opposite-sign zero alias must still merge successfully.
- Verify one entry remains, its original destination key sign bit is preserved, its value is replaced, and insertion order is unchanged.
- No production changes unless a regression is exposed.

## Checklist
- [x] Audit signed-zero CopyFrom coverage and identify missing sign-bit/capacity assertions.
- [x] Add `TestDictionaryCopyFromSignedZeroAliasPreservesKeySignAtCapacity` to existing `object/object_test.go`; no new test file.
- [ ] Run gofmt, focused object tests, and `go test ./...`; not executed, runtime validation remains unverified.
- [x] Archive implementation outcome and CI diagnosis in development status and log.
- [x] Record current CI runner startup failure; runtime validation remains unverified and development continues.

## Validation
CopyFrom must recognize +0.0 and -0.0 as one logical key, replace the value without consuming capacity, preserve destination insertion order, and retain the destination's original IEEE-754 zero sign representation.
