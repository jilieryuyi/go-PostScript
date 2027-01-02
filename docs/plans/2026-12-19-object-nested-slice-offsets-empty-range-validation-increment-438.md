# Increment 438 — Nested Slice offsets and empty-range validation

## Goal
Verify Array/String nested Slice indices remain relative to each immediate parent view while writes map to the original shared backing storage; reject invalid attempts to expand an empty view.

## Audit
- Increment 437 covers repeatedly slicing empty views but does not prove non-empty nested views preserve cumulative offsets.
- Slice accepts half-open ranges relative to the receiver's current view, not its original root.
- An empty view has length zero; only [0,0) is valid when slicing it again.

## Changes
- Add TestCompositeNestedSliceOffsetsAndEmptyRangeValidation to object/object_test.go.
- For Array, create root -> parent -> child -> grandchild views with non-zero offsets; verify values and writes reach the expected root indices.
- For String, repeat the nested offset scenario and verify parent/root text reflects child and grandchild writes.
- For both types, create an empty view from a non-empty view, allow another [0,0) view, and reject non-empty, reversed, negative, and out-of-range ranges.
- Verify invalid empty-view slicing does not mutate the root.
- No production code changes and no new test files.

## Checklist
- [x] Inspect Array/String Slice range checks and shared-storage semantics.
- [x] Add nested Array offset and write-through coverage.
- [x] Add nested String offset and write-through coverage.
- [x] Add empty-view nested range validation for both types.
- [x] Verify invalid ranges leave parent/root contents unchanged.
- [x] Keep tests centralized in object/object_test.go.
- [x] Archive this incremental plan.
- [ ] Update cumulative plan, status, and development log.
- [ ] Run gofmt, focused object tests, and go test ./...; not executed in this environment.
- [x] Inspect push CI runs and logs: both runs failed with steps=null; downloads returned BlobNotFound, so test execution and failure cause remain unknown.

## Validation policy
Do not treat a successful GitHub content update as test validation. Report local and CI execution evidence independently. CI failures do not block further development.

- [x] Push CI 已检查：Runner Diagnostic Run 50396641521 与 Go CI Run 50396641401 均 completed/failure；Job 155488231607、155488232332 的 steps=null，日志下载返回 BlobNotFound，无法确认测试是否执行及失败原因。CI 异常不阻塞开发；本地 gofmt、定向测试及 go test ./... 未执行，验证未确认。
