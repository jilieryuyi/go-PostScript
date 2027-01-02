# PostScript 语言解析与语义兼容性推进规划（Increment 3463）

日期：2026-12-24
分支：main
范围：Lexer、Parser、AST/Token、BOS、Parser 到 VM 的语义交界；本计划先建立审计基线，再按证据修复，不预设“90%”为已测量完成度。

## 目标与原则

- 从“Go 语句覆盖率”转向“PLRM 语言规范条款覆盖 + 可复现样例验证”；两种指标分别报告，绝不互相替代。
- 不因追求进度而添加重复测试、猜测性实现或降低既有测试强度。
- 先审计现有实现、测试与文档，再对确认缺口做最小增量修复。
- Lexer 测试集中在 lexer/lexer_test.go；Parser 测试集中在 parser/parser_test.go；VM 相关回归沿用既有 VM 测试文件。除非确有结构性理由，不新增测试文件。
- 直接在 main 分支增量推进；同步维护 DEVELOPMENT_PLAN.md、DEVELOPMENT_STATUS.md、DEVELOPMENT_LOG.md 和本计划归档。忽略 CI 状态，以用户明确反馈的本地测试结果作为验证依据。
- 每个增量记录 IMPLEMENTED、STATIC CHECK PASSED、VALIDATION PENDING、VERIFIED 等真实状态；未收到测试结果不得标记通过。

## 阶段 0：建立可信基线（首项）

1. 核对当前 main HEAD、目录结构、Lexer/Parser 公共 API 和现有测试入口。
2. 从 PLRM Third Edition 建立语法/词法特性矩阵，至少覆盖：
   - 字符集、空白、注释、行结束符与 token 边界；
   - 数字、radix、指数、溢出/下溢及数值表示；
   - Name、LiteralName、ImmediateName、转义规则；
   - 字符串、嵌套括号、转义、续行；
   - Hex string、ASCII85、截断与错误恢复；
   - Array、Procedure、Dictionary 的组合语法、属性、嵌套与 EOF；
   - BOS framing、四种编码、对象类型、属性位、引用/循环、偏移与长度；
   - Parser 的资源限制、深度限制、错误位置和流式输入行为。
3. 每项标注规范章节/条款、实现位置、已有测试、证据状态（覆盖/部分覆盖/缺口/不适用）。
4. 重新核实 Lexer/Parser 语句覆盖率与现有测试结果；仅记录可复现的命令输出。形成真实基线，不沿用未经复核的整体 90% 估算。

验收：矩阵无未知模块；每个“已覆盖”条目都能指向实现和具体测试；覆盖率指标单独列出。

## 阶段 1：Lexer 规范符合性审计

- 按 PLRM §3.2 逐项核对 ASCII lexical conventions、数字、名称、字符串、分隔符、注释与空白。
- 核对 ASCII/Binary 混合流边界、BOS 引入字节、opaque payload、CRLF 位置追踪、截断和恢复。
- 审查错误类型、偏移/行列位置、nil receiver、reader 分段读取、EOF 与错误传播。
- 只补充被规范或可复现反例证明缺失的行为；保留单一 lexer 测试文件。
- 通过 Lexer 定向测试、全量测试及适用的 fuzz/race 检查。

验收：词法矩阵全部有结论；每个差异均为修复、明确的实现限制或有依据的不适用项。

## 阶段 2：Parser 语法与 AST 契约审计

- 核对原子 token 到 AST 节点映射、Literal/Executable/ImmediatelyEvaluated 属性。
- 核对 Array、Procedure、Dictionary 的开始/结束符、错配闭合符、嵌套、EOF、字典键值顺序。
- 核对深度/节点/字节预算、循环与共享引用、BOS 物化及输入预检。
- 核对错误定位、错误恢复、流式 token 输入与预 tokenized 输入的一致性。
- 只在 parser/parser_test.go 增补证据明确的回归用例。

验收：语法矩阵每项均映射到 AST 约定和测试；ASCII 与 BOS 路径的等价/差异有明确说明。

## 阶段 3：BOS 与真实文件互操作

- 按 PLRM §3.14 核对 framing/header、对象代码、数值编码、名称/字符串数据、数组引用与保留字段。
- 建立可分发的最小 PS/EPS/BOS 样例集及来源/许可说明；覆盖真实文件和人工构造边界样例。
- 对每个样例验证词法/解析结果、对象属性、错误行为；避免把自造 fixture 当成真实文件兼容证据。
- 对无法支持的规范子集明确记录，不宣称完整兼容。

验收：样例清单可复现，输入来源明确，结果有自动化测试或可重复的验证步骤。

## 阶段 4：Parser → Object → VM 语义交界

- 追踪 Name lookup、LiteralName/ExecutableName、ImmediateName、Dictionary stack 与执行属性。
- 核对解析后对象在 VM 中的执行、查找、错误传播与资源生命周期。
- 只修复可定位到语言语义的跨模块不一致；VM 历史 Forall/Stop 压力回归不得被削弱。
- 对解析正确但执行语义尚未实现的特性单独标注，不混入 Parser 完成度。

验收：端到端程序样例的 parse/execute 行为与规范预期一致，未实现项有明确清单。

## 阶段 5：发布前验证与完成度报告

- 执行 Lexer/Parser 定向测试、全量 go test、必要的 race/fuzz/vet/gofmt。
- 用户提供的测试反馈可直接用于更新状态，不重复执行已明确通过的同一命令。
- 输出两套独立指标：规范特性矩阵完成率、Go statement coverage；另列真实样例通过率与未实现特性。
- 只有矩阵所有适用条款均有证据、样例集通过且未解决缺口有明确披露，才可称“解析兼容性审计完成”；不以 100% 语句覆盖宣称 100% 语言兼容。

