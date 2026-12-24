# Increment 3454 — 审计并修正 Forall Stop 延续测试诊断文本

## 背景
对第 519–525 个内层元素 Stop 延续测试进行静态审计时发现，第 519–524 个测试的四条失败诊断仍引用第 517 个元素；第 525 个测试已在 Increment 3453 修正。

## 实施
- 分别将第 519、520、521、522、523、524 个测试中的四处旧诊断更正为各自序号。
- 仅修改失败诊断字符串，不改变 Stop 触发值、数组数据、断言、执行路径或生产代码。
- 复用既有 `vm/vm_forall_stop_regression_continuation_test.go`。

## 验证与状态
- [x] 六个测试函数各修正四处，共 24 处诊断文本。
- [ ] 静态复核全部七个延续测试均无错位序号。
- [ ] 等待用户本地 Go 测试反馈；全量测试仍可能受外部 150 秒限制。
- CI 结果忽略。

**状态：IMPLEMENTED / STATIC REVIEW PENDING / VALIDATION PENDING / 85%。**
