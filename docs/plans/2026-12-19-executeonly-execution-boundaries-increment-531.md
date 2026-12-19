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
- [x] Verify ExecuteOnly array content cannot be read with Values but can be scheduled and executed by the interpreter.
- [x] Verify NoAccess array cannot be executed and does not silently expose its elements.
- [x] Verify ExecuteOnly string cannot be read with Bytes/Text but can be executed by exec.
- [x] Verify NoAccess string cannot be executed and the failed exec preserves its operand.
- [x] Keep tests in existing vm/vm_test.go; do not add test files.
- [ ] Run gofmt, go test ./vm, and go test ./... if an executable Go environment is available; do not claim unrun tests passed.
- [ ] Check CI and record actual status; CI failures do not block further increments.
- [ ] Update development plan index, status, and log.

## Validation policy
Only commands actually executed may be marked passed. Record unavailable local execution and CI diagnostics explicitly; neither blocks continued development.

## Implementation and validation
- Added `TestExecuteOnlyCompositesExecuteWithoutAllowingContentReads` to existing `vm/vm_test.go`.
- ExecuteOnly array: ordinary Values read rejected; ExecutableValues and interpreter execution succeed.
- NoAccess array: executable-content retrieval and interpreter execution are rejected.
- ExecuteOnly string: Bytes/Text reads rejected; ExecutableBytes and the `exec` operator succeed.
- NoAccess string: ExecutableBytes and `exec` are rejected; failed exec retains the original operand.
- No production changes and no new test files.
- Local gofmt, `go test ./vm`, and `go test ./...` were not executed through this environment; no pass is claimed.
- CI status pending.

- Go CI Run `50418915566` and Runner Diagnostic Run `50418915814` both completed with failure. Their jobs exposed empty step lists; root cause is unavailable. CI failure does not block further increments.
