# PostScript Language Parsing 100% — 大阶段目标与执行路线图

- 目标版本：Adobe PostScript Language Reference, Third Edition（PLRM）定义的 PostScript LanguageLevel 3 语言前端。
- 当前目标：**语言解析覆盖率 100%**，优先级高于 VM 操作符语义、图形渲染、字体和输出设备扩展。
- 本文只定义 Lexer / Parser / 编码解码 / 语法诊断的覆盖；不把 Go 语句覆盖率、操作符注册率或程序执行成功率冒充语言解析覆盖率。
- 基线依据：`docs/SYNTAX_SUPPORT.md`、PLRM §3.2、§3.14.1、§3.14.2、Increment 1523–1526 审计记录及现有 Lexer/Parser 测试。

## 1. 100% 的严格定义

语言解析覆盖率按**规范要求项**统计，而不是按代码行或 token 数量统计。一个适用规范项只有同时满足以下条件，才可记为 conformant：

1. 有明确的 PLRM 章节/表格/产生式依据，或明确标注为实现约束。
2. 有合法输入测试，断言 Token/AST 的类型、值、属性、顺序及源位置。
3. 有非法、截断、越界或边界输入测试，断言稳定错误类别/位置和失败原子性。
4. 与 ASCII、Binary Token、BOS 及混合编码上下文的交互行为符合规范。
5. 测试已实际通过，并在矩阵中关联测试名、实现位置和证据。
6. 不存在未解释的规范差异；若规范允许实现选择，必须记录所选策略。

最终验收要求：所有适用规范项均为 conformant；所有不纳入范围的扩展均明确列出理由；Lexer 与 Parser Go 语句覆盖率仍保持 100.0% 门禁，但仅作为独立质量指标。

## 2. 范围与排除项

### 纳入范围
- ASCII lexical conventions：空白、注释、十进制/基数数值、名称及转义、字符串、定界符、token 边界、EOF 与源位置。
- 结构语法：顶层对象序列、原子对象、数组、过程、字典操作数结构、嵌套、对象执行/字面属性及语法错误。
- Binary Token Encoding：PLRM §3.14.1 标准 token 类型 132–146、149，数值表示、名称引用、字符串和 homogeneous number array。
- Binary Object Sequence Encoding：PLRM §3.14.2 token 类型 128–131，normal/extended header、字节序、对象记录、引用、数据区、native real 和完整边界验证。
- ASCII / Binary Token / BOS 混合输入流：扫描切换、负载隔离、token 边界、源位置和 resolver 行为。
- 解析 API、系统名称 resolver、深度限制、错误恢复/失败原子性、真实文件及 fuzz 稳健性。

### 明确排除
- Display PostScript 专有 Binary Token 147/148：不是 PLRM 第三版标准 PostScript LanguageLevel 3 语法；保持明确 unsupported，不计入标准目标分母。
- DSC 注释元数据（如 %%BoundingBox、%%LanguageLevel）：作为注释/文档约定处理，不属于 PostScript 语言 token/结构语法。
- 操作符执行语义、栈效果、字典查找执行、图形状态、字体和图像渲染：不属于 Lexer/Parser 覆盖率；后续单独验收。
- 第三方解释器私有编码扩展（例如非 PLRM BOS 对象类型）：不纳入标准语法，除非另立扩展规范与兼容目标。

## 3. 大阶段路线图

| 阶段 | 目标 | 当前基线 | 退出标准 |
|---|---|---|---|
| P0 范围与度量冻结 | 冻结 PLRM LL3 范围、分母、状态定义和证据规则 | 本路线图建立 | 矩阵每项可追溯；排除项有理由 |
| P1 ASCII 词法完整性 | 完成 §3.2 每项 lexical production/convention | Increment 1376、1523 已审计；清单主体已测试 | 规范映射、正反边界测试、源位置全部 conformant |
| P2 结构 Parser 完整性 | 完成原子对象、复合结构、嵌套和语法诊断 | Increment 1526 已审计；现有 Parser 清单主体已覆盖 | AST 属性/Token span/错误边界完整且 conformant |
| P3 Binary Token 完整性 | 完成 §3.14.1 标准 token 132–146、149 | Increment 1524 已审计；主体实现和测试已存在 | 全类型/表示/属性/截断/后续 token 矩阵全部 conformant |
| P4 BOS 完整性 | 完成 §3.14.2 四种 BOS 编码和全部标准对象记录 | Increment 1377、1525 已审计；实现及边界测试已大量覆盖 | header、记录、引用、共享数据区、循环/深度、端序全部 conformant |
| P5 混合编码与解析集成 | 验证 ASCII/Binary Token/BOS 连续交织和 resolver | 受控混合样例及 native mixed binary-token 样例已有；BOS 原生外部样本仍缺 | 多种真实来源文件通过，源码跨度和 AST 一致性通过 |
| P6 真实语料与差分验证 | 建立可追溯 PS/EPS/LL2/LL3 corpus；逐文件解析 | 公有领域 ASCII/EPS 与原生 mixed-token 样例已有 | 至少覆盖 LL1 ASCII、LL2/3 binary token、BOS、混合编码；来源/许可/哈希/预期结果记录完整 |
| P7 稳健性与回归封口 | Fuzz、截断扫描、深度/资源上限、确定性错误、跨 API 一致性 | 现有 bounded fuzz 与测试基础已存在 | 固定 fuzz corpus、回归、无 panic/死循环/越界；所有边界有规范映射 |
| P8 100% 解析验收 | 冻结矩阵并生成可复核报告 | 尚未验收 | 适用项 100% conformant；Lexer/Parser Go 覆盖率 100%；语料、fuzz、完整测试通过；差异清零或正式豁免 |

阶段不是简单重做顺序。已存在可靠证据的项保持已完成；后续只处理未完成或证据不足的缺口，不重复添加测试。

## 4. 当前差距（基于 main 上的现有矩阵）

### 已有实现/证据基础
- ASCII 词法 §3.2 及结构 Parser：有逐项追溯审计（Increment 1523、1526）和集中式测试。
- Binary Token §3.14.1：有追溯审计（Increment 1524），标准 token 132–146、149 已纳入实现/测试；147/148 明确排除。
- BOS §3.14.2：有追溯审计（Increment 1377、1525），normal/extended header、四种 token 编码、对象记录、数组/字符串/名称引用和边界校验已有测试。
- Lexer / Parser Go 语句覆盖率 100% 曾有 CI 门禁证据；这不替代规范符合性验收。
- 公开领域 ASCII/EPS 语料、受控混合编码样例和原生 mixed ASCII/binary-token 样例已有 Parser 集成测试。

