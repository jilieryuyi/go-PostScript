# Increment 2302 — Nested Identity Array PutRange overlap semantics

## Goal
Verify that PutRange remains correct when source and destination are overlapping slices derived independently from a non-zero-offset Identity-backed parent view.

## Coverage
- Build a root Identity-backed Array and a non-zero-offset parent view.
- Exercise overlapping source-before-destination and source-after-destination copies using nested source and destination views.
- Verify resulting values through both the caller-owned backing slice and the root Array API.
- Verify all nested views retain the same shared Identity access state.
- Verify an out-of-range PutRange through a nested destination view leaves all backing values unchanged.
- Reuse the existing `object/object_test.go`; add no test file.

## Acceptance
- [x] Cover both overlap directions for independently derived nested views.
- [x] Verify backing storage and root reads agree after each copy.
- [x] Verify nested views preserve shared access state.
- [x] Verify invalid overlapping range is atomic.
- [x] Keep tests in existing object test file.
- [ ] Run focused and full Go tests locally.
- [x] Ignore CI results.

## Progress
- Test committed on `main`: `93c6607fce60ef17e902cd925b403604a047e181`.
- Follow-up test assertion hardening committed: `0d5eec59a38c2e34eecfc9a2045e03e05dea54db`.
- Static review: Array.PutRange delegates overlap handling to Go's `copy`, whose semantics support overlapping slices; no production change currently justified.
- Syntax correction: removed an extra closing brace after the table-driven test loop; commit `563f55d075c4bdd9ba46a4c69418db0b31e3b5f7`.
- Local Go execution remains pending.


## Increment 2302 补充：构建语法错误修复
- 修复 `TestNestedIdentityArrayPutRangeOverlappingViews` 循环后多余的右花括号，解决 `expected declaration, found t`。
- 修复提交：`563f55d075c4bdd9ba46a4c69418db0b31e3b5f7`。
- 已重新读取 main 文件片段确认后续 atomicity 子测试位于父测试函数内部；Go 本地测试仍待执行。
