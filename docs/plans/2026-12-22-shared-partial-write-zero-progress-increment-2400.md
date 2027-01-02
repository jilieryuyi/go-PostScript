# Increment 2400 — 共享部分提交后的零进展尾部写入重试

## 目标

验证共享 Write 已提交前缀、后缀恢复后，后续写入零进展不会破坏已发布字节及待处理输入状态。

## 实施

- 扩展既有 `TestReadWriteFileSharedPartialWriteErrorPreservesPushbackAndDeferredReadError`。
- 先按 Increment 2399 路径完成 `XY`：前缀提交、后缀非法计数、后缀恢复。
- 写入 `Z` 时令 writer 返回零计数，检查 `io.ErrShortWrite`、端点数据仍为 `XY`，Pushback 与 Deferred Read Error 状态不变。
- 修正 writer count 后重试 `Z`，端点应为 `XYZ`，不得重复提交。
- 验证读取顺序 `a` → deferred error → `X` → `Y` → `Z` → EOF。

## 状态

- [x] 覆盖缺口审计
- [x] 回归断言扩展
- [x] 复用现有 fixture 和测试文件
- [x] 远程静态核对
- [ ] 本地定向测试
- [ ] object 包测试
- [ ] 全仓测试

完成度：约 80%（运行验证待执行）。CI 结果按项目约定忽略。
