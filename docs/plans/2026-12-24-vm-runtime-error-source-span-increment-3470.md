# VM RuntimeError 与源码位置（Increment 3470）

日期：2026-12-24  
分支：main  
前置：Increment 3468 已收到用户全量 Go 测试通过反馈；Increment 3469 已完成静态审计。

## 目标
为 VM 执行循环返回的运行期错误附加触发错误的当前 PostScript Object，并保留 Go 错误链；不改变 operand stack 恢复策略，不实现 PLRM §3.11 errordict。

## 实施范围
- 新增导出的 `RuntimeError`，携带当前 `object.Object` 与底层 `Err`。
- 实现 `Error()` 与 `Unwrap()`，保证 `errors.Is/errors.As` 继续工作。
- 若 Object 有有效 lexer.Position（Line/Column），错误文本包含源码行列和 byte offset 范围；手工构造、无位置对象仍携带 Object，不伪造位置。
- Execute 在执行对象失败时关联当前对象；嵌套执行已经产生 RuntimeError 时保留更内层、定位更精确的错误。
- 不将执行栈初始批量入栈失败、Execute admission/configuration 错误错误归因给任意源对象。
- 测试集中追加到既有 `vm/vm_test.go`，覆盖 undefined name、operator error、execution budget、errors.Is/errors.As 和无位置对象。

## 非目标
- 不实现 operand stack 按当前对象快照恢复。
- 不执行 errordict handler，不改变 stopped/stop 行为。
- 不更改 operator 原子性、错误时 operand 保留或已有错误 sentinel。
- 不新增测试文件，不依赖 CI。

## 验收
- [x] Increment 3468 新增 Object/VM 测试收到用户全量 Go 测试通过反馈。
- [ ] RuntimeError 暴露当前 Object 与底层错误。
- [ ] 错误字符串仅在位置有效时输出行列/字节范围。
- [ ] errors.Is/errors.As 穿透包装。
- [ ] undefined name、operator error、budget exhaustion 与嵌套 procedure 均关联实际失败对象。
- [ ] 零值源码位置不产生虚假行列。
- [ ] 测试集中在 vm/vm_test.go。
- [ ] 用户反馈本轮全量 Go 测试通过。

**状态：PLANNED / 0%（本轮开始实施）。**
