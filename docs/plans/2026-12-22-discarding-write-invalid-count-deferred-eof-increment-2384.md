# Increment 2384 — WriteDiscardingUnread 非法 count 保留延迟 Data EOF

## 背景

已有测试覆盖普通 pushback 下的非法 `WriteDiscardingUnread`，也覆盖普通 `Write` 遇到非法 count 时保留 deferred data EOF，但缺少两种状态交错的直接回归测试。

## 实施

- 复用 `sharedWriteCountStream`，让首次 Read 返回 `a + io.EOF`，并让后续 writer 返回超过输入长度的非法 count。
- 新增 `TestFileWriteDiscardingUnreadInvalidCountPreservesDeferredEOF`。
- 验证非法 count 时未提交输出，pushback 与 deferred data EOF 保留；随后先读取 pushback，再交付 EOF。
- 验证 EOF 交付后 deferred 标记清除，文件仍保持开放。
- 仅修改既有 `object/object_test.go`，未改生产代码、未新增测试文件。

## 验证状态

- [x] 远程源码静态核对。
- [ ] 本地定向测试及全仓 Go 测试待执行。
- CI 结果不作为验收依据。

## 提交

- 测试：`2e10246e3626c8c217cbaed1999221a91c87b241`
- 计划：待提交
