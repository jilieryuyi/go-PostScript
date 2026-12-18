# Increment 492 — Empty Array interval boundaries

## Goal
Cover zero-length Array intervals at the exact end boundary for both managed Array payloads and inline Children representations.

## Scope
- Add coverage to existing vm/vm_test.go only.
- Verify getinterval(start=len, count=0) succeeds for managed and inline arrays.
- Verify a managed empty result supports a nested zero-length Slice.
- Verify putinterval with an empty source at start=len is a no-op and consumes its operands.
- Assert original array values remain unchanged.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect current getinterval/putinterval range validation.
- [x] Add managed and inline zero-length end-boundary cases.
- [x] Verify nested empty managed view.
- [x] Verify empty putinterval no-op, stack consumption, and unchanged contents.
- [x] Keep tests in existing vm/vm_test.go.
- [ ] Run gofmt, go test ./vm, go test ./...; not executed locally.
- [ ] Inspect CI and record outcome.

## Validation policy
CI failures do not block independent development. Do not claim tests passed without execution evidence.

## CI follow-up
- Go CI Run #2226 for implementation commit 6eaeba8c failed.
- Runner Diagnostic #1840 also failed.
- Local gofmt and Go test commands were not executed. No test pass is claimed and no failure cause is inferred.
