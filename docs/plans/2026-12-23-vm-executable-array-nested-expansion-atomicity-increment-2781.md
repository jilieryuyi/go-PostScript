# Increment 2781 — VM executable-array nested expansion atomicity

## Goal

Audit rollback and failure atomicity when executable arrays recursively expand and a nested array fails due to access restrictions, capacity exhaustion, or malformed contents.

## Scope

- Trace execution-stack push/expansion helpers and rollback boundaries.
- Verify a failed nested expansion does not leave partially scheduled objects.
- Verify operand stack, execution stack, execution guard, and interpreter reuse after failure.
- Cover nested ordinary Array views and their access restrictions where relevant.
- Preserve the distinction between normal executable dispatch and explicit `exec`.

## Checklist

- [ ] Inspect pushExecutionObjects, execution-stack capacity checks, and Execute error cleanup.
- [ ] Inventory existing nested overflow, NoAccess, malformed-array, and interpreter-reuse tests in `vm/vm_test.go`.
- [ ] Identify any failure mode not already covered by existing regression tests.
- [ ] Add only evidence-backed assertions to existing `vm/vm_test.go`; no new test file.
- [ ] Avoid production changes unless a concrete rollback defect is established.
- [ ] Run focused VM tests only if source/tests change.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s`; do not repeat an already reported successful run.
- [ ] Update `DEVELOPMENT_PLAN.md` and this archive with exact status/progress.

## Constraints

- Commit directly to `main`.
- Keep related tests in existing `vm/vm_test.go`; no new test file.
- Ignore all CI results.
- Do not weaken assertions or make speculative changes.

## Status

Planned; 0% complete.
