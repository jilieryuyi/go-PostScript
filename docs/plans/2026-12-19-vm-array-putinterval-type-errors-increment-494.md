# Increment 494 — Array putinterval type-error atomicity

## Goal
Close a concrete compile-time defect in the Array putinterval path and strengthen type-error failure atomicity coverage.

## Scope
- Replace the unused managed-array source handle with a blank identifier; retain the source snapshot values.
- Add tests in existing vm/vm_test.go for invalid destination, index, and source operand types.
- Exercise managed and inline destination representations where applicable.
- Assert failures preserve operand stack and destination backing values.
- Keep all tests grouped in vm/vm_test.go.

## Checklist
- [x] Inspect operatorPutInterval and identify unused Array source handle.
- [x] Fix unused local binding in vm/operator.go.
- [x] Add type-error atomicity coverage for managed and inline arrays.
- [x] Verify source files and plan on main.
- [ ] Run gofmt, go test ./vm, go test ./...; not executed locally.
- [ ] Inspect CI and record outcome.

## Validation policy
CI failures do not block development. Do not claim tests passed without execution evidence.

## CI follow-up
- Go CI #2229 and Runner Diagnostic #1843 failed for test commit 782ea4cd.
- The Go CI job summary reports the test job failed; the hosted job log endpoint returned BlobNotFound, so detailed failure output could not be retrieved.
- Local gofmt and Go test commands were not executed. No test pass is claimed and the CI root cause remains unknown.
