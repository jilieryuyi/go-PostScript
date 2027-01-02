# Increment 403 — VM Array copy 浅拷贝与对象身份

## Goal
Lock down PostScript array `copy` element semantics: copy element references/values into the destination without recursively cloning nested composite objects, preserve destination tail elements, and return the original destination object.

## Audit findings
- `operatorCopy` snapshots the source as a slice of `object.Object` values and assigns those values to the destination.
- `object.Object` contains interface payloads and slice headers; copying the struct preserves pointer identity and nested Children backing storage rather than recursively cloning.
- The implementation copies only the source length, leaving any longer destination tail untouched.
- Existing tests cover overlap and basic array content, but do not explicitly assert nested composite identity or tail preservation across both representations.

## Scope
- Add managed-array and inline-Children tests for nested composite identity, destination tail retention, and returned destination identity.
- Add managed-array and inline-Children self-copy coverage.
- Reuse existing `vm/vm_test.go`; no production change unless tests expose a defect.

## Checklist
- [x] Inspect current Array copy snapshot and assignment semantics.
- [x] Add managed-array and inline-Children tests for nested composite identity and destination-tail retention.
- [x] Add managed and inline array self-copy tests; assert destination identity and contents remain intact.
- [x] Update plan, status, and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; record actual execution.
- [x] Inspect push CI: Runner Diagnostic run 50386886041 and Go CI run 50386886010 failed with `steps=null`; no validation steps ran. Classified as recurring CI/Runner infrastructure failure.
