# Increment 487 — Nested VM String interval views and access snapshots

## Goal
Exercise nested `getinterval` String views to ensure byte offsets compose correctly, shared storage remains visible, and each view retains its own access mode.

## Scope
- Extend the existing `vm/vm_test.go`; do not add a test file.
- Create an outer view and a nested view through the registered VM operator.
- Restrict the outer view after the nested view has been created.
- Verify the nested view retains its captured access mode while writes remain visible through all aliases.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect String.Slice and VM getinterval behavior.
- [x] Add nested-view and independent-access regression coverage.
- [x] Keep test in the existing VM module test file.
- [x] Archive this plan and update development status.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed in this environment.
- [ ] Inspect CI for the implementation commit and record the actual result.

## Expected semantics under current object model
A slice creates a distinct String composite object sharing the backing byte region and copying the access mode at creation time. Later access restriction on one view does not retroactively mutate another view's access field; data writes through an allowed alias remain visible in shared storage.

## Validation policy
Do not claim test success without execution evidence. CI failures do not block independent development.

## CI follow-up
- Go CI Run #2221 for commit a8d7d6f0 failed; its job record exposes no steps and logs_url is null, so the cause cannot be diagnosed from available metadata.
- Runner Diagnostic #1835 also failed with no steps/log URL.
- No local test execution is available. Do not infer that the code caused the runner failure or claim tests passed.
