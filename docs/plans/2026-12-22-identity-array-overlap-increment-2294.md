# Increment 2294 — Identity-backed Array view 重叠批量写入

## 目标
补充验证身份共享的嵌套 Array view 在 PutRange 源/目标区域重叠时的复制语义，确保重叠方向不影响结果。

## 实施
- 通过 ArrayViewForIdentity 创建根 view，再派生源 view 和目标 view。
- 分别覆盖源区间位于目标区间之前、之后的两种重叠场景。
- 将源 view 的真实 backing slice 直接传入 PutRange，避免使用 Values() 的 detached snapshot。
- 验证 backing 数据、根 view 读取值以及 Identity/各 view 的访问状态。

## 状态
- [x] 测试已提交 main：`63bf33f44d92a3704156a36e9bf3ac1de08e872f`。
- [ ] 定向及全仓 Go 测试待本地执行；CI 结果忽略。
- 开发计划：`6051b01b1a83bcdd82d038dd3a30d55344c51510`
- 状态记录：`efcd140c3fa998e7d6ca95f3b430237a254493ba`
- 开发日志：`f90b40c87235af685244e11dceefadbfb5c6481d`
