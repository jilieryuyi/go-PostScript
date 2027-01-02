# Increment 2643 — forall/repeat/stopped/for 中 exit 的最近循环作用域

## 目标
补齐混合控制流中最近循环标记选择的反向组合：`forall → repeat → stopped → for → exit`。验证 `exit` 只终止最近的 `for`，`stopped` 正常返回 false，外层 `repeat` 与 `forall` 均继续执行。

## 实施
- [x] 在现有 `vm/vm_test.go` 增加 `TestExitInsideForNestedInStoppedRepeatForallPreservesOuterScopes`。
- [x] 使用两个 forall 元素、每轮两次 repeat；每次 repeat 在 stopped 内运行 for 并立即 exit。
- [x] 断言 for 当前迭代值保留、exit 后对象丢弃、stopped 返回 false，且 repeat/forall 后续迭代继续。
- [x] 检查执行栈、backing slots 和 context 执行栈引用清理；不修改生产代码，不新增测试文件。
- [ ] 等待用户反馈定向及全量 Go 测试结果；不重复执行用户已提供的测试。CI 忽略。

## 验收
- 操作数顺序严格匹配 10/1/false/5/1/false/5/20/1/false/5/1/false/5。
- 执行栈长度为 0，所有 backing slots 清零，context 执行栈恢复为 nil。
- 定向测试及 `go test ./... -count=1 -v -timeout 300s` 通过。

## 状态
回归测试已提交；运行验证待用户反馈（约 85%）。
- 测试提交：`a10434f17876104a1f53f3840acd41b708d6d45b`。