### 尚未关闭的明确缺口
1. **原生外部 BOS 文件语料缺失**：矩阵仍明确标记未取得原生包含 BOS 的外部真实 LanguageLevel 2/3 文件。需要查找来源、许可和字节级样本；若无法获得，应以公开规范样例/独立生成的可追溯样本补足，并将“真实外部 BOS 文件”列为限制而不是伪称完成。
2. **混合编码真实文件广度不足**：当前有受控 ASCII 派生混合样例及原生 mixed binary-token 样例；仍需验证真实文件中 BOS 与 ASCII/Binary Token 的相邻/交错场景。
3. **矩阵状态需要最终统一**：历史文档包含不同时间的状态快照；必须逐项核对实现、测试名称和最新实际测试证据，将 implemented/tested 与 conformant 区分。
4. **最终规范差异清单未封口**：需对照 PLRM 表格/字段约束重新做全量差异审计，确认没有仅有实现但缺少可证明测试的要求项。
5. **语料与验收报告自动化不足**：需要固定样本清单、来源/许可/哈希、解析结果断言，以及可重复的解析覆盖报告。

当前不对语言解析覆盖率给出虚构百分比。现阶段可确认的是实现广度和若干 Go 代码覆盖率门禁；规范项最终百分比须在逐项证据清点后计算。

## 5. 后续增量执行顺序

- Increment 3495（VM not/bitshift typecheck）保留为已实现待用户测试反馈的非解析工作；不再扩展新的 VM 操作符任务，除非解析主线阶段性封口或用户明确要求。
- Increment 3496：建立解析 100% 规范项的机器可追溯基线，逐项提取 SYNTAX_SUPPORT 矩阵中的状态、规范章节、测试和未完成项；确认当前真正分母与所有 open gaps。
- Increment 3497：专攻原生外部 BOS / LL2/LL3 语料的来源审计与接入。
- Increment 3498：专攻混合 ASCII/Binary Token/BOS 真实样本及连续流集成矩阵。
- Increment 3499：按审计结果补齐证据不足的 ASCII/Parser/Binary Token/BOS 规范项（一次只修一个明确缺口）。
- Increment 3500：解析 fuzz corpus、边界/资源限制和失败稳定性封口。
- Increment 3501：最终矩阵重审与 100% 报告；未满足项不得标记 100%，需继续拆分增量。
- 之后继续以解析缺口为最高优先级，直到 P8 通过；再恢复 VM 语义等其他主线。

## 6. 每个增量的执行纪律

- 直接在 main 工作，不创建分支；忽略 CI 结论（遵循当前项目工作约束），以用户反馈的本地全量测试结果作为增量验收信号。
- 用户已反馈最新 main 全量测试通过时，不重复执行测试。
- Lexer 测试集中在 `lexer/lexer_test.go`，Parser 测试集中在 `parser/parser_test.go`；跨模块集成测试尽量沿用现有测试组织，不制造大量测试文件。
- 每个规范项必须记录 PLRM 引用、实现位置、测试名、状态和证据。
- 代码/文档修改前读取最新 main；提交后复核文件内容与提交 SHA。
- 不因追求数字而降低规范要求；unsupported/excluded 不混入标准 LL3 语法分母。


## 2026-12-24 — Increment 3496 audit closure and current execution state

- Increment 3496 is complete for its defined inventory/audit scope: `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` assigns stable IDs to 66 in-scope traceability rows (ASCII 12, Parser 11, Binary Token 13, BOS 18, mixed/API 5, corpus 4, reference vectors 2, robustness 1) across ASCII lexical conventions, structural Parser, standard Binary Token, BOS, mixed-stream/API, corpus, and robustness requirements.
- Existing implementation locations and consolidated regression test names were reconciled against `lexer/lexer.go`, `lexer/binary.go`, `parser/parser.go`, `lexer/lexer_test.go`, and `parser/parser_test.go`. No confirmed missing standard ASCII production, structural Parser rule, Binary Token form, or BOS record rule was found that justifies speculative code changes in 3496.
- This is completion of the traceability inventory, **not** a 100% conformance declaration. The inventory deliberately distinguishes tested evidence from conformant status.
- Confirmed open evidence gaps: (1) no qualifying native external BOS-containing PS/EPS document; (2) broader independently authored real-world mixed ASCII/Binary Token/BOS documents; (3) corpus manifest/report automation; (4) final normative difference closure.
- P0 scope/measurement baseline: complete for the defined target and exclusions. P1–P4 have substantial implementation and test evidence, but final conformant promotion remains pending P8 cross-check. P5–P7 remain open on corpus/robustness evidence. P8 is not started.
- Next active increment: **3509 — BOS top-level tag byte-domain conformance**, while continuing native external BOS corpus discovery. Keep parser-language conformance above VM operator work until P8 acceptance.


## 2026-12-24 — Increment 3497 progress

- Source discovery did not find a qualifying real-world external BOS PS/EPS document; real external BOS count remains 0.
- Added one independent PSCatLabs/pscat BOS reference vector to the existing Parser test, pinned to upstream commit `cea3fdc0f357480aefc929c267d68c99aa380f58`. This improves cross-implementation evidence but is not a real document corpus sample.
- The new Parser test has not yet received a user-reported local full-suite result. Do not reuse earlier test feedback for this new change.
- Increment 3497 is 67% complete for source audit/reference-vector integration; local validation and final corpus status update remain pending.


## 2026-12-24 — Increment 3497 completed; Increment 3498 active

- Increment 3497 completed at 100% after the user reported the full local Go test suite passed, including the independent BOS reference-vector regression.
- The independent BOS vector remains a reference vector, not an external document. Verified native external BOS document count remains 0.
- Increment 3498 added `testdata/postscript/manifest.json`, recording fixture paths, byte lengths, Git blob SHA-1, provenance, rights, parser tests and expected assertions; reference vector is categorized separately.
- Added `TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs` to existing `parser/parser_test.go`. It checks fixture presence, byte lengths, Git blob identities, inline vector length and category counts using only Go standard library packages.
- Increment 3498 progress: 70%; new manifest integrity test awaits user-reported local full-suite validation. Next after validation: continue PLRM normative difference audit, prioritizing any uncovered language production or binary encoding.
- Active increment: **3498 — Reproducible parser corpus manifest and evidence alignment**.

## 2026-12-24 — Current parsing increments after user validation
- Latest user feedback: full `go test ./... -count=1 -v -timeout 300s` passed; increments 3505–3507 are accepted, and prior pending 3495 is accepted.
- Increment 3508 adds the independent PSCatLabs/pscat little-endian BOS format-2 reference vector; two inline vectors are now tracked (big-endian type 128 and little-endian type 129). Its tests await the next user full-suite feedback.
- Increment 3509 audits the PLRM §3.14.6 top-level tag byte domain: all 256 values for all four BOS token encodings in Lexer; Parser boundary tags 0, 249, 250, 251 and 255.
- Native external BOS document count remains zero. Independent vectors are not reclassified as external documents. P5/P6 remain open pending qualifying real-world mixed-encoding/BOS corpus evidence.
- Active increment: 3509 — BOS top-level tag byte-domain conformance; do not claim overall 100% parsing coverage.
## 2026-12-24 — BOS byte-domain progress
- Increment 3508 verified after user full-suite pass: two independent inline byte-exact BOS vectors (types 0x80 and 0x81); still zero native external BOS documents.
- Increment 3509 verified after user full-suite pass: all 256 top-level tag byte values across token types 128–131 in Lexer and category boundary checks in Parser.
- Increment 3510 active: exhaustive low-seven-bit object type domain, both executable states and all four BOS encodings.
## 2026-12-24 — BOS type and real-scale domain audits
- Increment 3510 active pending validation: exhaust all BOS low-seven-bit object type codes and executable flag combinations.
- Increment 3511 active pending validation: exhaust the full 16-bit BOS real length/scale field across four encodings; scale 0 IEEE, 1–31 fixed-point, remaining values rejected.
- Keep external native BOS document count at zero until a qualifying independently authored document is verified.
## 2026-12-24 — BOS numeric and character length field domains
- Increment 3510 verified after user full-suite pass: object type code domain and executable attribute matrix.
- Increment 3511 verified after user full-suite pass: full 16-bit real scale field across all four BOS encodings.
- Increment 3512 active pending validation: full 16-bit string character-data length field across all four BOS encodings.
- Native external BOS document count remains zero; synthetic exhaustive field tests do not substitute for external corpus evidence.

