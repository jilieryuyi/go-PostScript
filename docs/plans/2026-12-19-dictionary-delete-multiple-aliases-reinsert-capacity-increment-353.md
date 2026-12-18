# Increment 353 — Multiple numeric aliases, delete/reinsert, and capacity boundaries

## Goal
Exercise several distinct numeric dictionary identities in one sequence, combining alias updates, multiple deletions, reverse-order reinsertion, full-capacity rejection, and subsequent capacity reuse.

## Checklist
- [ ] Add one focused test to existing `object/object_test.go`; no new test file.
- [ ] Fill a fixed-capacity dictionary with several numeric keys and nonnumeric sentinels.
- [ ] Delete multiple numeric keys through alternate Integer/Real representations before reinserting either.
- [ ] Update a surviving numeric key through its alias and verify its insertion position is unchanged.
- [ ] Reinsert deleted keys in reverse order; verify exact entry order and alias lookups.
- [ ] Verify a new distinct key is rejected at capacity without mutating entries, length, or capacity.
- [ ] Delete another key and verify a new alias insertion reuses the released logical capacity.
- [ ] Run gofmt, focused tests, and `go test ./...` when an executable environment is available; otherwise record validation as unverified.
- [ ] Append increment status and log without overwriting history.

## Scope
Test-only increment. CI runner/log failures do not block development.
