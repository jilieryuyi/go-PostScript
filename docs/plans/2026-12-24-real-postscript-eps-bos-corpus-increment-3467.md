# 真实 PS / EPS / BOS 样例集与可复现验证（Increment 3467）

日期：2026-12-24  
分支：main  
目标：建立来源、许可、字节身份、文件类别和解析预期可审计的真实文档样例集；严格区分真实原始样例、真实混合编码样例、派生变体和人工构造 BOS fixture。

## 本增量结果摘要

- 盘点现有 `testdata/postscript/`，确认此前已存在真实公有领域 PS、原生混合 ASCII/二进制 token PS，以及单独的人工构造 BOS fixture 测试。
- 新增一个 183-byte、来源固定到 Tex Live 仓库 commit 的真实公有领域 EPS 文件 `testdata/postscript/test-simple.eps`。
- 新增 `TestParseSourcePublicDomainSimpleEPSCorpus` 到现有 `parser/parser_test.go`；通过公开 `ParseSource` 检查根节点数量、操作符可执行属性和 token 原始字节跨度。
- 更新 `testdata/postscript/README.md`，记录 EPS 来源 commit、upstream blob SHA、作者声明和公有领域依据。
- **未找到经验证的真实 BOS（二进制对象序列）外部文档文件。** 不把 `lcd_binary.ps`（binary tokens，不是 BOS）或人工构造 BOS tests 冒充真实 BOS 样例。
- 新 EPS fixture 和测试是本轮新改动，用户本轮全量测试反馈发生在这些改动之前，因此仍须等待下一次全量测试反馈。
- **当前状态：IMPLEMENTED / STATIC PROVENANCE CHECK PASSED / VALIDATION PENDING。**

## 样例清单

| ID | 文件/样例 | 类别 | 来源与许可 | 字节身份/状态 | 解析覆盖 |
|---|---|---|---|---|---|
| PS-PD-001 | `testdata/postscript/doretree.ps` | 真实 PS，ASCII | Jesse Don Hickson III；文件内 2000-02-23 公有领域声明；Ghostscript 文档也标为 public domain | 137,290 bytes；已纳入仓库；上游来源及独立权利依据见 corpus README | 已有 `TestParseSourcePublicDomainDoreTreeCorpus` |
| PS-MIX-001 | `testdata/postscript/lcd_binary.ps` | 真实社区样例，ASCII + binary tokens（0x92 system-name） | Thomas W. 的 Code Golf Stack Exchange 回答；CC BY-SA 3.0 时期用户贡献；README 记录 attribution | 52 bytes；按公开完整 hexdump 重建；下载列表大小吻合但未能独立下载作逐字节比较；字节 provenance 限制必须保留 | 已有 `TestParseSourceNativeMixedBinaryTokenCorpus`，使用 PLRM system-name resolver |
| EPS-PD-001 | `testdata/postscript/test-simple.eps` | 真实 EPSF-3.0，ASCII | Karl Berry；文件本身声明 public domain；Tex Live source pinned commit | 183 bytes；upstream blob SHA `10a06d16543b3f94677b838947a99554b391cb0e`；本仓库 fixture 逐字节复制 | 本轮新增 `TestParseSourcePublicDomainSimpleEPSCorpus` |
| PS-DERIVED-001 | DoreTree controlled mixed-token variant | 从真实 PS 派生的测试变体，不是原生外部文件 | 以 PS-PD-001 为输入，在测试运行时替换一个 ASCII 整数序列为 binary integer token | 仅运行时内存构造，不另存为 corpus 文件 | 已有 `TestParseSourcePublicDomainDoreTreeMixedBinaryTokens`；单独计数 |
| BOS-SYN-001 | Parser/lexer tests 内的 BOS byte fixtures | 人工构造 BOS 边界 fixture | 项目测试代码生成，无外部原始文档来源 | 多组 header、record、reference、cycle、truncation fixtures | 仅计入 synthetic fixture，不计入真实样例通过率 |
| BOS-REAL-001 | 尚无 | 真实 BOS 外部文件 | 未发现同时具备可验证原始字节、来源和许可的样例 | **缺口开放** | 不统计为通过或失败 |

## 来源核验与许可说明

### PS-PD-001 — Dore Tree

- 文件内包含作者 Jesse Don Hickson III 的公有领域声明，日期为 2000-02-23。
- Ghostscript 文件清单明确指出 `doretree.ps` 为 public domain。
- 本仓库 README 已记录原始文件来源与独立佐证。
- 不把 Ghostscript 发行版中其他示例文件的许可推定为相同。