## BOS real native-endian test correction
- Fixed Increment 3511 scale-zero test expectation for native-real encodings 130/131 to use host-native byte interpretation, matching the decoder and native-real regression.
- Fix commit `f1d0dafc9319b245a830cc94480e5e0d7ae5cc07`; fresh full-suite validation pending.

## 2026-12-24 — Increment 3512 BOS string-length fixture correction
- Fixed the exhaustive 16-bit string-length test fixture in `lexer/lexer_test.go`: it now uses the normal 4-byte BOS header through total sequence size 65,535 and the extended 8-byte header above that boundary.
- Root cause was test-only uint16 total-size wrap in `bosNormal` for lengths 65,524–65,535 (the header + 8-byte record + character data exceeds the normal-header limit); the production decoder's “sequence length is smaller than its header” rejection was correct for the malformed fixture.
- No production parser behavior changed. The exhaustive matrix still covers all 65,536 string lengths across BOS token types 128–131.
- Code commit: `6f325765dda7f1662db1bb00096fd5d212217e58`; increment-plan update: `2ceeff4976bdecf116847eefb7416a52633ee9fd`.
- Increment 3512 is VERIFIED after the user reported the latest main full suite passed; the corrected extended-header fixture is included in that validation.
- Overall language parsing coverage is not yet 100%; native external BOS documents remain unverified (count 0), and P5–P8 evidence closure remains open.


## 2026-12-24 — Increment 3513 BOS name-length domain
- Increment 3513 adds exhaustive signed 16-bit BOS name-length field tests for all four BOS encodings in the existing Lexer test file.
- Valid domains: positive character-data lengths 1–32767 and sentinel -1; invalid domains: 0 and -32768…-2.
- Status: IMPLEMENTED / VALIDATION PENDING / 90%. Await user local full-suite feedback; ignore CI.
- Native external BOS-containing document count remains zero. Synthetic exhaustive field tests do not close the P5/P6 external corpus gap.


## 2026-12-24 — BOS name-length coverage progress
- Increment 3513 verified after user-reported local full-suite pass.
- Increment 3514 adds Type 6 immediately-evaluated name boundary coverage for all four BOS encodings and both executable attribute states.
- Native external BOS-containing document count remains zero. Synthetic field-domain tests do not close the P5/P6 external corpus gap.
- Active increment: 3514. Do not claim overall LanguageLevel 3 parsing coverage is 100%.


## 2026-12-24 — BOS immediately-evaluated name coverage
- Increment 3514 verified after user-reported latest main full-suite pass.
- Increment 3515 exhaustively enumerates Type 6 signed 16-bit name-length fields for all four BOS encodings.
- Native external BOS-containing document count remains zero. Synthetic exhaustive tests do not close the P5/P6 external corpus gap.
- Active increment: 3515. Overall LanguageLevel 3 parsing coverage is not yet 100%.


## 2026-12-24 — Type 6 boundary fixture correction
- Corrected positive Type 6 name offsets in the Increment 3514 tests; the 16 reported failures originated in invalid fixture offsets, not the BOS decoder.
- Positive-length names now point to offset 8; -1 sentinel tests preserve the unsigned system-name index.
- Fix commit: `903d14d500e4124eab707c5bf40db22a2a63be7d`.
- Revalidation pending user local full-suite feedback.


## 2026-12-24 — Increment 3516 BOS record type/attribute domain
- Added exhaustive record type byte coverage (0x00–0xff) for token types 128–131, checking valid types, undefined types, and Executable bit semantics.
- 1,024 combinations in existing Lexer test file; no production changes.
- Code commit: `e923cd4f8a8211c33ba12fafbccefd0a5f367cb9`.
- Validation pending. Overall LanguageLevel 3 parsing conformance remains unaccepted; external corpus and P5–P8 evidence gaps remain open.


## 2026-12-24 — Validation status correction
- Increment 3514's post-correction retest repeated the same 16 failures. Its previous VERIFIED label is withdrawn until a test run is confirmed against main including fixture correction `903d14d500e4124eab707c5bf40db22a2a63be7d`.
- Increment 3514 remains validation-pending; do not count it as accepted evidence yet.


## 2026-12-24 — BOS validation and count-domain progress
- Increments 3514, 3515 and 3516 verified after the user reported the latest main full suite passed.
- Increment 3517 covers all nonzero normal-header top-level count bytes (1–255) across four encodings; validation pending.
- External native BOS corpus remains unverified; overall LanguageLevel 3 parsing conformance is not yet 100%.


## 2026-12-24 — BOS domain acceptance update
- Increments 3514, 3515 and 3516 are verified after the latest user-reported full-suite pass.
- Increment 3517 adds exhaustive nonzero normal-header top-level count coverage across all four BOS encodings; validation pending.
- This does not close the native external BOS corpus gap or P5–P8 evidence requirements; overall LanguageLevel 3 parsing conformance is not yet 100%.


## 2026-12-24 — BOS extended-header count field coverage
- Increment 3517 was accepted after user-reported full-suite pass.
- Increment 3518 covers every 16-bit extended-header top-level count field value for all four BOS encodings. The generated sequence contains one record: count 1 must decode; count 0 and counts 2–65535 must produce the corresponding lexical error.
- This exhaustively validates field interpretation and count-vs-record bounds; it does not claim to materialize valid sequences for every count value.
- Code commit: `4eff4b0bd3164a7ef6c7873bc0b359e92b74c9c2`. Validation pending.


## 2026-12-24 — BOS count-domain regression correction
- Corrected Increment 3517's test expectation to include the EOF token returned by `All()`. The failure was test-only, not a decoder defect.
- Fix commit: `e1321b6bcb6d77fe7fbe5ca295f4cbb6a0b88fe8`.
- Increment 3517 and Increment 3518 require fresh user local full-suite validation; no overall 100% conformance claim.


