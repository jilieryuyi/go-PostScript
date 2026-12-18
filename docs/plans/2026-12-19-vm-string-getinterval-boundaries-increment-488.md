# Increment 488 — VM String getinterval boundary and empty-range semantics

## Goal
Cover valid zero-length String intervals at the beginning, middle, and end, and ensure invalid interval bounds leave operands and source content untouched.

## Scope
- Extend the existing `vm/vm_test.go`; do not create a new test file.
- Cover empty intervals at offsets 0, an interior offset, and the terminal offset.
- Cover the full-string interval.
- Cover negative start/count, start beyond length, and ranges crossing the end.
- Verify error atomicity for stack operands and source bytes.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect checkedInterval and operatorGetInterval.
- [x] Add table-driven boundary and empty-range regression coverage.
- [x] Keep test in existing VM module test file.
- [x] Archive incremental plan.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed locally.
- [ ] Inspect CI result for implementation commit and record it.

## Validation policy
Never claim tests passed without actual execution. CI failures do not block continued independent development.

## CI follow-up
- Go CI Run #2222 for implementation commit 243a706e failed; job metadata exposes no steps and logs_url is null.
- Runner Diagnostic #1836 also failed without step/log details.
- The failure cause cannot be established from available metadata. Local tests were not run; no pass is claimed.
