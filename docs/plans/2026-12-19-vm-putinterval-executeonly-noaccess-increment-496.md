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
- [ ] Inspect CI and record the observed outcome.

## Validation policy
CI failures do not block the next increment. Never claim tests passed without execution evidence. For NoAccess values, public APIs intentionally prevent reading the backing content, so the test will assert error and operand preservation without bypassing encapsulation.

## Test organization
All VM operator tests remain grouped in vm/vm_test.go.
