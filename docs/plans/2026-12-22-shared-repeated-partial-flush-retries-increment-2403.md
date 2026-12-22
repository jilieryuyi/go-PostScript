# Increment 2403 — 多次部分发布 Flush 与交错追加写入

## 目标

补足共享读写端点在 Flush 每次只发布部分 staged 字节、并且发布后返回错误时的重试回归覆盖。既有用例覆盖整批发布后失败；本用例专门检查多次部分发布之间继续追加写入的状态与字节顺序。

## 实现

复用 `sharedFlushAppendStream`，设置 `flushLimit=1`。初始暂存 `AB`，每次 Flush 只发布一个字节并返回持续的 flush error。两次失败后分别追加 `C`、`D`，再验证第三次部分发布和最终成功排空。

检查点：
- 每次 Flush 后 readable 已发布前缀与 staged 未发布后缀精确匹配。
- 连续失败期间 pushback `a` 和 deferred read error 不丢失。
- 最终底层可读数据严格为 `ABCD`，staged 为空。
- 读取顺序为 pushback `a`、deferred read error、`ABCD`、EOF。

只扩展既有 `object/object_test.go`，不修改生产代码，不新增 fixture 或测试文件。

## 状态

- [x] 新增回归测试
- [x] 更新总开发计划
- [x] 归档本增量
- [ ] 本地定向测试
- [ ] 全仓测试

完成度：约 80%（运行验证待执行）。CI 结果按项目约定忽略。
