# Increment 2401 — 共享部分 Write 与发布型 Flush 失败交错恢复

## 目标

覆盖共享 ReadWrite 文件在部分写入、Flush 发布后失败、继续追加和重复 Flush 重试时的字节顺序与输入状态保持。

## 实施

- 使用既有 `sharedFlushAppendStream`，不增加 fixture 文件。
- 初始 Read 返回数据并携带 deferred non-EOF error，随后 UnreadByte 保留 pushback。
- Write `XY` 只暂存 `X` 并返回 writer error。
- 第一次 Flush 发布 `X` 后失败；继续 Write `Y`，第二次 Flush 发布 `Y` 后失败。
- 继续 Write `Z`，第三次 Flush 发布成功；输入阶段按既有语义返回 deferred read error。
- 检查每阶段 staged/readable 内容与 pushback/error 状态，最终验证读取顺序 `a` → deferred error → `X` → `Y` → `Z` → EOF。

## 状态

- [x] 覆盖缺口审计
- [x] 回归测试新增至既有 `object/object_test.go`
- [x] 复用既有共享 Flush fixture
- [x] 远程静态核对
- [ ] 本地定向测试
- [ ] object 包测试
- [ ] 全仓测试

完成度：约 80%（运行验证待执行）。CI 结果按项目约定忽略。
