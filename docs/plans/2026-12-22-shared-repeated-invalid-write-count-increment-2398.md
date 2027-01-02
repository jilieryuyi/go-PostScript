# Increment 2398 — 重复非法共享 Write 计数失败保持 Pushback 与 Deferred Read Error

## 目标

确保共享 ReadWrite endpoint 在连续多次返回非法 writer count 时，包装层输入状态保持稳定，后续修正 writer 并成功重试仍遵循原有读取顺序。

## 实施

- 扩展 `object/object_test.go` 中既有 `TestReadWriteFileSharedInvalidWriteCountPreservesPushbackAndDeferredReadError`。
- 首次非法 count 与 writer error 的组合错误继续保留原断言。
- 第二次非法 count 单独触发，验证其不提交输出、不消费 pushback、不清除 deferred read error、不开启 coalescing。
- 最终有效重试继续验证 pushback、deferred error、已提交输出和 EOF 的交付顺序。

## 状态

- [x] 覆盖缺口审计
- [x] 回归断言扩展
- [x] 复用现有 fixture 与测试文件
- [x] 远程静态核对
- [ ] 本地定向测试
- [ ] object 包测试
- [ ] 全仓测试

完成度：约 80%（运行验证待执行）。

CI 结果按项目约定忽略。
