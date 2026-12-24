# VM unary math domain-error undefinedresult classification (Increment 3485)

日期：2026-12-24  
分支：main

## 背景

Increment 3484 已将 div / idiv / mod 的零除错误统一归类为 `undefinedresult`。本轮继续检查一元数学运算，发现 `sqrt`、`ln`、`log` 的定义域错误仍返回普通 Go error，不能进入统一 PostScript 错误分类流程。

## 实施记录

- [x] 将 `sqrt` 负数定义域错误包装为 `ErrUndefinedResult`。
- [x] 将 `ln` 和 `log` 的零及负数定义域错误包装为 `ErrUndefinedResult`。
- [x] 保留所有既有错误诊断文本。
- [x] 在既有 `vm/vm_test.go` 增加表驱动测试，覆盖 sqrt、ln、log 的无效输入、`errors.Is`、`PostScriptErrorName` 及 operand stack 原子性。
- [x] 静态复核三个生产错误出口和五个边界子用例；检查提交 diff 确认失败前不消费输入 operand。
- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；本轮不自行执行测试，忽略 CI。

## 验收标准

1. sqrt 负数以及 ln/log 的非正数输入均返回可识别的 `ErrUndefinedResult`。
2. `PostScriptErrorName` 对上述错误均返回 `undefinedresult`。
3. 原诊断文本不变，失败时原 operand 保留。
4. 用户反馈全量 Go 测试通过后标记 VERIFIED / 100%。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。**
