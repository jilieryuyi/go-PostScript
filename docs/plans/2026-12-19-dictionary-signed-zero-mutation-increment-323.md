# Increment 323 — Signed-zero aliasing across Delete and CopyFrom

## Goal
Complete the signed-zero dictionary key contract across mutation and merge operations: +0.0 and -0.0 identify the same real key for Delete and CopyFrom, while insertion order and the stored key representation remain deterministic.

## Audit
- Existing tests verify Put replacement and Get lookup through both signs of zero.
- Existing CopyFrom tests cover replacement and insertion order for ordinary keys.
- Missing focused coverage: deleting a +0.0 entry using -0.0, reinserting after deletion, and merging a -0.0 source key into a +0.0 destination key without adding a duplicate.

## Scope
- Extend existing `object/object_test.go`; no new test file.
- Assert Delete with the opposite zero sign removes the existing key.
- Reinsert using the other sign and verify lookup through both signs.
- CopyFrom a source containing -0.0 into a destination containing +0.0 alongside ordinary keys; verify one real-key entry, replacement value, stable destination insertion order, and source isolation.
- No production changes unless a regression is exposed.

## Checklist
- [x] Audit existing signed-zero Put/Get and CopyFrom ordering coverage.
- [x] Add signed-zero Delete/reinsert and CopyFrom alias tests to existing `object/object_test.go`; no new test file.
- [ ] Run gofmt, focused object tests, and `go test ./...`; not executed, runtime validation remains unverified.
- [x] Archive implementation outcome and CI diagnosis in development status and log.
- [x] Runtime validation remains unverified because runner startup is unavailable.

## Validation
Opposite-sign zero must address one logical key across Put/Get/Delete/CopyFrom. CopyFrom must not append a duplicate and must preserve destination insertion order and source contents.
