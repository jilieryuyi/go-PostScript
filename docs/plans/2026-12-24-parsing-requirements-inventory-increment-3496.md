# Increment 3496 — PLRM 解析规范项可追溯清单基线

## 目标
把现有 docs/SYNTAX_SUPPORT.md 中的 ASCII、结构 Parser、Binary Token、BOS 和混合编码规范项统一成可审计清单，确定真实适用项分母和未关闭项。该增量不以新增代码量为目标，不重复已有测试。

## 审计步骤
- 对照 PLRM Third Edition §3.2、§3.14.1、§3.14.2 及相关表格/字段约束，逐项列出 normative requirement。
- 每项记录：ID、规范位置、输入/边界条件、实现位置、现有测试名、证据状态（specified/implemented/tested/conformant/unsupported）、剩余动作。
- 核对标准 Binary Token 132–146、149；将 147/148 Display PostScript 扩展单独列为 out-of-scope，不进入标准分母。
- 核对 BOS 四种 token 编码、header/record/reference/data-area 约束，区分已实现与已验证。
- 核对 Parser 的 atom/composite/executable-literal/EOF/depth/error 结构要求。
- 核对混合编码连续流和 system-name resolver 的适用条件。
- 盘点当前真实语料：公有领域 ASCII PS/EPS、原生 mixed binary-token 样本、受控混合编码变体；确认 BOS 原生外部样本缺口。
- 不把 Go 语句覆盖率 100% 或 Fuzz 通过等同于规范项 conformant。

## 产物
- 更新 docs/SYNTAX_SUPPORT.md，增加稳定编号的规范项表和状态/证据链接。
- 如清单过长，新增 docs/POSTSCRIPT_PARSING_REQUIREMENTS.md 作为逐项主清单，SYNTAX_SUPPORT 保留概览和链接。
- 更新主路线图中的当前差距与阶段进度；不宣称未经证实的覆盖百分比。

## 验收
- 每个纳入范围的规范要求均有稳定 ID，且能追溯到规范位置和实现/测试。
- 每个未完成项有明确下一步，不允许用泛化的“待完善”。
- 排除项和分母定义清楚。
- 复用现有 lexer/parser 测试文件组织；不为文档审计新增测试文件。
- 用户反馈最新 main 全量 go test ./... -count=1 -v -timeout 300s 通过后，若本增量只改文档则记录测试反馈；不重复执行，CI 忽略。

## 状态
COMPLETED / STATIC AUDIT PASSED / 100%（仅限规范项清单与证据追溯范围）。

## 完成记录（2026-12-24）
- 新增 `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md`，建立 52 条稳定 ID 的适用范围追溯清单，覆盖 ASCII、Parser、Binary Token、BOS、混合编码/API、语料和稳健性。
- 交叉核对现有 `docs/SYNTAX_SUPPORT.md` 审计表、Lexer/Parser 实现和集中式测试文件；未发现可据此直接断言缺失的标准语法产生式，因此本增量不制造重复测试或生产代码改动。
- 明确区分 tested 与 conformant；不发布未经最终规范差异审计支持的语言解析百分比。
- 未关闭项：原生外部 BOS 语料、更多真实混合编码文件、语料清单/报告自动化及 P8 最终规范差异封口。
- 下一增量：3497，开展 BOS 语料来源与许可审计。
