# Increment 2402 — 修复 WriteDiscardingUnread 测试的残留输出断言

## 失败分析

失败用例为 `TestReadWriteFileDiscardingUnreadRetriesSharedWriteErrorBeforeDeferredReadError`。该用例循环调用 `WriteDiscardingUnread`，实际提交字节依次为 `b`、`c`、`d`、`e`。随后测试消费 deferred read error，再以四字节缓冲区完整读取并断言内容为 `bcde`，并检查共享底层数据已为空。

在这些断言之后，原测试又要求下一次 Read 返回额外字节 `Z`。但该用例从未写入 `Z`，且 `bcde` 已全部消费，因此下一次 Read 正确返回 EOF。此处是残留的错误测试断言，不是生产代码数据丢失。

## 修复

- 删除错误期待额外 `Z` 的 Read 断言。
- 保留紧随其后的 EOF 断言。
- 不改生产代码，不新增测试文件。

## 状态

- [x] 失败用例及 fixture 静态核对
- [x] 删除矛盾的残留断言
- [x] 更新总开发计划并归档
- [ ] 本地定向测试
- [ ] 全仓测试

完成度：约 80%（运行验证待执行）。CI 结果按项目约定忽略。
