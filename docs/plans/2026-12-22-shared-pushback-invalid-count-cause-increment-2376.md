# Increment 2376 — 共享 Pushback 非法读取数量错误保留底层 cause

## 背景

`TestFileReadPreservesErrorsWithInvalidCounts` 已覆盖普通只读文件在 Reader 返回非法读取数量且同时携带底层错误时，File.Read 保留底层错误身份；pending pushback 的重试也会恢复原字节。但共享 ReadWrite 端点在写入后开启 pushback coalescing 的路径尚未覆盖这一组合。

## 实施内容

- 在既有 `TestFileReadPreservesErrorsWithInvalidCounts` 测试组新增共享 ReadWrite 子用例。
- 初始读取 `a`，UnreadByte 后共享写入 `b`。
- 下一次共享 Read 触发 Reader 非法 count，并同时返回指定 cause。
- 验证错误同时包含 invalid-count 诊断且满足 `errors.Is(err, cause)`。
- 验证失败后 pushback `a` 与 coalescing 状态恢复；重试按 `ab` 顺序交付。
- 验证成功消费后清除 pending/coalescing 状态，并最终稳定返回 EOF。
- 扩展既有 `sequenceThenInvalidReaderWithError` fixture 支持写入追加数据，同时保留原只读测试的默认 `ab` 读取行为。

## 变更范围

- 仅修改 `object/object_test.go`。
- 不修改生产代码。
- 不新增测试文件。

## 验证

- 已静态核对新子用例与 fixture 的调用顺序。
- 本地 Go 测试尚未执行；不使用 CI 结果验收。

## 提交

- 测试提交：`d135d827476c6f22851ff0ab6d2e3ad96b3ea5b3`
- 开发计划提交：`2c3b94109e44ea61ab401ed0dc8749d29b67c943`
