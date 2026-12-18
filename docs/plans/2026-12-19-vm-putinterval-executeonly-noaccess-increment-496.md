# Increment 496 — putinterval ExecuteOnly/NoAccess access boundaries

## Goal
Cover restricted source and destination access modes for Array and String putinterval operands, preserving the operand stack on every failure.

## Scope
- Test ExecuteOnly and NoAccess Array sources and String sources.
- Test ExecuteOnly and NoAccess Array destinations and String destinations.
- Use valid operand kinds and in-range offsets so access restrictions are the cause.
- Verify the three operands remain on the stack after failure.
- Verify backing content remains unchanged wherever the access API still permits inspection.
- Keep tests in the existing vm/vm_test.go; no new test file.

## Checklist
- [x] Inspect runtimeArray, runtimeString, Array.Values, String.Bytes and mutation access checks.
- [x] Add table-driven access-mode tests for Array and String.
- [ ] Run gofmt and focused go test ./vm.
- [ ] Run go test ./....
- [x] Inspect CI and record the observed outcome.

## CI follow-up
- Go CI Run `50410753730` and Runner Diagnostic Run `50410752319` both failed for test commit `faf393e7`.
- Both jobs returned `steps=null`; both job-log downloads returned `BlobNotFound`. The underlying test/build failure cannot be identified from available runner data.
- Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed; no test pass is claimed.

## Validation policy
CI failures do not block the next increment. Never claim tests passed without execution evidence. For NoAccess values, public APIs intentionally prevent reading the backing content, so the test will assert error and operand preservation without bypassing encapsulation.

## Test organization
All VM operator tests remain grouped in vm/vm_test.go.
