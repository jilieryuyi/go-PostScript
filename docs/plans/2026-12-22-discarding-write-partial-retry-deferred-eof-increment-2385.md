# Increment 2385 — WriteDiscardingUnread 部分提交后重试并重开延迟 Data EOF

## 背景

现有测试覆盖了部分共享写入重试、丢弃式写入对 deferred read error 的保留，以及非法 writer count 对 deferred data EOF 的保留；但缺少 data+EOF 已延迟且字节被 UnreadByte 推回时，WriteDiscardingUnread 部分提交后重试未写后缀的组合场景。

## 实施

- 复用 `sharedWriteCountStream`，首次 Read 返回 `a + io.EOF`。
- UnreadByte 后，WriteDiscardingUnread 首次仅提交 `X` 并返回 writer error。
- 验证成功提交字节后 pushback 被丢弃，旧 deferred EOF 被清理，文件保持开放。
- 重试只传入未提交后缀 `Y`，验证 endpoint 最终严格得到 `XY`。
- 验证新 epoch 可读，之后重新观察到 EOF。
- 仅修改既有 `object/object_test.go`，未改生产代码、未新增测试文件。

## 验证状态

- [x] 远程源码静态核对。
- [ ] 本地定向测试及全仓 Go 测试待执行。
- CI 结果不作为验收依据。

## 提交

- 测试：`e6372f1358c72197d37b83e43cec760bc3e8ce7f`
- 计划提交：`b1d39ee0123d287b9ad21f0b4cb86d5a37e2c6a6`
