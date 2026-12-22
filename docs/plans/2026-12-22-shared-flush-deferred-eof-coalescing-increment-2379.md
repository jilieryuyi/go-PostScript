# Increment 2379 — 共享 Flush 成功后清理过期 Pushback coalescing 状态

## 背景与缺陷

共享 ReadWrite 文件在 data-bearing EOF 后执行 UnreadByte，再进行 writer Flush 时，会为 pushback 设置 `coalescePending`，以便新发布的输入字节能在后续读取中按顺序合并。若输入排空阶段失败，该状态必须保留供 Flush 重试使用。

但当后续 Flush 成功并清除 `hasPending` 时，原实现没有同步清除 `coalescePending`，导致无对应 pushback 的过期 coalescing 授权残留。

## 实施内容

- 在 `object/file.go` 的成功输入 Flush 收尾阶段增加 `f.coalescePending = false`。
- 在 `object/object_test.go` 新增 `TestReadWriteFileSharedFlushInvalidReaderCountPreservesDeferredEOFCoalescing`。
- 测试覆盖 data-bearing EOF、UnreadByte、共享输出发布、非法 Reader count 与底层 cause、失败后保留 pushback/coalescing、重试成功后清理状态。
- 验证已发布字节仅排空一次，最终进入稳定 Flush EOF。
- 测试集中在既有 `object/object_test.go`，没有新增测试文件。

## 验证

- 已静态核对新增状态转换与测试 fixture 调用顺序。
- 本地 Go 测试尚未执行；不使用 CI 结果验收。

## 提交

- 生产修复：`e8f83b40a90d92ffce20a8906b27ff0fbeb4cded`
- 回归测试：`c08f2392f987f25d299bc4b761ab9b6348277208`
- 开发计划：`64fea869f44cc6703a62118679920e6d360defc8`