### EPS-PD-001 — epstopdf simple test

- 上游固定地址：`https://raw.githubusercontent.com/texlive/texlive-source/41c7068aea2af2c2684fe08c6d48722a94589e91/extra/epstopdf/test-simple.eps`
- 固定上游仓库：`texlive/texlive-source`；commit `41c7068aea2af2c2684fe08c6d48722a94589e91`。
- 上游 blob SHA：`10a06d16543b3f94677b838947a99554b391cb0e`；长度 183 bytes。
- 文件内容本身明确声明 public domain；上游 epstopdf README 也说明测试文件为 public domain。
- 样例覆盖 EPSF-3.0、DSC BoundingBox/Creator/Title comments 和最小 PostScript 图形操作符。
- 不将其作为渲染 golden image；当前验证只针对结构解析。

### PS-MIX-001 — lcd_binary.ps

- 保留现有来源和许可记录：完整 hexdump 来源、52-byte 长度、8 个 0x92 system-name binary tokens。
- 其分类为 binary tokens，不是 Binary Object Sequence。PLRM §3.14.2 的 BOS 是另一种完整 executable-array 编码，不能混淆。

## 可复现验证

从仓库根目录运行：

```sh
go test ./parser -run 'TestParseSource(PublicDomainDoreTreeCorpus|PublicDomainDoreTreeMixedBinaryTokens|NativeMixedBinaryTokenCorpus|PublicDomainSimpleEPSCorpus)$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

说明：
- 第一条只验证 corpus 定向回归；第二条是本增量验收命令。
- 运行前确认 `testdata/postscript/README.md` 所列文件都存在。
- 不要求 Ghostscript 作为项目运行时依赖；Ghostscript/epstopdf 上游仅作为样例来源与格式参考。
- 用户本轮“全量测试通过”反馈早于 EPS 新文件和新测试提交，不作为本轮变更的验证结果。
- 未运行的真实 BOS 样例不纳入通过率分母。

## 真实样例统计（按本增量定义）

- 已收录真实外部 PS：1 个（公有领域）。
- 已收录真实外部 EPS：1 个（公有领域）。
- 已收录原生混合 ASCII/binary-token PS：1 个（hexdump 重建，来源限制见 README）。
- 真实 BOS 外部文件：0 个。
- 派生 mixed-token 变体：1 个（不计入真实样例）。
- 人工构造 BOS fixture：多组（不计入真实样例）。
- 新 EPS 样例的测试状态：等待用户全量 Go 测试反馈；现有 PS 与 mixed-token 测试此前已有全量测试通过反馈。
- 这些计数是当前仓库 corpus inventory，不等同于语言规范覆盖率、Go statement coverage 或完整 PostScript 兼容率。

## 本增量修改清单

- 新增 `testdata/postscript/test-simple.eps`（183 bytes，public domain）。
- 更新 `testdata/postscript/README.md`，添加来源、固定 commit、upstream blob SHA、权利说明。
- 更新既有 `parser/parser_test.go`，增加 `TestParseSourcePublicDomainSimpleEPSCorpus`；未新增测试文件，未改生产代码。
- 真实 BOS 样例仍为 research gap，不伪造、不从人工 fixture 推断外部兼容性。

## 验收状态

- [x] 核对已有真实 PS 和原生混合 binary-token PS 样例的来源说明。
- [x] 找到并固定真实公有领域 EPS 样例的上游版本及字节长度。
- [x] 将 EPS fixture 加入既有 corpus 目录。
- [x] 在既有 Parser 测试文件添加 public ParseSource 回归。
- [x] 更新 corpus provenance README。
- [x] 确认真实 BOS 与 binary token 是不同格式；当前真实 BOS 样例数为 0。
- [x] 用户反馈新增 EPS fixture 和 Parser test 之后的全量 go test ./... -count=1 -v -timeout 300s 已全部通过；未重复执行。
- **状态：VERIFIED / 100%（仅本次真实 PS/EPS corpus parser 验证范围）。**

## 后续结果

Increment 3468 已继续追查真实 BOS 来源，并新增 EPS Parser→Object 与 ASCII Parser→Object→VM 交界测试。真实外部 BOS 文件仍为 0；详情见 docs/plans/2026-12-24-bos-discovery-and-parser-object-vm-boundary-increment-3468.md。
