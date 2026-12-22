# Increment 2381 — 修正共享 Flush 延迟 EOF 重试测试的累计读取断言

## 问题

`TestReadWriteFileSharedFlushInvalidReaderCountPreservesDeferredEOFCoalescing` 在初始 data+EOF Read 时已经将 `a` 记录到 `sharedFlushAppendStream.readBytes`。Flush 重试再读取 `b` 后，累计历史应为 `ab`，而不是仅为 `b`。

该问题与 Increment 2380 的普通 pushback 用例相同：测试将累计读取历史误当成当前重试的新增读取量。

## 修复

- 在初始 data+EOF Read 后记录 `initialReadBytes`。
- 分别断言累计历史为 `ab`，重试新增读取 `readBytes[initialReadBytes:]` 为 `b`。
- 保留 deferred EOF coalescing、pushback 清理、Flush 次数、底层缓冲区清空和稳定 EOF 断言。
- 仅修改既有 `object/object_test.go`；不修改生产代码，不新增测试文件。

## 验证

- 已静态核对测试 fixture 的累计读取记录语义及断言边界。
- 当前 GitHub 文件编辑环境不提供本地 Go 工作区，定向测试和全量测试尚未执行；不宣称测试通过。
- 忽略 CI 运行结果。

## 提交

- 测试修复：`bff5e96f9d066092246e94d345820b1865050a1e`
- 开发计划：`3924288341940c948916dd0c1abfb040a79b2f4c`