## 增量拆分与执行顺序

- 3463：建立基线与规范矩阵（本规划）。
- 3464：Lexer §3.2 特性矩阵和证据核对。
- 3465：Parser Chapter 3 语法/AST 矩阵和证据核对。
- 3466：BOS §3.14 对象与边界矩阵。
- 3467：真实 PS/EPS/BOS 样例集与可复现验证流程。
- 3468：Parser→Object→VM 名称/执行属性端到端审计。
- 后续每次只选一个已证实的缺口或一个可独立验收的审计主题，完成后再推进下一项。

## 当前状态

- 本规划已建立；尚未开始本轮代码修改。
- 最近用户反馈：全量 `go test ./... -count=1 -v -timeout 300s` 曾全部通过；之后出现过执行环境 150 秒超时反馈，需区分外部执行器超时与 Go 测试失败。
- 目前不能仅凭 Lexer/Parser 语句覆盖率或历史总结给出精确的语言规范兼容百分比。
- 下一步：执行 Increment 3464 的 Lexer 规范矩阵基线核对，不先改生产代码。


## Increment 3464 — Lexer §3.2 审计进展
- 已完成 Lexer §3.2 静态特性矩阵，归档于 `docs/plans/2026-12-24-lexer-plrm32-conformance-audit-increment-3464.md`。
- 审计发现 ASCII `true` / `false` 被错误扫描为 Boolean token；已修复为 executable Name，并同步更新 Lexer/Parser 现有测试。
- Binary Boolean token 保持 Boolean，不改变 BOS 解码行为。
- 当前仅静态核验，Go 测试待反馈；Increment 3464 状态为 IMPLEMENTED / STATIC CHECK PASSED / VALIDATION PENDING。
- 下一步仍按计划：收到本增量测试反馈后进入 Increment 3465 Parser 语法与 AST 矩阵审计。


## 2026-12-24 — 路线图执行进展更新
- Increment 3464：Lexer PLRM §3.2 审计已完成并由用户全量 Go 测试反馈验证；ASCII true/false 作为 executable Name，Binary Boolean 保持 Boolean。
- Increment 3465：Parser Chapter 3 语法/AST 契约矩阵已完成；未发现需要生产代码修复的已证实语法缺陷。归档：docs/plans/2026-12-24-parser-chapter3-ast-contract-audit-increment-3465.md。
- Increment 3466：BOS PLRM §3.14 编码静态审计已完成；记录 147/148 unsupported、native-real ABI 互操作边界和资源预算限制。归档：docs/plans/2026-12-24-bos-plrm314-conformance-audit-increment-3466.md。
- 上述阶段均依据用户反馈的 go test ./... -count=1 -v -timeout 300s 全量通过记录，不重复运行测试；CI 忽略。
- 下一步：Increment 3467 建立真实 PS/EPS/BOS 样例集和可复现验证流程，严格区分真实样例与人工构造边界 fixture。


## 2026-12-24 — Increment 3467 corpus progress
- Existing testdata/postscript inventory confirmed: DoreTree public-domain PS; lcd_binary.ps native mixed ASCII/binary-token sample with attribution and hexdump reconstruction limitation; controlled mixed-token derivative and synthetic BOS fixtures remain separately categorized.
- Added public-domain EPSF-3.0 sample testdata/postscript/test-simple.eps (183 bytes) from pinned texlive/texlive-source commit 41c7068aea2af2c2684fe08c6d48722a94589e91; upstream blob SHA 10a06d16543b3f94677b838947a99554b391cb0e.
- Added TestParseSourcePublicDomainSimpleEPSCorpus to existing parser/parser_test.go and updated corpus provenance README.
- No real external BOS sample has been verified; count remains zero. Binary tokens are not BOS.
- Increment 3467 status remains IMPLEMENTED / VALIDATION PENDING because the user's latest full-test pass preceded this new fixture/test.
- Detailed inventory: docs/plans/2026-12-24-real-postscript-eps-bos-corpus-increment-3467.md.
- Next: Increment 3468 searches for a redistributable, byte-verifiable real BOS source; if none is found, move to Parser→Object→VM semantic integration using real PS/EPS corpus inputs.


## 2026-12-24 — Increment 3467 验证与 Increment 3468 进展
- Increment 3467 新增的 183-byte public-domain EPS fixture 与 Parser corpus regression 已由用户后续全量 go test ./... -count=1 -v -timeout 300s 反馈全部通过，标记 VERIFIED。
- Increment 3468 继续追查真实 BOS 样例：PLRM §3.14.2 与 Ghostscript scanner/encoder 可作为规范/独立实现证据，但未发现可直接复现且来源/许可/原始字节均可核验的外部 BOS 文档；真实 BOS 数量仍为 0。
- Increment 3468 新增 object/object_test.go 的真实 EPS Parser→Object 转换测试，以及 vm/vm_test.go 的 ASCII true/false/null Parser→Object→systemdict→VM 端到端测试。
- 新增归档：docs/plans/2026-12-24-bos-discovery-and-parser-object-vm-boundary-increment-3468.md。
- Increment 3468 的新增测试尚未包含在用户最新全量测试反馈中，状态 VALIDATION PENDING。
- 下一步：Increment 3469，等待验证后继续 Object/VM 跨层契约矩阵；保持真实 BOS research gap 单独跟踪。
