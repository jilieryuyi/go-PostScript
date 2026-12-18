# Increment 335 — Dictionary CRUD key consistency

## Goal
Verify that Put, Get, Delete, and CopyFrom apply the same canonical dictionary-key identity and preserve insertion-order semantics.

## Scope
- Extend existing `object/object_test.go` only; do not create a separate test file.
- Exercise string/name/encoded-name aliases through insert, replace, lookup, delete, and reinsert.
- Exercise integer/real aliases through replacement, lookup, and deletion.
- Verify CopyFrom merges source aliases into destination entries rather than creating duplicates.
- Verify destination insertion order and canonical key representation remain stable on replacement/copy.

## Checklist
- [x] Audit Dictionary Put/Get/Delete/CopyFrom and canonicalization paths.
- [x] Add CRUD cross-operation consistency coverage to existing object test file.
- [x] Add CopyFrom alias merge and insertion-order assertions.
- [ ] Run gofmt, focused object tests, and `go test ./...`; execution evidence not yet available.
- [x] Archive this incremental plan and update cumulative plan/status/log on main.

## Validation
Source changes are committed. Runtime validation remains unverified until Go commands complete successfully.
