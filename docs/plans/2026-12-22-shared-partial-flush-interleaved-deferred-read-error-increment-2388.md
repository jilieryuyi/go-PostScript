# Increment 2388 — 交错追加写入下部分 Flush 保留 Deferred Read Error 顺序

## 背景

既有测试覆盖 deferred non-EOF read error 与重复部分 Flush，也覆盖部分 Flush 失败后追加数据；但两者尚未组合为“每轮部分 Flush 失败后再次追加”的场景。

## 实施

- Reader 首次返回 `old` 与 deferred read error，随后将末字节 `d` 推回。
- 写入 `new`；第一次部分 Flush 发布 `n`，保留 `ew`。
- 第一次失败后追加 `!`，确认 staged 为 `ew!`；第二次部分 Flush 发布 `e`，保留 `w!`。
- 验证读取顺序为 pushback `d`、原始 deferred read error、已发布前缀 `ne`。
- 最终成功 Flush，验证底层读取历史严格为 `oldnew!`，无重复发布或乱序，EOF 稳定且文件开放。
- 仅修改既有 `object/object_test.go`，复用现有 fixture；未修改生产代码、未新增测试文件。

## 验证状态

- [x] 远程源码静态核对。
- [ ] 本地定向测试及全仓 Go 测试待执行。
- CI 结果不作为验收依据。

## 提交

- 测试：`65b3a58de56b89e7208dc859b4a9c50d82a99164`。
- 计划提交：`9af8bcc81983a549d83fc754d91d6a3ea137c8cf`。