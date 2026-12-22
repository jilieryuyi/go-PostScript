# Increment 2377 — 非法共享写入保留 Pushback 与延迟读取错误

## 背景

已有测试覆盖了共享端点部分写入、未写后缀重试、Pushback 先于延迟读取错误，以及非法 writer count 保留 deferred EOF。但缺少一个交叉场景：共享 ReadWrite 文件已持有 pushback byte 和非 EOF deferred read error 时，底层 Writer 返回非法数量并同时携带自身错误。

## 实施内容

- 在 `object/object_test.go` 新增 `TestReadWriteFileInvalidWriteCountPreservesPushbackAndDeferredReadError`。
- 复用 `sharedWriteCountStream`，让初始读取返回数据加延迟读取错误。
- UnreadByte 后执行共享 Write；Writer 返回超出输入长度的 count，并同时返回 writer cause。
- 断言 Write 返回 invalid-count 诊断且 `errors.Is` 能识别 writer cause。
- 断言非法写入未提交任何数据，Pushback、原 deferred read error 和文件开放状态均保留。
- 断言读取顺序为 pushback byte、原 deferred read error，之后才到 EOF。

## 变更范围

- 仅修改 `object/object_test.go`。
- 复用既有 fixture，不新增测试文件。
- 不修改生产代码。

## 验证

- 已静态核对测试使用的既有 fixture 行为及状态断言。
- 本地 Go 测试尚未执行；不使用 CI 结果验收。

## 提交

- 测试提交：`1bbe32ab37ba4df4ce020060dd6ca2e0a2ff92e9`
- 开发计划提交：`183aa53dd5e5059c7aa82994d5e5927966fb12c0`
