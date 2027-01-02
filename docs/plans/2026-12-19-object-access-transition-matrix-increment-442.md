# Increment 442 — Composite access transition matrix

## Goal
Make the monotonic SetAccess contract explicit by testing every transition between ReadWrite, ReadOnly, ExecuteOnly, and NoAccess for both Array and String. Invalid enum values must fail without mutating the current access state.

## Changes
- Add TestCompositeAccessTransitionMatrix to object/object_test.go.
- Cover all 16 initial/target mode pairs for Array and String.
- Allowed transitions: ReadWrite to any defined mode; ReadOnly to ReadOnly or NoAccess; ExecuteOnly to ExecuteOnly or NoAccess; NoAccess to NoAccess only.
- Verify both returned error behavior and the resulting Access value for every pair.
- Verify invalid access values 4 and 255 are rejected and leave Array/String in ReadWrite.
- No production code changes and no new test files.

## Checklist
- [x] Inspect existing access transition implementation and earlier entry-point tests.
- [x] Add full transition matrix for Array and String.
- [x] Verify rejected transitions preserve the original access state.
- [x] Verify invalid enum values are rejected without state mutation.
- [x] Keep tests centralized in object/object_test.go.
- [x] Archive this incremental plan.
- [ ] Update cumulative plan, status, and development log.
- [ ] Run gofmt, focused object tests, and go test ./...; not executed in this environment.
- [x] Inspect push CI runs and logs: both runs failed with steps=null; downloads returned BlobNotFound, so test execution and failure cause remain unknown.

## Validation policy
Do not mark tests as passing without execution evidence. CI failures do not block development.

- [x] Push CI 已检查：Go CI Run 50397590086 与 Runner Diagnostic Run 50397590139 均 completed/failure；Job 155491449210、155491448873 的 steps=null，日志下载返回 BlobNotFound，无法确认测试是否执行及失败原因。CI 异常不阻塞开发；本地 gofmt、定向测试及 go test ./... 未执行，验证未确认。