## 2026-12-24 — Increment 3519 BOS normal-header total-size domain
- Added exhaustive tests for every 16-bit normal-header total-size value across all four BOS encodings (262,144 combinations).
- Valid size 12 is checked with one integer object and EOF; all other field values are checked against the relevant header-size, top-level-count, or input-boundary rule.
- Invalid-value cursor recovery is asserted at the payload start. No production change and no new test file.
- Status: IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%. No local Go tests run; await user feedback. Ignore CI.
- Commits: `62852174f9f1b2744034ff35f03c2a04ab7a109d`, `8cea822b7934b0952e3e25f9597bdc5b8018cb2f`.
- Plan: `docs/plans/2026-12-24-bos-normal-header-size-field-domain-increment-3519.md`.



## 2026-12-24 — Increment 3520 BOS record tag-byte domain
- Added exhaustive coverage of all 256 first-record tag bytes across all four BOS encodings and asserted tag preservation.
- Added exhaustive coverage of all 256 subsidiary-record unused bytes; zero is accepted and 1–255 rejected, with error position and cursor rollback assertions.
- 2,048 encoding/field-position combinations. Reused the existing lexer test file; no production change or new test file.
- Status: IMPLEMENTED / VALIDATION PENDING / 80%. No Go tests run; await user feedback. CI ignored.
- Commit: `01382c4d247c175675317eef5119b8ef95079303`.
- Plan: `docs/plans/2026-12-24-bos-record-tag-byte-domain-increment-3520.md`.


## 2026-12-24 — User validation accepted for BOS increments 3517–3519
- User reported the complete local `go test ./... -count=1 -v -timeout 300s` command passed.
- Marked Increments 3517, 3518, and 3519 locally validated. No rerun; CI ignored.


## 2026-12-24 — Increment 3521 BOS record type/executable byte domain
- Added exhaustive coverage for all 256 object-record first-byte values (7-bit type code plus executable flag) across all four BOS encodings, 1,024 combinations.
- Validates supported object types, executable-bit decoding, undefined-type rejection, error position, and cursor rollback.
- Reuses the existing lexer test file; no production change or new test file.
- Status: IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%. No Go tests run; await user feedback. CI ignored.
- Code commit: `dd327576a532342ee3d390a802d11cd4c21d2b09`.
- Plan: `docs/plans/2026-12-24-bos-record-type-byte-domain-increment-3521.md`.


## 2026-12-24 — User validation accepted for BOS Increment 3520
- User reported the full local Go test command passed.
- Increment 3520 (BOS record tag-byte domain) marked locally validated. No rerun; CI ignored.


## 2026-12-24 — Increment 3522 BOS reserved object Length field domains
- Exhaustively tests all 65,536 Length values for Null, Boolean, and Mark records across four encodings (786,432 combinations).
- Confirms only zero is accepted and validates error categories, positions, and cursor rollback.
- Reuses the existing lexer test file; no production changes or new test file.
- Status: IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%. No Go tests run; await user feedback. CI ignored.
- Code commit: `287f40b6bd041e50b6bdb1eff4dc54173159f5f2`.
- Plan: `docs/plans/2026-12-24-bos-reserved-length-field-domain-increment-3522.md`.


## 2026-12-24 — User validation accepted for BOS Increment 3521
- User reported the full local Go test command passed.
- Increment 3521 (BOS record type/executable byte domain) marked locally validated. No rerun; CI ignored.


## 2026-12-24 — Increment 3523 BOS reserved Value field byte lanes
- Added byte-lane exhaustive coverage for the 32-bit Value fields of Null, Boolean, and Mark records across four BOS encodings, plus multi-byte/high-bit patterns.
- Verifies allowed values, lexical error categories, positions, and cursor rollback.
- This is byte-lane exhaustive coverage, not a full 2^32 Cartesian sweep.
- Reuses the existing lexer test file; no production changes or new test file.
- Status: IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%. No Go tests run; await user feedback. CI ignored.
- Code commit: `a921d2a0a59cef0ba2ea4058eb1eca8ca9b1118b`.
- Plan: `docs/plans/2026-12-24-bos-reserved-value-field-byte-lanes-increment-3523.md`.


## 2026-12-24 — User validation accepted for BOS Increment 3522
- User reported the full local Go test command passed.
- Increment 3522 (BOS reserved Length field domains) marked locally validated. No rerun; CI ignored.


## 2026-12-24 — Increment 3524 BOS Integer reserved Length field
- Extended the existing exhaustive reserved Length-field test to include Integer records.
- Covers the full 16-bit field across Null, Integer, Boolean, and Mark in all four BOS encodings (1,048,576 combinations).
- Checks zero acceptance, non-zero rejection, lexical error category, error position, and cursor rollback.
- Reuses the existing lexer test file; no production changes or new test file.
- Status: IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%. No Go tests run; await user feedback. CI ignored.
- Code commit: `c89dcb6c31817e138e127cdadc16499a0fd0bf05`.
- Plan: `docs/plans/2026-12-24-bos-integer-reserved-length-domain-increment-3524.md`.


## 2026-12-24 — User validation accepted for BOS Increment 3523
- User reported the full local Go test command passed.
- Increment 3523 (BOS reserved Value field byte-lane domains) marked locally validated. No rerun; CI ignored.


## 2026-12-24 — Increment 3525 BOS character-data offset byte lanes
- Added byte-lane exhaustive 32-bit offset tests for String, Name, and immediately evaluated Name records across four BOS encodings.
- Tests every byte value in each offset lane, with boundary, high-bit, and maximum-value patterns.
- Verifies the exact valid offset, out-of-range rejection, error category, error position, and cursor rollback.
- Reuses the existing lexer test file; no production changes or new test file.
- Status: IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%. No Go tests run; await user feedback. CI ignored.
- Code commit: `3bf38b53ef9a38532e1cc69c7625c4ebffe730ad`.
- Plan: `docs/plans/2026-12-24-bos-character-data-offset-byte-lanes-increment-3525.md`.


## 2026-12-24 — User validation accepted for BOS Increment 3524
- User reported the full local Go test command passed.
- Increment 3524 (BOS Integer reserved Length field domain) marked locally validated. No rerun; CI ignored.


## 2026-12-24 — Increment 3526 BOS Array offset byte lanes
- Added byte-lane exhaustive 32-bit offset tests for non-empty Array references across all four BOS encodings.
- Distinguishes unaligned offsets from aligned but out-of-range references, and verifies the valid zero-offset self-reference.
- Checks LexError type, error position, and cursor rollback. Reuses the existing lexer test file; no production changes or new test file.
- Status: IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%. No Go tests run; await user feedback. CI ignored.
- Code commit: `caf7b8619324a38deb180354fcb3d197e96673bd`.
- Plan: `docs/plans/2026-12-24-bos-array-offset-byte-lanes-increment-3526.md`.


## 2026-12-24 — User validation accepted for BOS Increment 3525
- User reported the full local Go test command passed.
- Increment 3525 (BOS character-data offset byte lanes) marked locally validated. No rerun; CI ignored.


## Increment 3525 fixture correction
- Corrected the test fixture to use three complete object records before character data at payload offset 24.
- Assertions distinguish record-region overlap, the valid offset, and sequence bounds failures. No production code changes.
- Await user local full-suite validation; no tests run. CI ignored.
- Fix commit: `d04c928930838fee05d081c34c67b8b299da95e4`.


