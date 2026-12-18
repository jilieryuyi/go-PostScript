# Increment 262 — operand and dictionary stack depth operators

## Goal
Add the standard PostScript stack-inspection operators `count` and `countdictstack` so programs can inspect current operand-stack and dictionary-stack depth.

## Findings
- The VM already exposes `OperandStack.Len()` and `DictionaryStack.Len()`.
- The standard operator registry did not register `count` or `countdictstack`.
- Both operators only need to push an integer result; stack-capacity failure must leave the pre-existing stack untouched.

## Scope
- Register `count` and `countdictstack` in the standard operator registry.
- Implement each operator using the corresponding stack's current depth.
- Add one consolidated test in the existing `vm/vm_test.go` for values and operand-stack overflow atomicity.
- Keep tests grouped by VM module; do not create a new test file.
- Incrementally archive plan, status, and development log.

## Checklist
- [x] Inspect registry and existing stack length APIs.
- [x] Add and register `count` and `countdictstack`.
- [x] Add consolidated value and overflow-atomicity regression coverage.
- [x] Archive the incremental plan and update cumulative records.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`; record actual result separately from CI runner health.

## Validation
The latest push workflow runs for Increment 261 (Go CI run 50339456143 and Runner Diagnostic run 50339456072) both failed. No claim is made that Go test steps executed successfully. CI runner failures remain non-blocking; validation status must remain pending until real test output is available.


## CI validation record
- Test commit: `1a675b95cd26ba1c5ae66dfe4ec5ed9185647be1`.
- Go CI run `50339625752` (job `155288395878`) failed with an empty steps list.
- Runner Diagnostic run `50339625615` (job `155288394010`) failed with an empty steps list.
- Combined commit status returned no status checks.
- No Go test command ran in either job. Therefore gofmt, focused VM tests, and `go test ./...` remain unverified; no pass is claimed. Runner failures are non-blocking.
