# Increment 2404 — 部分 Flush 后 WriteDiscardingUnread 的交错恢复

## 目标

补足共享端点部分 Flush 后仍有旧 staged 后缀时，成功的 `WriteDiscardingUnread` 与后续 Flush 重试交错的回归覆盖。

## 实现

复用 `sharedFlushAppendStream`，初始输入 `old` 并返回 deferred read error，pushback 最后一个字节 `d`。先暂存 `XY`，令 Flush 只发布 `X` 并失败，保留 staged 后缀 `Y`。随后调用 `WriteDiscardingUnread("Z")`：

- 验证正数写入提交后 pushback/coalescing/unread 状态被清除。
- 验证 deferred non-EOF read error 仍保留。
- 验证新字节 `Z` 排在旧 staged 后缀 `Y` 之后。
- 再次部分 Flush 发布 `Y` 后失败，最终成功 Flush 发布 `Z`。
- 最终底层输出严格为 `XYZ`，读取顺序为 deferred error → `XYZ` → EOF。

仅修改既有 `object/object_test.go`，复用已有 fixture，不改生产代码，不新增测试文件。

## 状态

- [x] 新增回归测试
- [x] 更新总开发计划
- [x] 归档本增量
- [ ] 本地定向测试
- [ ] 全仓测试

完成度：约 80%（运行验证待执行）。CI 结果按项目约定忽略。