## 2026-12-24 — Increment 3527 BOS Integer Value byte lanes
- Added byte-lane exhaustive 32-bit Integer Value tests across all four BOS encodings.
- Verifies signed int32 interpretation and int64 sign extension for all samples, including signed boundaries and asymmetric patterns.
- Reuses the existing lexer test file; no production changes or new test file.
- Status: IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%. No Go tests run; await user feedback. CI ignored.
- Code commit: `3e050cf8e18539f15c92119833b9aa9fd2c77e09`.
- Plan: `docs/plans/2026-12-24-bos-integer-value-byte-lanes-increment-3527.md`.
\n\n## 2026-12-24 — Increment 3536 verified; Increment 3537 active\n- Increment 3536 verified after user-reported latest-main full Go test pass; scope is standalone numeric Binary Token Value-byte-lane coverage (5,120 combinations), not full language conformance.\n- Increment 3537 is the active PLRM §3.14.1 Tables 3.25–3.26 field-level closure audit. Avoid duplicate matrices; add only evidence-backed missing cases in the existing Lexer test file.\n- The P5/P6 real-world corpus gaps and P7/P8 final robustness/normative closure remain open; no overall 100% claim.\n- Plan: `docs/plans/2026-12-24-plrm-binary-token-final-field-audit-increment-3537.md`.\n\n## 2026-12-24 — Increment 3537 Binary String payload byte-domain evidence\n- Added exhaustive payload-byte tests for standard Binary String types 142/143/144: all 256 byte values under 8-bit, big-endian 16-bit and little-endian 16-bit length encodings (768 cases).\n- Exact raw bytes, token span/cursor, following ASCII token and EOF are asserted in the consolidated Lexer test file.\n- Implementation is committed; await user-reported local full-suite validation. CI ignored.\n- This closes one narrow BT-06 evidence gap only; corpus/P5–P8 and final PLRM closure remain open.\n
## 2026-12-24 — Binary String closure and ASCII literal-string byte-domain task
- Increment 3537 verified after user-reported full-suite pass: 768 cases across Binary String token types 142/143/144.
- Increment 3538 extends lexical evidence to the ASCII parenthesized literal-string byte domain (256 byte values), including delimiter/escape behavior and source-position accounting.
- Overall LanguageLevel 3 conformance remains open; broader parser semantics, external corpus and final normative closure remain required. CI ignored.

## 2026-12-24 — Literal-string byte domain verified; hexadecimal-string audit started
- Increment 3538 verified after user-reported full-suite pass: all 256 byte values exercised in parenthesized literal strings, including escaping and line-ending normalization.
- Increment 3539 adds exhaustive high-/low-nibble byte-domain evidence (512 cases) for ASCII hexadecimal strings.
- This is incremental lexer evidence only; complete LanguageLevel 3 parsing conformance remains open pending remaining syntax, parser behavior, external corpus and final normative-difference review. CI ignored.

## 2026-12-24 — Hexadecimal-string byte domain verified; ASCII85 audit started
- Increment 3539 verified after user-reported full-suite pass: all byte values in both high- and low-nibble positions (512 cases), with whitespace, decoding, invalid-byte and closing-delimiter behavior.
- Increment 3540 adds exhaustive ASCII85 payload byte evidence for all 256 source byte values, including PostScript whitespace, digit alphabet, zero shorthand and invalid-byte rejection.
- These are scoped lexical evidence increments only; overall LanguageLevel 3 conformance remains open pending complete lexical/parser review, external corpus and final normative closure. CI ignored.

## 2026-12-24 — Hex-string composite delimiter precedence correction
- Increment 3539's byte-domain test now distinguishes hexadecimal payload bytes from composite delimiters recognized before hexadecimal scanning: `<<` and `<~`.
- This corrects test expectations only; lexer production code is unchanged. Revalidate Increment 3539 and 3540 together using the user's local full suite. Overall LanguageLevel 3 conformance remains open.


## 2026-12-24 — ASCII hexadecimal and ASCII85 byte-domain verification
- Increment 3539: VERIFIED after the user's full-suite pass, covering 512 high-/low-nibble byte cases and the composite delimiter precedence correction for << and <~.
- Increment 3540: VERIFIED after the user's full-suite pass, covering all 256 ASCII85 payload byte values and the corresponding decoding, rejection, token-boundary and stream-continuity behavior.
- Increment 3541: added a 425-case five-position ASCII85 tuple digit matrix, including exact uint32 decoding and leading-digit overflow boundary; awaiting user full-suite validation.
- Remaining roadmap work still includes full PLRM production-by-production reconciliation, Parser semantic closure, independently authored real PS/EPS and native BOS corpus evidence, and final normative-difference review. No overall 100% conformance claim is made.


## 2026-12-24 — ASCII85 complete- and partial-tuple digit-domain audits
- Increment 3541 VERIFIED after user-reported full-suite pass: 425 cases cover all 85 digit values at each of five complete-tuple positions and the uint32 leading-digit boundary.
- Increment 3542 adds 765 cases for all digit values at every present position in 2-, 3-, and 4-digit final tuples, including padded-value overflow and exact partial output length. Await user local full-suite validation.
- Overall LanguageLevel 3 parsing conformance remains open pending remaining lexical and parser requirements, external corpus evidence, and final normative review. CI ignored.


## 2026-12-24 — ASCII85 partial-tuple and adjacent-digit arithmetic
- Increment 3542 VERIFIED after user-reported full-suite pass: 765 cases cover every legal digit at every present position of 2-, 3-, and 4-digit final tuples, with trailing-`u` padding, overflow and exact output-length assertions.
- Increment 3543 adds 28,900 adjacent-digit pair combinations over all four adjacent positions of complete tuples, checking combined base-85 arithmetic, uint32 overflow, exact decoded bytes and stream boundaries. Await user local full-suite validation.
- Overall LanguageLevel 3 parsing conformance remains open pending remaining lexical/parser requirements, external corpus evidence and final normative review. CI ignored.


 
## 2026-12-24 — Increment 3543 accepted; Increment 3544 active
- User reported the latest-main `go test ./... -count=1 -v -timeout 300s` passed; accept Increment 3543 (28,900 adjacent ASCII85 digit-pair combinations) without rerunning tests.
- Increment 3544 adds the complementary six non-adjacent position pairs (43,350 combinations) to complete pairwise coverage across all ten position pairs in a five-digit tuple.
- Reuse `lexer/lexer_test.go`; no production change or new test file. Await user validation for Increment 3544; ignore CI.
- ASCII85 pairwise coverage remains sampled by pairwise position interactions, not exhaustive over all 85^5 tuples. Overall LanguageLevel 3 conformance remains open.


## 2026-12-24 — Increment 3544 pairwise test syntax correction
- User-reported build failure identified a Go parser error at the appended ASCII85 pairwise test boundary.
- Consolidated adjacent and non-adjacent digit-pair coverage into one test function spanning all ten position pairs (72,250 combinations); no coverage removed and no production changes.
- Fix commit: `b23bb5fc0c96fa7439cff6b98e84a18f16cd937f`.
- Await user local full-suite validation. No tests rerun; CI ignored.


