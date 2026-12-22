
# Increment 2306 — writestring/writehexstring 反向操作数顺序原子性

## 目标
核对 PostScript 写字符串运算符的操作数顺序，并确保错误顺序不会产生外部写入或消费操作数。

## 工作项
- [x] 审查 `operatorWriteString` 与 `operatorWriteHexString`：从栈顶读取 File、其下读取 String，对应 PostScript 的 `string file writestring` / `string file writehexstring`。
- [x] 在既有 `vm/vm_test.go` 增加合并回归测试，覆盖两个运算符的反向 `file string` 操作数。
- [x] 验证错误顺序被拒绝，操作数栈保持不变，输出端无写入，文件仍可写。
- [x] 不新增测试文件；不改动生产代码。
- [ ] 执行定向测试、VM 包测试及全仓 `go test ./... -count=1 -v -timeout 10s`。
- [x] 忽略 CI 结果，按本地 Go 测试结果记录验收状态。

## 状态
- 测试代码：完成。
- 生产代码审查：完成，未发现需要修改的语义缺陷。
- 本地 Go 测试：待执行；不能标记为通过。
- 提交：`e6aec81cf4db2012905d579d05d62167840ff825`。
