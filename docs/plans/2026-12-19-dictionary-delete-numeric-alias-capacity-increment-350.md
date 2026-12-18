# Increment 350 — Dictionary Delete numeric aliases and capacity reuse

## Goal
Verify numeric alias deletion preserves fixed capacity and backing-array reuse across repeated delete/reinsert cycles, including deleting first, middle, and last entries through alternate Integer/Real key representations.

## Checklist
- [ ] Add one focused test to existing `object/object_test.go`; no new test file.
- [ ] Fill a fixed-capacity dictionary with numeric aliases and unrelated sentinel keys.
- [ ] Delete first, middle, and last numeric entries through opposite numeric Object kinds; verify latest values and survivor order after each deletion.
- [ ] Verify capacity and backing-array identity remain unchanged throughout deletion.
- [ ] Reinsert aliases into freed slots and verify append order, no allocation, and correct Integer/Real Get behavior.
- [ ] Verify repeated deletion of already-deleted aliases returns zero Object/false/nil and leaves entries/capacity/backing storage unchanged.
- [ ] Run gofmt, focused tests, and `go test ./...` if a runnable environment is available; otherwise record validation as unverified.
- [ ] Append this increment to development status and log without removing prior history.

## Scope
Test-only increment; no production changes expected. CI runner/log infrastructure failures do not block development.
