# Increment 1567 — ReadOnly composite get semantics

## Finding
The VM already rejects get on ExecuteOnly and NoAccess composites and permits ReadOnly dictionary get. Add explicit positive coverage that arrays and strings remain readable under ReadOnly access.

## Change
- Add paired ReadOnly array and string get cases to the existing vm/vm_test.go.
- Verify returned values and successful operand consumption.
- Do not add a new test file or alter production behavior.

## Acceptance
- [x] Add the paired regression cases.
- [ ] Hosted gofmt and complete CI validation.
