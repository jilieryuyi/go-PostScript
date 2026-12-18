# Increment 495 — putinterval read-only destination atomicity

## Goal
Verify that PostScript `putinterval` rejects read-only composite destinations without consuming operands or mutating backing storage.

## Scope
- Cover a managed read-only Array destination and a read-only String destination.
- Use valid source operands and an in-range start index so the access restriction is the decisive failure.
- Assert the complete operand stack remains unchanged.
- Assert all destination bytes/values remain unchanged.
- Add the cases to the existing `vm/vm_test.go`; do not create a new test file.

## Checklist
- [x] Inspect Array/String access semantics and the current putinterval implementation.
- [x] Confirm Array rejects non-writable access before writes and String.Put rejects writes.
- [ ] Add focused read-only destination atomicity tests.
- [ ] Run gofmt and focused `go test ./vm`.
- [ ] Run `go test ./...`.
- [ ] Inspect CI and record observed result.

## Validation policy
CI failures do not block the next development increment. Do not claim local tests passed unless they were actually executed. If hosted runners fail before producing steps/logs, record the limitation and continue.

## Test organization
All VM operator tests remain grouped in `vm/vm_test.go`.
