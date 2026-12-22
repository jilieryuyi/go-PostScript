# Increment 2399 — 部分共享 Write 后非法计数及后缀恢复

## 目标

验证共享 Write 已部分提交并返回错误后，后续后缀写入若遇到非法计数，不会破坏已提交前缀或包装层待处理输入状态；修正计数后只提交未完成后缀。

## 实施

- 扩展 `object/object_test.go` 中既有 `TestReadWriteFileSharedPartialWriteErrorPreservesPushbackAndDeferredReadError`。
- 首次写入 `XY` 仅提交 `X` 并返回 writer error。
- 后续写入 `Y` 返回非法 count，断言底层数据仍为 `X`，Pushback `a`、Deferred Read Error 和 coalescing 状态保持。
- 修正 writer count 后重试 `Y`，断言底层数据为 `XY`，且未重复提交前缀。
- 最终读取顺序为 `a` → deferred error → `X` → `Y` → EOF。

## 状态

- [x] 覆盖缺口审计
- [x] 回归断言扩展
- [x] 复用现有 fixture 和测试文件
- [x] 远程静态核对
- [ ] 本地定向测试
- [ ] object 包测试
- [ ] 全仓测试

完成度：约 80%（运行验证待执行）。CI 结果按项目约定忽略。
