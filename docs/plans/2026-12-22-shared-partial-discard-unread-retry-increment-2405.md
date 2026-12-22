# Increment 2405 — 部分 Flush 后 discard-unread 写入的部分提交与后缀重试

## 目标

覆盖共享端点已有 staged 后缀时，`WriteDiscardingUnread` 自身部分提交并返回 writer error，调用方重试未提交后缀，再通过多次部分 Flush 完成发布的路径。

## 实现与断言

复用 `sharedFlushAppendStream`，先写入 `XY` 并让第一次 Flush 只发布 `X)，保留 staged `Y)。随后配置 writer 只提交 `ZW` 的首字节 `Z` 并返回错误；验证 staged 顺序为 `YZ`、pushback 已因正数提交而丢弃、deferred read error 仍保留。清除 writer error 后由调用方重试未提交后缀 `W)，确认 staged 为 `YZW)。

再通过两次失败的单字节 Flush 和一次成功 Flush，验证最终输出严格为 `XYZW)，没有丢失或重复。最终 Flush 先完成输出发布，再返回尚未交付的 deferred read error；读取顺序为 deferred error → `XYZW` → EOF。

仅修改既有 `object/object_test.go`，复用现有 fixture，不改生产代码，不新增测试文件。

## 状态

- [x] 新增回归测试
- [x] 更新总开发计划
- [x] 归档本增量
- [ ] 本地定向测试
- [ ] 全仓测试

完成度：约 80%（运行验证待执行）。CI 结果按项目约定忽略。