## 2026-12-24 — Increment 3544 verified; Increment 3545 active
- Increment 3544 VERIFIED after the user-reported latest-main full-suite pass following its syntax correction: all ten complete-tuple digit-position pairs, 72,250 combinations.
- Increment 3545 adds 60 deterministic ASCII85 whitespace-placement cases: six PostScript whitespace bytes before and after each of five tuple digits. It checks decoded bytes, token spelling/span/cursor and following-token continuity.
- Reuses `lexer/lexer_test.go`; no production change or new test file. Await user validation; ignore CI.
- This is a bounded placement matrix, not exhaustive over arbitrary whitespace sequences or all ASCII85 tuples. Overall LanguageLevel 3 conformance remains open.


## Increment 3545 static correction
- Corrected the Go rune-literal escape spelling in the six-byte PostScript whitespace table after source review.
- Correction commit: `b8543bc08de95414acda38878f68d21b5d94a7b4`. User local full-suite validation remains pending.


## ASCII85 pairwise boundary assertion correction
- Fixed the Increment 3544 test oracle: token Text and End.Offset must stop immediately after `~>`, before the following separator whitespace. Expected offset is `len(source)-3`, not `len(source)-2`.
- This is test-only; no lexer implementation change. Commit: `b6981ca034d0324c5c40377ca57b62d6ae0c77a9`. Await user validation.


## Lexer test-oracle corrections
- User feedback exposed incorrect test expectations, not evidence of a production lexer regression: escaped `\\r` is data, the next raw CR is a physical line ending; `87cUR` decodes exactly four bytes (`Hell`).
- ASCII85 token boundary assertions now derive the expected end from the actual `~>` marker and emit detailed mismatch diagnostics.
- Fix commits: `b76e03bd`, `a1500690`. Await user local validation; no tests rerun.


## Literal-string newline oracle refinement
- Test fixtures now distinguish a backslash-r escape (CR data) from a backslash followed by an actual CR source newline (line continuation). The independent raw-CR-after-escaped-r case remains covered.
- ASCII85 whitespace expected payload is `Hell` on current `main`; reported `Hello` expectation implies stale local source.
- Commit `afe2c969`; await user validation.


## ASCII85 terminator boundary correction
- Exhaustive token-span tests now locate the closing marker using the last `~>` occurrence, because the opening `<~` plus a first payload digit `>` can otherwise look like `~>`.
- Literal String post-line-ending integer column assertions corrected to column 4.
- Commit `50b918af`; await user local validation.


## ASCII85 boundary oracle hardening
Expected token ends in exhaustive fixtures are now derived from their fixed trailing integer suffixes rather than delimiter searches. This removes ambiguity from payload bytes that resemble marker fragments. Commit `4a99737a`; local verification pending.

## Literal String continuation distinction
Continuation fixtures now place a physical line-ending byte immediately after the backslash. Escaped letters `n` and `r` remain data escapes and are tested separately. This is a test-fixture correction; production lexer behavior was not changed. Commit `e32401c0`; validation pending.


## 2026-12-24 — Increment 3560 literal-string escape byte-domain audit
- Added exhaustive evidence for all 256 byte values immediately following a backslash in a parenthesized literal string, plus octal escape width/value and LF/CR/CRLF continuation-position boundaries.
- The audit found no confirmed production defect; changes are consolidated in the existing Lexer test file.
- Increment 3560 awaits user-reported local full-suite validation. CI is ignored.
- This closes only the bounded escape-follower domain; nested-string combinations, normative production reconciliation, parser closure, and independent real-world mixed-encoding/BOS corpus evidence remain open. No overall 100% parsing-conformance claim is made.


## 2026-12-24 — Increment 3560 literal-string audit reconciled
- The proposed exhaustive escape-follower, octal-width, and line-continuation tests were found to duplicate existing consolidated Lexer evidence.
- Existing tests already cover the full 256-byte follower domain, all 512 three-digit octal values, 1–4 digit boundaries including 0xff, and LF/CR/CRLF continuation positions.
- Temporary duplicate tests were removed; no lasting code/test change. Increment 3560 is closed as a traceability audit, not a new coverage increment. CI ignored.


## 2026-12-24 — Increment 3561 Ghostscript cross-implementation BOS vectors
- Added two independently generated 74-byte normal-header BOS reference vectors from Ghostscript 10.05.1, covering format-1 big-endian and format-2 little-endian.
- The existing Parser test now checks a mixed object graph (integer, literal name, string, nested boolean array and null), tag/count/size metadata, and AST materialization.
- This is cross-implementation evidence only. Native external BOS-containing PS/EPS corpus requirement CORPUS-03 remains open; no overall 100% claim is made. Local Go validation is pending and CI is ignored.


## 2026-12-24 — Increment 3562 decimal digit dispatch correction
- Corrected the exhaustive first-byte dispatch test oracle for ASCII 0–9: these are valid one-digit decimal Integer tokens, not executable Names.
- No production behavior changed; the remaining 246-byte dispatch assertions are unchanged.
- Await user local full-suite validation; CI results are ignored.


## 2026-12-24 — Increment 3562 verified; Increment 3563 active
- Increment 3562 is VERIFIED from the user's reported latest-main full-suite pass; no test rerun. The 256-byte first-byte dispatch test correctly classifies ASCII digits as Integer, the delimiter truncation fixture uses `>>>`, and the Ghostscript mixed-object BOS vectors are included in the validated suite.
- Increment 3563 prioritizes the remaining native external BOS corpus evidence gap (CORPUS-03/BOS-10). Initial GitHub source search did not identify a qualifying document; implementation references and generated reference vectors do not satisfy this requirement.
- No overall 100% LanguageLevel 3 parsing-conformance claim is made. Final PLRM reconciliation, real-world mixed-encoding/BOS corpus evidence, Parser semantic closure and P8 acceptance remain required.

## 2026-12-24 — Increment 3577 current state

- Increment 3576 completed a second targeted public-source search for native BOS-bearing PS/EPS documents; no qualifying independently authored, redistributable document with original bytes was found. Native external BOS document count remains 0; BOS-10/CORPUS-03 remain open-evidence.
- The six Tier-1 fuzz command target names in `docs/POSTSCRIPT_FUZZING_PLAN.md` were checked against declarations in `lexer/lexer_test.go` and `parser/parser_test.go`; all six exist. This verifies command spelling only, not campaign execution.
- Increment 3577 records the exact declaration audit and reconciles the historical syntax-support note for Increment 3566 with the subsequent user-reported full-suite pass.
- Current accepted test signal: user reports `go test ./... -count=1 -v -timeout 300s` passed on latest main. Do not rerun solely for this documentation increment; CI remains ignored.
- P0 scope/measurement baseline and the 66-row traceability inventory are established. P1–P4 have substantial assertion-level evidence but no final `conformant` promotions. P5/P6 remain open on native BOS and broader mixed-source corpus. P7 has deterministic tests and fuzz seeds; sustained fuzz campaign has not run. P8 final normative closure/report is not complete.
- Do not publish a numeric language syntax percentage or claim 100%. Keep implementation/test status separate from normative conformance.

