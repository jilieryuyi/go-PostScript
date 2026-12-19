# Increment 531 — ExecuteOnly execution and NoAccess boundaries

## Goal
Verify that ExecuteOnly composites remain executable while ordinary content reads are denied, and that NoAccess composites cannot be executed. Cover pointer-backed arrays and strings through the interpreter execution path.

## Inspection findings
- Array.ExecutableValues and String.ExecutableBytes explicitly allow ExecuteOnly and reject NoAccess.
- Array.Values and String.Bytes/Text reject ExecuteOnly and NoAccess.
- scheduleObject uses ExecutableValues for executable runtime arrays.
- operatorExec uses ExecutableBytes for executable strings.
- Existing test TestArrayConstructionInitializesNullAndLengthIgnoresReadAccess intentionally confirms that array length metadata remains available for ExecuteOnly; preserve this established behavior rather than changing length semantics.

## Checklist
- [ ] Verify ExecuteOnly array content cannot be read with Values but can be scheduled and executed by the interpreter.
- [ ] Verify NoAccess array cannot be executed and does not silently expose its elements.
- [ ] Verify ExecuteOnly string cannot be read with Bytes/Text but can be executed by exec.
- [ ] Verify NoAccess string cannot be executed and the failed exec preserves its operand.
- [ ] Keep tests in existing vm/vm_test.go; do not add test files.
- [ ] Run gofmt, go test ./vm, and go test ./... if an executable Go environment is available; do not claim unrun tests passed.
- [ ] Check CI and record actual status; CI failures do not block further increments.
- [ ] Update development plan index, status, and log.

## Validation policy
Only commands actually executed may be marked passed. Record unavailable local execution and CI diagnostics explicitly; neither blocks continued development.
