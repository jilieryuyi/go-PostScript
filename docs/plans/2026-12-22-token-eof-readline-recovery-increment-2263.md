# Increment 2263 — token EOF 重试与 readline 恢复

日期：2026-12-22  
目标分支：`main`

## 背景

用户反馈 54 个失败用例，最近三个代表：
- `TestReadHexStringThenTokenAtEOFClosesFileOnce`：正常 EOF 关闭后的重复 token 被错误地当成文件关闭错误。
- `TestReadLineErrorThenTokenRecoversStream`：readline 的 CR lookahead 遇到暂时性错误后，后续 token 恢复结果错误地保持可执行名称。
- `TestReadOperatorConsumesPushbackBeforeDeferredEOF`：pushback 消费后、deferred data EOF 尚未交付时，bytesavailable 返回 0 而不是 -1。

## 实施

1. `vm/operator.go`
   - file token 遇到正常 EOF 关闭状态时，将栈顶文件替换为 false 并成功返回。
   - 如果 CloseError 非 nil，继续传播原始关闭错误。
   - readline CR lookahead 遇到非 EOF 错误时，在 File 上记录一次性恢复标记。
   - 后续成功 token 扫描消费该标记；若结果为裸可执行名称，则转为 literal name，避免错误恢复路径把 token 作为可执行操作符。

2. `object/file.go`
   - 增加一次性 readline-token recovery 状态及加锁访问方法。
   - data-bearing EOF 尚未交付且 pushback 已消费时，BytesAvailable 返回 -1，不把底层 reader 的零长度误判为已知可用量。

3. 测试组织
   - 复用已有 `vm/vm_test.go` 与 `object/object_test.go`；不新增测试文件。

## 状态

- [x] 源码修改已提交到 main。
- [x] 开发计划、状态、日志已更新。
- [x] 本增量计划已归档。
- [ ] 本地定向测试：待执行。
- [ ] 本地全量 `go test ./... -count=1 -v -timeout 10s`：待执行。
- CI 结果按项目要求忽略；用户提供的失败日志不是本地测试结果。

## 提交

- `9adcd24e4516c0227da787104beef06489005e5a` — File EOF availability 与 readline recovery marker
- `327b12c1b52cb37eb24cc4f06ceedba48145d406` — token EOF 重试与 readline recovery
- `37d622a5ca321904df649928180bfb7aa8303634` — token 消费一次性 recovery marker
