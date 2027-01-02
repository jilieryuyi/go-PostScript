# Increment 491 — Array putinterval overlapping-view snapshot semantics

## Goal
Ensure putinterval behaves consistently for overlapping source and destination Array views, using source values captured before writes.

## Scope
- Add coverage to existing vm/vm_test.go only.
- Test forward and backward overlap for managed object.Array views.
- Test forward and backward overlap for inline Object.Children slices.
- Assert the complete shared backing sequence and successful operand consumption.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect runtimeArray snapshot behavior and operatorPutInterval.
- [x] Add managed and inline overlap cases in both directions.
- [x] Assert final backing values and empty operand stack.
- [x] Keep tests in existing vm/vm_test.go.
- [ ] Run gofmt, go test ./vm, go test ./...; not executed locally.
- [ ] Inspect CI and record outcome.

## Validation policy
CI failures do not block independent development. Do not claim test success without execution evidence.

## CI follow-up
- Go CI Run #2225 for implementation commit ed50c688 failed.
- Runner Diagnostic #1839 also failed.
- Local gofmt and Go test commands were not executed. No test pass is claimed and no failure cause is inferred.
