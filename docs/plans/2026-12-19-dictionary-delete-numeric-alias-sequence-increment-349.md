# Increment 349 — Dictionary Delete after interleaved numeric alias updates

## Goal
Exercise repeated Integer/Real alias replacement and deletion in one ordered dictionary, proving Put/Get/Delete agree on canonical numeric identity across an interleaved mutation sequence.

## Checklist
- [x] Add one focused sequence test to existing `object/object_test.go`; no new test file.
- [x] Insert Integer and Real aliases for multiple exact positive/negative integers and verify replacements do not create duplicate entries.
- [x] Interleave unrelated name keys and adjacent non-alias numeric keys; verify insertion order is stable on replacement.
- [x] Delete aliases using the opposite numeric Object kind and verify the returned latest value.
- [x] Reinsert a deleted alias and verify it appends as a new entry without disturbing survivors.
- [x] Cross-check Get through both Integer and Real aliases after each relevant mutation.
- [ ] Run gofmt, focused tests, and `go test ./...` if a runnable environment is available; otherwise record validation as unverified.
- [ ] Append this increment to development status and log without removing prior history.

## Scope
Test-only increment; no production changes expected. CI infrastructure failures do not block development.