### Remaining gates

1. Run and record all six 30-second fuzz commands in `docs/POSTSCRIPT_FUZZING_PLAN.md` on one exact main revision; add regressions for every finding.
2. Admit a provenance-/license-qualified native BOS-bearing PS/EPS document with original bytes, hash and parser assertions, or preserve BOS-10/CORPUS-03 as explicit open-evidence.
3. Broaden independently sourced original-byte mixed ASCII/Binary Token/BOS document coverage; current LCD fixture is reconstructed from a published hexdump.
4. Complete clause-by-clause PLRM mapping, positive/negative tests, diagnostics and implementation-choice review for all 66 stable IDs; promote rows only when all roadmap criteria are met.

## 2026-12-24 — Increment 3581 VM allocation boundary

- PLRM §3.14.2 requires BOS scanning to complete before execution and says local/global VM allocation mode at scan time applies to the entire composite graph.
- Existing Lexer/Parser pipeline consumes the complete BOS token and materializes its reachable graph before Interpreter dispatch; current single-token/truncation tests support scanner-before-execution ordering.
- Reviewed `vm/vm.go`, `vm/execution.go`, `object/object.go`; repository code searches for `AllocationMode`, `LocalVM`, `GlobalVM`, `local VM`, `global VM`, and `allocation mode` returned no matches.
- Current VM/object interfaces do not model local/global VM allocation state or scan-time allocation-mode snapshot. This is a VM memory-management gap, not a syntax/grammar parsing gap; keep it outside the parser coverage denominator and track separately for full interpreter conformance.
- Future VM implementation must snapshot allocation mode before BOS materialization and apply it to the root, subsidiary arrays and strings.
- No production/test source changes; do not claim allocation-mode conformance.

## 2026-12-24 — Increment 3582 BOS shared string identity gap

- PLRM §3.14.2 permits multiple references to the same composite value and explicitly encourages multiple name objects to share the same string value.
- Array reference identity and cycles are preserved through Lexer descriptors, Parser cycle-aware expansion, and `object.Convert` cache keyed by sequence/offset/length; existing Parser/object/VM tests cover shared arrays and cycles.
- Type-5 BOS string records currently become Go string contents without retaining original offset/length identity. `object.Convert` has no string-reference cache; `normalizeRuntimeObject` creates a fresh `object.String` per payload.
- This is an object/VM composite-value identity gap, not a lexical syntax parsing gap. BOS-05 still covers byte values and bounds; do not change the 66-row parser denominator.
- Next verification: construct two non-empty BOS string objects referencing the same exact data range, determine observable alias semantics against PLRM, then preserve reference metadata and test mutation visibility if required.
- No production/test source changes; no VM conformance claim.


## 2026-12-24 — Increment 3584 BOS shared name-string reference semantics

- PLRM Third Edition §3.14.2 permits multiple name objects to reference the same string value and explicitly recommends this because names are unique by definition.
- Added `TestInterpreterPreservesSharedBOSNameStringReference` to the existing `vm/vm_test.go`. Two literal BOS name records reference the exact same non-empty character-data range; the test exercises Lexer → Parser → `object.Convert` → Interpreter and confirms the resulting names compare equal with `eq`.
- This is name-value uniqueness, not mutable PostScript String aliasing. The referenced character bytes are immutable name spelling; the test does not require two Type-5 String objects to share mutable runtime storage.
- No production change and no new test file. Local validation is pending user feedback; CI is ignored.
- BOS-05 remains assertion-audited for byte offsets/ranges. This increment does not close native external BOS corpus evidence (BOS-10/CORPUS-03), sustained fuzz campaign (ROBUST-01), or final clause-level conformance for all 66 requirements.
- **Status: IMPLEMENTED / VALIDATION PENDING (90%).** Next: await the user's local full-suite result; then continue the finite PLRM gap audit, prioritizing any remaining true syntax/grammar omissions over runtime-only semantics.


## 2026-12-24 — Increment 3585 BOS executable attribute matrix fixture

- PLRM Third Edition §3.14: the first byte of each BOS object stores literal/executable in its high-order bit; the second byte is unused and must be zero. The structured-output Tag exception is limited to the single-object top-level representation.
- Hardened existing `lexer/lexer_test.go::TestLexBOSObjectExecutableAttributeMatrix`: executable state is written to `record[0]`; `record[1]` is explicitly zeroed and asserted before serialization.
- The production decoder continues rejecting non-zero unused Tag bytes. No new test file or production behavior change.
- **FIX APPLIED / LOCAL VALIDATION PENDING.** Await user-reported full-suite result. CI ignored.


## 2026-12-24 — Increment 3586 BOS top-level Tag byte-domain correction

- PLRM Third Edition §3.14: the Tag is carried in the second byte of the top-level object; only subsequent subsidiary records have a zero second byte. The structured-output operators commonly produce a one-element top-level array, but the tag location must not be inferred from top-level count.
- Corrected `lexer/binary.go::decodeBinaryObjectSequence`: record index 0 supplies `BinaryObjectSequenceData.Tag` regardless of `topCount`; every later record retains strict zero-byte validation.
- Existing exhaustive `TestLexBinaryObjectSequenceRecordTagByteDomainExhaustive` covers all 256 Tag byte values for all four BOS encodings and separately checks subsidiary-record rejection.
- **FIX APPLIED / LOCAL VALIDATION PENDING.** Await user-reported local full-suite result. CI ignored.

## 2026-12-24 — Increment 3587 corrective BOS Tag-scope interpretation

- Reconciled BOS Tag handling with PLRM Third Edition §3.14 / §3.14.2: `printobject` and `writeobject` produce a top-level array containing one object; the Tag occupies that object's otherwise-unused second byte. For general multi-object top-level arrays and subsidiary records, the second byte remains unused and must be zero.
- Superseded Increment 3586's interpretation that any first record may carry a Tag. The decoder again applies the Tag exception only when `i == 0 && topCount == 1`.
- The exhaustive Tag-domain fixture now uses a one-object top-level array; the subsidiary-byte sweep uses an actual subsidiary record, and the multi-object-root reserved-byte test remains.
- Corrective commits: `f8d5fca60457d8fb6901907f53297a7811f28720`, `199d5ed7710e57d7dc6de5bd5050c14f2936b01b`, `33bd8af9eda85e8a8c53decc3a32172f23dd5973`.
- **Validation pending:** await user local focused/full-suite results. This does not close BOS-10/CORPUS-03, ROBUST-01, or the 66-ID PLRM closure.

## 2026-12-24 — Increment 3588 BOS multi-object root reserved-byte validation

- Added an explicit early invariant check for the first record's second byte whenever the BOS top-level object count is not one. This enforces the unused-byte rule before the decoder computes the object-record boundary.
- Kept the Tag exception limited to the single-object structured-output form; subsidiary records remain strictly zero in the second byte.
- Strengthened the existing multi-object-root test across token types 128–131 to assert the specific positioned `LexError` and the valid zero-byte case.
- Commits: `f6e8cfce2b498a02af48cc346c1fe183007f0f21`, `7ecdc0a6eb1732bb3a54a144989e2ede9fc00583`.
- Validation pending user local test feedback; CI ignored.

