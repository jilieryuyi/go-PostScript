# Increment 3643 — VM composite mismatched-closing delimiter matrix

- [x] Audit the existing incomplete-composite atomicity cases.
- [x] Extend the same table to cover all six mismatched pairs among Array, Procedure, and Dictionary delimiters.
- [x] Retain malformed non-composite delimiter and unterminated-input cases in the same regression test.
- [x] Assert each malformed input returns an error, preserves the original file operand, and closes the file exactly once.
- [x] Reuse `vm/vm_test.go`; no new test file and no production change.
- [x] User reports `go test ./... -json -timeout=300s` passed completely on current main; CI ignored.
- [x] User reports `go test ./... -json -timeout=300s` passed completely on current main.
- **Status: VERIFIED / 100%. CI ignored.**
