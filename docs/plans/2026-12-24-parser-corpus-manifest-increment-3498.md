# Increment 3498 — Reproducible parser corpus manifest and evidence alignment

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

将现有 PostScript/EPS 样本和独立 BOS 参考向量纳入机器可读 manifest，固定精确字节身份、来源、许可、样本类别和对应 Parser 回归断言；让后续 100% 语言解析验收能区分真实文档、hexdump 重建样本和独立参考向量。

## 已完成

- 新增 `testdata/postscript/manifest.json`。
- 为 doretree.ps、lcd_binary.ps、test-simple.eps 记录 Git blob SHA-1、字节长度、来源、权利依据、测试名称和期望解析断言。
- 单独登记 PSCat 独立 BOS reference vector；不将其计入外部文档数量。
- 统计当前：真实外部文档 2、由公开 hexdump 重建的外部样本 1、独立参考向量 1、真实外部 BOS 文档 0。
- manifest 已对照 main 分支当前文件字节长度及 fetch 返回的 blob SHA 核验。

## 后续执行

- [ ] 检查 manifest 路径和字段是否完整，文档引用与测试函数名一致。
- [ ] 在现有 parser 测试文件加入 manifest 的最小一致性检查（不创建新测试文件）：所有 manifest 文件都存在、字节长度和 Git blob identity 可复核；如在 Go 测试中实现 Git blob SHA-1 计算，应只用于 corpus fixture integrity。
- [ ] 若一致性检查需要维护成本过高，则先提供独立可执行校验脚本并评估是否适合项目；不为 manifest 盲目引入新依赖。
- [ ] 将规范清单中的 corpus 条目、路线图、开发状态和日志同步到同一数据口径。
- [ ] 对照 PLRM 的语言语法项重新核对是否有未进入 53 条索引的独立规范约束；发现即增量拆分，不以行数充当覆盖率。
- [ ] 等待新增代码的用户本地全量 Go 测试反馈；不重复执行已明确反馈通过的结果，忽略 CI。

## 验收

- 每个 corpus entry 有固定路径、精确 blob identity、字节长度、来源、许可、类别和测试断言。
- real document / reconstructed sample / reference vector 的计数严格分离。
- manifest 与源码测试名可追溯，无虚构样本或虚构许可。
- 测试集中放在既有 parser 测试文件。
- 本增量不宣称语言解析达到 100%；P8 仍需逐项 PLRM 规范差异封口。

## 状态

IN PROGRESS / 30% — manifest 已新增并完成静态元数据核对；测试一致性校验及全量验证待完成。
