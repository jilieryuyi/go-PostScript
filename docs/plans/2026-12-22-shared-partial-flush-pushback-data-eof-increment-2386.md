# Increment 2386 — 共享部分 Flush 失败重试保留 pushback 与延迟 Data EOF

## 背景

共享 endpoint 的既有部分 Flush 测试覆盖了已发布前缀、剩余 staged 数据和重试顺序；pushback coalescing 与 deferred data EOF 也分别有覆盖，但缺少三者交错的回归场景。

## 实施

- 复用 `sharedFlushAppendStream`，初始读取 `a + io.EOF` 并 UnreadByte。
- 首次 Flush 仅发布 `X`，保留 staged 后缀 `Y` 并返回错误。
- 验证 pushback `a` 与已发布 `X` 按序合并读取，且 data-bearing EOF 仍被正确延迟。
- 重试 Flush 发布并排空 `Y`，验证底层读取历史严格为 `aXY`。
- 验证最终 Flush EOF 稳定，文件保持开放。
- 仅修改既有 `object/object_test.go`，未修改生产代码、未新增测试文件。

## 验证状态

- [x] 远程源码静态核对。
- [ ] 本地定向测试及全仓 Go 测试待执行。
- CI 结果不作为验收依据。

## 提交

- 测试：`65954358e23a5baa9a9768d19a274fa177e610d1`。
- 计划提交：`c8fef21def725d9bfebd6ddef6008cd1fdb8046d`。