## 2026-12-24 — Increment 3589 ROBUST-01 BOS root invariant seed

- User-reported latest-main full-suite pass accepted for Increment 3588; no duplicate execution.
- Added four malformed multi-object-root seeds (BOS token types 128–131) to `FuzzDecodeBinaryObjectSequenceBounds`, plus an explicit assertion that a nonzero first-record second byte produces the unused-Tag rejection.
- This improves deterministic fuzz seed coverage of the Increment 3588 regression but does not close ROBUST-01: all six bounded mutation campaigns still need recorded local execution results.
- Commits: initial seed/invariant `e60aefbd4de8732a3d931a9b541dc9e30100647e`; precondition refinement `6fd58567119a970d64ba301812448e73b3d2de7f`. The assertion is scoped to valid BOS token types and a top-level count that fits the supplied record area. Await local full-suite validation; CI ignored.

## 2026-12-24 — Increment 3590 Lexer public API parity fuzz invariant

- User-reported latest-main full-suite pass accepted for Increment 3589; no duplicate execution.
- Extended `FuzzLexerArbitraryByteInputDoesNotPanic` to compare the bulk `All()` API with incremental `Next()` calls across arbitrary bytes: matching first `LexError` or identical full token stream through EOF is required.
- This increases ROBUST-01's invariant coverage but does not close the six-target mutation-campaign requirement.
- Commit: `72d66e30040d80a4c11f32b13cea385ee8763afa`. Await local full-suite validation; CI ignored.


## 2026-12-24 — Increment 3606 validation checkpoint

- User reports `go test ./... -json -timeout=300s` passed on current `main`; accept this as verification of Increment 3605's FF comment-boundary regression without rerunning.
- Increment 3605 is VERIFIED / 100%. The regression remains in existing `vm/vm_test.go`; no additional test file was introduced.
- Continue remaining PLRM scanner/source/string/file tokenization audit as the next language-conformance task. Keep scanner configuration and interpreter runtime behavior distinct from grammar coverage.
- CORPUS-03 (qualifying native external BOS corpus) and ROBUST-01 (six bounded Tier-1 mutation campaigns) remain open. CI ignored.



## 2026-12-24 — Increment 3606/3607 high-byte token boundary

- Scanner parity audit confirmed whitespace and CR/LF/CRLF/FF comment boundaries across Lexer and VM token paths.
- Found and corrected the VM string-token classification mismatch for high regular bytes: only 0x80–0x9F are Binary Token introducers; 0xA0–0xFF must remain ordinary regular bytes.
- Regression is grouped in existing `vm/vm_test.go`; no test file proliferation.
- Increment 3606 audit complete / 100%. Increment 3607 implementation complete, validation pending / 80%.
- Do not claim final 100% language conformance until remaining PLRM difference audit, qualifying external corpus, and ROBUST-01 evidence gates are closed. CI ignored.


## 2026-12-24 — Increment 3607/3608 token high-byte coverage

- Increment 3607 fix was validated by the user's report that `go test ./... -json -timeout=300s` passed completely.
- Increment 3608 extends the regression to all 96 ordinary high bytes 0xA0–0xFF. It verifies exact name preservation and whitespace-terminator consumption.
- No new test file. Increment 3608 validation pending. CI ignored.


## Increment 3609 — token API delimiter parity

- Expanded string-form `token` boundary coverage for consumed closing delimiters and preserved opening/name/comment delimiters.
- Tests remain in the existing VM test file. Awaiting validation before closure.


## Increment 3610 — Binary Token prefix domain

- Added exhaustive byte-domain classification and whitespace/comment-prefix tests for string-form token's Binary Token prefix probe.
- Validation pending; existing VM test file reused.

## 2026-12-25 — Lexer name boundary coverage (Increment 3655/3656)

- Increment 3655's 5,840 octal escape prefix/suffix combinations were validated by the user's report that `go test ./... -json -timeout=300s` passed completely.
- Increment 3656 adds 48 name-scanner boundary cases across all 16 PostScript whitespace/delimiter bytes and all three name forms. Validation is pending.
- Tests remain grouped in the existing `lexer/lexer_test.go`; no production change or new test file. CI ignored.


## 2026-12-25 — Increment 3657 mixed-stream evidence

- Extended the existing Parser cross-implementation test to parse Ghostscript 10.05.1's 74-byte big- and little-endian BOS reference vectors between ASCII prefix and suffix objects.
- Assertions cover five top-level roots, the nested BOS object graph, exact BOS source bytes/span, and correct scanning of trailing ASCII objects.
- This strengthens MIX-01/P5 integration evidence but does not satisfy CORPUS-03: the vectors are independently generated reference vectors, not external PS/EPS documents. No qualifying external BOS-containing document was found in the targeted search; retain the explicit limitation.
- Existing `parser/parser_test.go` reused; no production changes or new test files. Validation pending user-reported full-suite result. CI ignored.


## 2026-12-25 — Increment 3658 CORPUS-03 evidence re-audit

- Increment 3656 (48 Lexer name/delimiter cases) and Increment 3657 (Ghostscript BOS vectors embedded in ASCII/BOS/ASCII streams) are VERIFIED based on the user's latest full-suite pass reports.
- Repeated targeted web/GitHub search for external BOS-containing PS/EPS documents and structured-output generator references. Found normative PLRM material and implementation/generator code, but no qualifying original document bytes with provenance and redistributable rights.
- Preserve the evidence boundary: 2 external documents, 1 reconstructed external sample, 2 independent reference vectors, 0 native external BOS documents. CORPUS-03 remains open and is not replaced by synthetic fixtures.


## 2026-12-25 — Increment 3659 coverage diagnostics

- The coverage gate now prints the per-function `go tool cover -func` rows below 100.0% when either Lexer or Parser misses its threshold. This gives subsequent coverage work actionable function-level targets.
- Successful runs still report only the package total. The two independent 100.0% thresholds are unchanged.
- Validation is pending: the user's reported full Go test pass does not imply that `coverage.sh` or coverprofiles were run. Do not mark statement coverage 100.0% without both package reports.


## 2026-12-25 — Increment 3660 source-range coverage diagnostics

- When a Lexer or Parser package misses 100.0%, `coverage.sh` now reports zero-count coverprofile blocks as `file:startLine-endLine`, alongside the per-function summary. This should make uncovered code directly actionable.
- The package gates remain independent and unchanged. No coverage result is inferred from `go test ./...` alone.
- Shell/profile validation and a Go-enabled `./coverage.sh` run remain pending.


## 2026-12-25 — Increment 3661 coverprofile parser correction

- Fixed the source-coordinate splitter in `coverage.sh`: AWK now uses `[.]` for the literal separator between line and column, not the wildcard regex `.`.
- No coverage result is inferred; shell/profile and Go-enabled coverage validation remain pending.
