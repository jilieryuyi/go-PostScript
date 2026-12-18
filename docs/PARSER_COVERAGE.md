### Increment 91 — exact CI evidence

- Go CI Run `50286450124` (#1605), Job `155105505945`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50286450116` (#1219), Job `155105504853`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go test output or coverage profile is available. Test code remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — Overlapping BOS nested-reference independence increment 91

- Strengthened `TestParseBinaryObjectSequenceOverlappingArrayRanges`: overlapping top-level array ranges now share a nested Type 9 array record, itself referencing integer 11.
- Verified three independent materializations of that nested record, then mutated one leaf and asserted the other two copies remained unchanged.
- No production changes, no new test function or file. Test commit: `60f7932aad0b8f13d5034f9edeb5d20d8664fbe9`; plan: `docs/plans/2026-12-18-parser-coverage-increment-91.md`.
- Go tests and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.

### Increment 90 — exact CI evidence

- Go CI Run `50286012588` (#1604), Job `155104058175`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50286012664` (#1218), Job `155104056788`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go test output or coverage profile is available. Test code remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — BOS reference metadata rollback increment 90

- Extended `TestParseBinaryObjectSequencePreservesCursorOnMaterializationFailure` with a Type 9 object whose valid reference range has `BinaryObject.Length=2` but `BinaryArrayReference.Length=1`.
- Existing rollback assertions verify SyntaxError, BOS source position, and unchanged parser cursor.
- No production changes, no new test function or file. Test commit: `f0f93beba855716c9ae7bfbb483fd4ceb7c1a93b`; plan: `docs/plans/2026-12-18-parser-coverage-increment-90.md`.
- Go tests and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.

### Increment 89 — exact CI evidence

- Runner Diagnostic Run `50285698974` (#1217), Job `155102959612`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Go CI Run `50285698609` (#1603), Job `155102961588`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go test output or coverage profile is available. Test code remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — BOS empty-reference offset boundaries increment 89

- Extended `TestParseBinaryArrayReferenceAtEndWithZeroLength` with zero-length reference offsets 0, interior offset 1, and exact-end offset 2.
- Each case asserts successful parsing, an empty ArrayNode, and unchanged BinaryArrayReference offset/length metadata.
- No production changes, no new test function or file. Test commit: `45f5e54e321c44bbf2a22ec57d9badff9a4f9cbe`; plan: `docs/plans/2026-12-18-parser-coverage-increment-89.md`.
- Go tests and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.

### Increment 88 — exact CI evidence

- Runner Diagnostic Run `50285373447` (#1216), Job `155101832182`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Go CI Run `50285373612` (#1602), Job `155101833615`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go test output or coverage profile is available. Test code remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — Shared nested BOS subtree increment 88

- Strengthened `TestBinaryObjectNodeSharedAndCyclicReferences`: two independent roots now share a Type 9 nested-array record, and each must materialize the full nested array -> integer 42 subtree.
- Retained the self-cycle bounded-termination case in the same test.
- No production changes, no new test function or test file. Test commit: `b440d2621fa3704ec02b91de6f7ac536feecf8a6`; plan: `docs/plans/2026-12-18-parser-coverage-increment-88.md`.
- Go tests and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.

### Increment 87 — exact CI evidence

- Go CI Run `50285042737` (#1601), Job `155100704065`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50285042522` (#1215), Job `155100702066`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go test output or coverage profile is available. Test code remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — Nested BOS reference-path unwind increment 87

- Expanded `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure` to use two nested sibling array branches: the first succeeds, while the second fails at a malformed leaf.
- The test asserts complete reference-path cleanup after unwinding, repairs the failing leaf, retries with the same map, and verifies both branches materialize.
- No production changes, no new test function or test file. Test commit: `e842650b1abbe7dd65b9ff5ed900e7f9df8918bc`; plan: `docs/plans/2026-12-18-parser-coverage-increment-87.md`.
- Go tests and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.

### Increment 86 — exact CI evidence

- Go CI Run `50284659037` (#1600), Job `155099403301`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50284659511` (#1214), Job `155099401371`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go test output or coverage profile is available. Test code remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — Parser array token depth-limit rollback increment 86

- Extended `TestParseObjectPreservesCursorOnInvalidArrayPayloads` with valid BOS and homogeneous-number-array payloads rejected at `depth == maxDepth`.
- Both cases assert `parseObject` returns an error while preserving the token cursor and parser depth. They exercise depth guards independently of malformed payload checks.
- No production changes, no new test function or test file. Test commit: `d83fd657a7f911a6bf333eaa6d64b4def2652127`; plan: `docs/plans/2026-12-18-parser-coverage-increment-86.md`.
- Go tests and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.

### Increment 85 — exact CI evidence

- Go CI Run `50284294811` (#1599), Job `155098165810`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50284295096` (#1213), Job `155098166002`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go test output or coverage profile is available. Test code remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — Parser nested BOS array execution attributes increment 85

- Extended `TestParseBinaryObjectSequencePreservesExecutableAttributes` with nested Type 9 references: executable parent / literal child and literal parent / executable child.
- Both nested references point to the same integer record; assertions verify each node's own execution flag and materialized scalar child.
- No production changes, no new test function or test file. Test commit: `ffddfee715a8626ce5356ac5e3de1551a6cd44a4`; plan: `docs/plans/2026-12-18-parser-coverage-increment-85.md`.
- Go tests and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.

### Increment 84 — exact CI evidence

- Go CI Run `50284087558` (#1598), Job `155097459154`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50284087507` (#1212), Job `155097457898`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go test output or coverage profile is available. Test code remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — Parser nested ASCII composite execution attributes increment 84

- Expanded the existing `TestParseASCIICompositeExecutableAttributes` to inspect nested bracket arrays, procedures, and dictionaries, including nested composite values inside procedures and dictionaries.
- Assertions verify literal arrays/dictionaries and executable procedures throughout the AST.
- No production changes, no new test function or test file. Test commit: `6ee2e1e264cfc90d6e4be6b1f0891b9667272800`; plan: `docs/plans/2026-12-18-parser-coverage-increment-84.md`.
- Go tests and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.

### Increment 83 — exact CI evidence

- Go CI Run `50283700759` (#1597), Job `155096133639`: failure; `steps=null`, `logs_url=null`; log fetch returned 404 BlobNotFound.
- Runner Diagnostic Run `50283700880` (#1211), Job `155096133408`: failure; `steps=null`, `logs_url=null`.
- No auditable Go test output or coverage profile; execution and coverage acceptance remain pending.

### Increment 83 — runner outcome

- Go CI #1597 Job `155096133639` and Runner Diagnostic #1211 Job `155096133408` both failed with `steps=null` and `logs_url=null`.
- Fetching the Go CI job log returned HTTP 404 BlobNotFound. No Go test output or coverage profile is available. Increment 83 test code remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — Parser BOS Type 6 encoded-name attribute increment 83

- Extended the existing `TestBinaryObjectNodeExecutableAttributeMatrix` with a Type 6 `EncodedSystemName{Literal:true}` case and outer `Executable:false`.
- Expected semantics remain `ImmediatelyEvaluatedName` and non-executable, proving Type 6 ignores the encoded Literal attribute.
- No production code, no new test function or test file. Test commit: `5aee1a160c78745e606790c7f5180c513cc335d1`; plan: `docs/plans/2026-12-18-parser-coverage-increment-83.md`.
- Go tests and coverprofiles remain unexecuted. Lexer/Parser 100% statement coverage remains unmeasured and unaccepted.

### Increment 82 — runner outcome

- Go CI #1596 Job `155094739207` and Runner Diagnostic #1210 Job `155094738443` both failed with `steps=null` and `logs_url=null`.
- No Go test output or coverage profile was produced. Resolver fallback test remains execution-unverified; Parser/Lexer 100% statement coverage remains unmeasured and unaccepted.

## 2026-12-18 — Parser unresolved BOS resolver fallback increment 82

- Added an end-to-end regression test for `ParseSourceWithSystemNameResolver` when the resolver declines all system-name indexes.
- The fixture covers Type 3 executable and Type 6 immediately-evaluated names; it asserts unresolved indexes remain 7/8 and token/executable semantics are preserved.
- Test remains in `parser/parser_test.go`; no production change or new test file.
- Test commit: `fdd2cbecee4a48beda739936ac4bace0b84fa230`; plan: `docs/plans/2026-12-18-parser-coverage-increment-82.md`.
- Tests/coverprofiles have not been executed. Lexer/Parser statement coverage remains unmeasured; 100% is not accepted.



### Increment 81 — runner outcome

- Go CI #1595 Job `155093450110` and Runner Diagnostic #1209 Job `155093449410` both failed with `steps=null` and `logs_url=null`.
- No Go test command or coverage artifact was produced. The metadata test is implemented but not execution-verified; Lexer/Parser 100% statement coverage remains unmeasured and unaccepted.
## 2026-12-18 — Parser BOS metadata consolidation increment 81

- Reviewed the existing consolidated `TestBinaryObjectNodeRejectsInvalidLengthMetadata` matrix and removed a redundant standalone test instead of increasing parser test-file fragmentation.
- Added the missing Type 6 (`ImmediatelyEvaluatedName`) encoded-system-name case whose length metadata does not use the required `0xffff` sentinel.
- Test remains in `parser/parser_test.go`; no production code or new test file.
- Consolidation commit: `262858b2cb23561f3c5fd7ba193e088943f50ca4`.
- Go tests and coverprofiles remain unexecuted/unavailable. Lexer/Parser statement coverage remains unmeasured; 100% is not accepted.

## 2026-12-18 — CI evidence for increment 80

- Go CI Run `50282506915` (#1593), Job `155092055340`: failure; `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50282506879` (#1207), Job `155092054233`: failure; `steps=null`, `logs_url=null`.
- No observable Go execution or coverage artifact. Parser/Lexer coverage remains unmeasured; 100% gate is not verified.

## 2026-12-18 — Parser coverage increment 80: nested binary payload rollback

- Extended TestParseDictionaryFailuresRestoreCursorAndDepth with malformed BOS child payload and malformed homogeneous-number-array element nested in a dictionary.
- Both cases assert the syntax error and exact cursor/depth rollback.
- Test commit: b1d5c9dbcfdd353ea92533e77f074c1fe928dba5.
- No production code changed; test remains in the existing parser test file.
- Tests and coverprofile remain pending actual Go execution. Parser/Lexer statement coverage is not measured in this increment.

## 2026-12-18 — Parser coverage increment 77: dictionary failure rollback

- Added `TestParseDictionaryFailuresRestoreCursorAndDepth` in the consolidated `parser/parser_test.go`.
- Covers mismatched dictionary closer, nested unterminated array, and missing EOF; verifies `SyntaxError` plus restoration of parser cursor and nesting depth.
- Test commit: `eb757ad3c620249725ac1f6753aaace1bfe93395`.
- Go CI Run `50282129628` (#1592) Job `155090803398` and Runner Diagnostic Run `50282129663` (#1206) both failed before observable steps; `steps=null`, `logs_url=null`.
- No test command or coverage profile was produced. Parser and Lexer statement coverage remain unmeasured; 100% is not accepted.

## 2026-12-18 — CI Job Steps / Artifacts 交叉核验

- 针对 Go CI Run `50125911742` 的最新重试 Job `154564626116`，额外调用 Job Steps 接口，返回 `steps=[]`；Run Artifacts 接口返回 `artifacts=[]`。日志下载端点返回 `BlobNotFound`。
- 这进一步确认当前失败没有可审计的 workflow step、Go 测试输出或 Lexer/Parser coverage artifact。CI YAML 中的 100% 门禁配置存在，但尚未在本次 Runner 执行中得到验证。
- 避免对同一个无步骤失败 Job 进行无效的连续重试；本轮不改动解析器逻辑，也不新增无法运行验证的测试。Lexer 与 Parser 覆盖率仍为**未测量**，不宣称达标。
- 测试文件布局保持：`lexer/lexer_test.go` 与 `parser/parser_test.go`。恢复有实际步骤的 Runner 后，第一时间取得完整测试和两个独立 coverprofile，再按真实未覆盖行修补。

## 2026-12-18 — Go CI 再次重试：Job 仍未启动任何步骤

- 再次对 Go CI Run `50125911742` 的 test Job 发起重试；GitHub 接受重试后，新 Job `154564626116` 仍 completed/failure，Jobs API 返回 `steps=null`、`logs_url=null`。没有证据表明 checkout、Go setup、gofmt、测试或覆盖率命令启动。
- Runner Diagnostic Run `50125911874` 的 Ubuntu、Ubuntu 22.04、Windows jobs 仍 completed/failure 且无 steps；macOS job `154560051486` 仍 queued。诊断工作流也未提供可用执行环境。
- 本地执行回退再次尝试 `git ls-remote https://github.com/jilieryuyi/go-PostScript.git refs/heads/main`，容器 DNS 无法解析 `github.com`，无法取得源码克隆。
- 静态复核测试组织未变化：Lexer 测试集中于 `lexer/lexer_test.go`，Parser 集中于 `parser/parser_test.go`。本轮不将静态函数/测试名称匹配当作覆盖率证据。
- 没有真实 Go 执行环境，未运行 `go test ./...`、Race、Fuzz、Vet，也未生成 `lexer.cover` / `parser.cover`。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收；不提交未经执行验证的源码或测试改动。

## 2026-12-18 — main Go CI 单 Job 重试：Runner 仍未进入步骤

- 对 Go CI Run `50125911742` 的失败 test Job `154562204483` 发起单 Job 重试；GitHub 接受请求，但重试后 Job `154563578865` 再次 completed/failure，Jobs API 仍返回 `steps=null`、`logs_url=null`。日志端点返回 `BlobNotFound`，Run `50125911742` 没有 coverage artifacts。
- 同提交 Runner Diagnostic Run `50125911874`：Ubuntu、Ubuntu 22.04、Windows jobs `154560050329`、`154560050833`、`154560050972` 均 completed/failure 且无 steps；macOS job `154560051486` 在本轮检查时仍 queued。
- 静态复核 `.github/workflows/ci.yml`：工作流已包含 `gofmt`、`go test ./...`、Lexer/Parser 独立 coverprofile、100.0% 强制门禁、race、三组 fuzz 与 vet。当前失败发生在任何可观察步骤之前，不能认定这些命令已执行，也不能将其归因于 Go 源码。
- 本轮未取得本地可执行源码环境；没有运行 `go test`，没有生成 `lexer.cover` / `parser.cover`。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 测试布局保持不变：Lexer `lexer/lexer_test.go`、Parser `parser/parser_test.go`。不添加无法验证的猜测性测试或生产代码修改；恢复 Runner 后按真实 coverprofile 定向补齐。

## 2026-12-18 — main HEAD e90c70d：最新 CI 与解析覆盖率阻塞复核

- 审计基线：`main` HEAD `e90c70d113503b9239e1162e1c37e47492e98d53`。当前 Go CI Run `50119940301`（#1308）Job `154550903996` 已 failure；Jobs API 返回 `runner_id=0`、空 runner 名称、`steps=[]`。日志端点返回 `BlobNotFound`，没有测试输出或覆盖率 artifact。
- 同提交 Runner Diagnostic Run `50119940366`：Ubuntu 22.04、Ubuntu、Windows jobs `154539123567`、`154539123929`、`154539124051` 均 failure 且无 steps；macOS job `154539124179` 在本次复核时仍 queued。多个平台均未提供实际执行步骤。
- 静态核查仍确认测试按模块集中：Parser `parser/parser_test.go` 有 156 个 Test/Fuzz 声明，Lexer `lexer/lexer_test.go` 有 173 个；声明数不等于执行结果或覆盖率。
- Parser 源码与集中测试文件已重新核对，但没有可运行的 Go Runner，也无法取得本地源码执行环境。本轮没有运行 `gofmt`、`go test ./...`、Race、Fuzz、Vet，未生成 `lexer.cover` / `parser.cover`。
- Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。本轮不添加无法验证的猜测性测试，也不修改未证实有缺陷的解析逻辑。
- 继续保持测试文件布局：Lexer `lexer/lexer_test.go`，Parser `parser/parser_test.go`。Runner 恢复后立即执行全量测试与两个包独立 coverprofile，按实际未覆盖语句补齐；只有真实报告达到 100.0% 才验收。

## 2026-12-18 — Go CI 重试跟进

- Run `50101480584` 的重试 Job `154474476555` 从 queued 转为 completed/failure，耗时约三秒；GitHub 返回 `runner_id=0`、空 `steps`。日志下载为 HTTP 404 `BlobNotFound`，无 artifacts。
- 这是 workflow 步骤启动前的失败，不是 Go 测试失败证据。
- 本轮没有 coverprofile，也没有修改解析器/测试代码。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 保持测试集中在 `lexer/lexer_test.go` 和 `parser/parser_test.go`；恢复 Runner 后按实际未覆盖语句补测。

## 2026-12-18 — 最新重试与本地执行环境复核

- Go CI Job `154473181660` 重试后生成 Job `154473474442`，再次 failure 且无 steps。Runner Diagnostic Run `50101253806` 的 Ubuntu 24.04、Windows、Ubuntu 22.04 jobs 也无 steps；macOS 当时仍 queued。
- 本地浅克隆仓库失败，原因是执行环境无法解析 `github.com`（DNS lookup failure）；未运行 Go 测试、race、fuzz、vet 或覆盖率命令。
- 静态清点集中测试文件：Parser 156 个 Test/Fuzz 声明，Lexer 173 个。声明数量不是覆盖率证据。
- 无 coverprofile，Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收；未修改解析器或堆叠推测性测试。

## 2026-12-18 — Go CI #1276 单 Job 重试仍无执行步骤

- Go CI Run `50101031367` 的 test Job 重试后生成 Job `154472738695`，再次 failure 且 `steps=null`；日志端点返回 `BlobNotFound`。
- Runner Diagnostic #564 的 Ubuntu 24.04、Windows、Ubuntu 22.04 jobs 同样没有 steps，macOS job 当时仍 queued。失败 Check-run 有 annotation 计数，但 annotation 正文无法从当前连接读取。
- 未取得测试或覆盖率证据；Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。未添加猜测性测试或生产代码修改。

## 2026-12-18 — Go CI #1273 / Runner Diagnostic #561

- Go CI Run `50100802565` 的 test Job `154471585894` failure，`steps=null`，日志返回 `BlobNotFound`；没有可用测试输出或覆盖率报告。
- Runner Diagnostic Run `50100802495` 的 Ubuntu 24.04、Windows、Ubuntu 22.04 jobs 均无 steps 并失败，macOS job 当时仍 queued。
- 本轮没有 coverprofile。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。模块测试继续集中于 `lexer/lexer_test.go` 和 `parser/parser_test.go`；等待可执行环境后再定向补测。

## 2026-12-18 — Latest CI runner allocation recheck

- `main` HEAD `fd4b2e249dbd4e00c321d49209bbf1890ff715bd` 对应的 Go CI Run `50099603285` 失败，但测试 Job `154468369673` 没有步骤记录；未能确认测试命令启动。
- Runner Diagnostic Run `50099603639` 的 Ubuntu 22.04、Windows、Ubuntu jobs 均无 steps 并失败，macOS job 当时仍排队。没有新的 coverprofile/artifact 可供分析。
- 本轮未执行 `go test ./...`，Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。测试文件继续集中于 `lexer/lexer_test.go` 和 `parser/parser_test.go`；恢复可执行环境后再按实际未覆盖语句补测。

## 2026-12-18 — 最新 CI 重试仍未进入测试步骤

- Go CI Run `50099226514` attempt 2 的 Job `154466539437` 仍为 failure；没有 runner/steps，日志不可用（`BlobNotFound`），无 coverage artifacts。
- Runner Diagnostic Run `50099226741` 中三个平台 Job 已失败且无 steps，macOS Job 尚 queued。该状态不能提供 Go 测试或覆盖率证据。
- 本地浅克隆因 DNS lookup failure 无法访问 `github.com`。本轮未运行 `go test ./...` 或覆盖率命令；Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 测试文件布局保持不变：Lexer `lexer/lexer_test.go`，Parser `parser/parser_test.go`。恢复执行环境后，先跑全量测试与独立 coverprofile，再按未覆盖语句定向补测。
## 2026-12-17 — main 后续推进：覆盖率门禁重试与 Lexer/Parser 测试入口复核

- 当前 main HEAD（本记录提交前）为 `a0b5674e0ac960eece87588b3909bbdc411f4977`。对 Go CI Run `50065973685`（#1115）的失败 Job `154348679789` 发起单 Job 重试；Run attempt 2 再次在约数秒内失败。Jobs REST 返回 `runner_id=0`、空 runner 名称、`steps=[]`，没有 checkout、Go setup、测试或覆盖率命令的执行记录。
- 进一步静态复核 `lexer/lexer_test.go` 顶层 Test/Fuzz 声明为 172 个，`parser/parser_test.go` 为 130 个；本轮扫描未发现同名顶层测试入口。测试仍按模块集中在各自单一文件，没有新增碎片测试文件。
- 对 Lexer 主扫描路径及 `lexer/binary.go` 的二进制入口进行交叉检查，现有集中用例已覆盖 nil receiver、EOF 稳定性、注释与空白、字符串/十六进制/ASCII85、数字语法、名称转义、二进制 token、BOS 记录/元数据/偏移/引用及 system-name resolver 等主题。该检查仅核对测试主题与实现入口，不等于语句覆盖率数据。
- 当前没有可用的本地仓库源码副本，也没有可运行的 GitHub Actions Runner；本轮未执行 `gofmt`、`go test ./...`、race、fuzz、vet，未生成 `lexer.cover` / `parser.cover`。Lexer/Parser 语句覆盖率继续为**未测量**，100% 目标未验收。
- 本轮没有为了制造提交而修改解析器生产逻辑或添加推测性重复测试。恢复执行环境后，立即运行全量测试和两个独立 coverprofile，并依据 `go tool cover -func` 的实际未覆盖语句在现有模块测试文件中补齐。

## 2026-12-17 — main HEAD 1dcb8db：Parser 覆盖目标与执行阻塞复核

- 当前审计基线：`main` HEAD `1dcb8db1e27fafac3bc117ed78a2ea40926cc585`。本轮重新读取 Parser/Lexer 源码、集中测试文件与 CI 工作流；未发现足以支持修改解析语义的确定性缺陷，因此不提交猜测性生产代码或重复测试。
- 当前测试组织符合模块集中要求：Parser 的 `Test*` / `Fuzz*` 顶层声明共 130 个，全部位于 `parser/parser_test.go`；Lexer 共 172 个，全部位于 `lexer/lexer_test.go`。本轮未新增测试文件。声明数只反映静态测试入口数量，不代表执行成功或覆盖率。
- Parser 静态审计覆盖范围包括输入 token 快照与循环/共享 payload 图克隆、EOF 与尾随 token 约束、原子 payload 校验、数组/过程/字典闭合与深度限制、BOS 对象类型/负值与越界引用/循环及共享数组展开/递归深度，以及错误位置保留。以上是源码与现有用例的静态对应检查，不替代 `go tool cover` 的逐语句数据。
- 最新 Go CI Run `50065724557`（#1114）Job `154347808699` failure，Jobs API 返回 `steps=null`、`logs_url=null`；同提交 Runner Diagnostic Run `50065724628` 的 Windows、macOS、Ubuntu 24.04、Ubuntu 22.04 四个 Job（`154347808704`、`154347809340`、`154347809358`、`154347809364`）同样 failure 且没有 steps/logs。没有证据表明 checkout、Go 编译、测试或覆盖率命令实际启动。
- 因此本轮没有执行 `go test ./...`、Race、Fuzz、Vet，也没有生成 Lexer/Parser coverprofile；两个包的语句覆盖率继续标记为**未测量**，100% 目标尚未验收。CI 已配置 100.0% 强制门禁，但门禁本身尚未被真实 Runner 执行。
- 后续顺序保持不变：先恢复可执行 Runner 或本地源码执行环境；取得 `go test ./...` 与两个包独立 coverprofile；按 `go tool cover -func` 的实际未覆盖语句在现有模块测试文件中集中补测；只有实际报告达到 100.0% 才能关闭目标。

## 2026-12-17 — CI 覆盖率门禁

- `main` 提交 `85bb221946c9555cb6c0be2c44aeb91cac2c856b` 在两个独立 coverprofile 报告之后加入覆盖率验收：Lexer 与 Parser 的 `go tool cover -func` 总覆盖率必须分别达到 `100.0%`。
- 门禁在 profile 不存在或为空时失败，避免把“没有覆盖率数据”误判为通过。
- 该门禁尚未由真实 Runner 执行；对应 Go CI Job 没有 steps。当前 Lexer/Parser 语句覆盖率仍标记为**未测量**，不得将目标值当作实际结果。

## 2026-12-17 — Parser 二进制对象图与深度边界复核

- 复核 `parser/parser.go` 的 `binaryObjectNode`：对象类型 9 的引用范围在 Lexer 解码阶段和 AST 展开阶段分别校验；共享数组按兄弟分支独立展开；循环引用通过当前递归路径集合截断；循环闭合节点也计入最大深度，避免用环绕过限制。
- 核对既有集中测试 `parser/parser_test.go`：已包含单层/嵌套二进制数组深度边界、循环引用闭合深度、多节点互相引用、共享引用独立展开，以及空 homogeneous array 在深度上限处的行为。本轮没有发现可证实的 off-by-one 缺陷，因此不改生产代码、不重复添加相同测试。
- 尝试在执行容器中浅克隆仓库以运行 Go 测试，但当前环境无法解析 `github.com`（DNS lookup failure）；GitHub Actions Go CI 与 Runner Diagnostic 最新 jobs 仍均为 `steps=null`，没有可用日志。故本轮未执行 `go test ./...`，也未生成 Lexer / Parser coverprofile。
- 当前 Lexer / Parser 覆盖率仍为**未测量**。后续必须先恢复源码可达性和 Go 执行环境，再按实际 coverprofile 定向补齐，不能用静态测试数量替代覆盖率。

## 2026-12-17 — Binary Object Sequence 规范边界复核

- 对照 Adobe PLRM 第三版 §3.14.2（对象记录与 tag）及 §3.14.6（`printobject` / `writeobject`）复核 `lexer/binary.go`：首个顶层对象记录的第二字节承载 sequence tag；后续 subsidiary object 记录的第二字节必须为 0。当前解码器已按该规则实现，且已有 `TestLexBinaryObjectSequencePreservesTopLevelTag` 与 `TestLexBinaryObjectSequenceRejectsNonzeroSubsidiaryTagByte` 覆盖，不重复堆叠测试。
- 同步核对 BOS 对象记录：类型 0/1/4/10 未使用字段、类型 2 fixed-point scale、类型 3/6 name 编码、类型 5 string 偏移、类型 9 array 对齐/范围等关键校验均有对应实现。此轮未发现足够证据支持修改生产逻辑，故不作猜测性改动。
- 当前 main 最新 CI：Go CI Run `50062936972`（#1105）Job `154338176458` failure、`steps=null`；Runner Diagnostic Run `50062936658` 的四个平台 jobs `154338175363`、`154338175463`、`154338175507`、`154338194210` 同样 failure 且 `steps=null`。没有测试或覆盖率执行证据。
- 覆盖率继续标记为**未测量**。下一步需要恢复可执行 Go Runner 或提供本地源码执行环境，先运行 `go test ./...`，再生成 Lexer / Parser 独立 coverprofile；只按实际未覆盖行补测。

## 2026-12-17 — 依据 PLRM 修正 DictionaryNode 的 literal 属性

- 复核 PostScript Language Reference Manual 第三版 §3.3 与 §3.14.1 后，确认 `<< ... >>` 扫描产生的是**literal dictionary object**，而不是 executable dictionary object。此前把“字典构造语法”误读为“构造结果可执行”，将 `DictionaryNode.Executable` 设为 true 的提交属于语义错误。
- 已在 `main` 回退该错误属性：`parseDictionary` 创建节点时不设置 `Executable`（保持 false），并修正注释为分隔符构造 literal 字典；结构解析仍保留操作数序列，键类型/配对校验留给执行阶段。
- 回归断言同步修正为要求字典节点 `Executable == false`。生产修正提交 `223223c20ac4972d74433c3f00d80ba20a00e79c`；测试提交 `21538055678c806a9517c100e29d29d8b3c81c7b`。
- PLRM 亦明确 homogeneous number array token（149）扫描为 literal array；现有 Parser 逻辑保持 `Executable=false` 是正确的。Binary Object Sequence 则是 executable array，源码已有独立执行属性处理。
- 本轮通过规范交叉核对发现并纠正上一轮引入的语义回归。Go CI 尚未提供可执行 steps/覆盖率报告，当前修正仍待实际 `go test ./...` 验证；Lexer/Parser 覆盖率仍为**未测量**。

## 2026-12-17 — 字典执行属性修复后的 CI 复核

- Parser 修复与回归断言已进入 `main`；对应 Go CI Run `50062658810`（#1098）Job `154337200916` 失败，Jobs API 的 `steps=null`。同提交 Runner Diagnostic Run `50062659150`（#386）四个平台 jobs `154337201519`、`154337201927`、`154337201949`、`154337202028` 全部失败且 `steps=null`。
- Go CI 未产生 coverage artifacts。当前没有证据证明本次修改已通过编译或测试；不能把 workflow failure 归因为 Go 代码错误，因为 job 没有执行步骤。
- Lexer/Parser 覆盖率仍为**未测量**。字典节点执行属性的修复及新增断言仍待真实 Go Runner 验证。

## 2026-12-17 — Parser 字典构造节点执行属性修复

- 源码提交 `e2de859a13f8e847ac57539a85c7ab2c251c5a24`：`parseDictionary` 构造 `DictionaryNode` 时显式设置 `Executable: true`。该行为与同一函数原有注释“`<<` 和 `>>` 是可执行的字典构造操作符”保持一致；此前字段默认值为 false，造成 AST 元数据与解析器自身语义说明冲突。
- 回归测试提交 `c53481c1cef4b59ffbed0d3045e514ce404349a3`：在既有 `TestParseDictionaryOperandOrderAndNesting` 中断言字典构造节点为 executable；没有新建测试文件。
- 本轮通过源码和现有测试静态审查定位该语义不一致，但当前 GitHub Actions jobs 仍无法分配 runner，尚未取得 Go 测试执行结果。该修复**尚未验证通过**，需要 Runner 恢复后执行 `go test ./...`。
- 本修复只纠正 AST 的执行属性，不改变字典操作数顺序、配对数量或键类型验证策略。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标尚未验收。

## 2026-12-17 — main HEAD d233fba：CI 重试与集中测试声明审计

- 对 Go CI Run `50060843434`（#1094）和 Runner Diagnostic Run `50060843410`（#382）执行失败 jobs 重试；GitHub 接受重试，但 Go CI Job `154335998824` 再次以 failure 结束，四个平台诊断 jobs `154336017075`、`154336017473`、`154336017557`、`154336017678` 也全部 failure。
- 重试后的五个 jobs 均没有 steps 记录（`steps=null`），没有证据表明 checkout、gofmt、Go 测试、覆盖率、race、fuzz 或 vet 已执行。该结果不能视为测试断言失败，也不能视为测试通过。
- 重新扫描当前 `main` 的集中测试文件顶层声明：Lexer `lexer/lexer_test.go` 共 172 个 Test/Fuzz 声明，Parser `parser/parser_test.go` 共 130 个；均无重复函数名。声明数只用于静态完整性审计，不代表测试执行次数或覆盖率。
- 测试组织保持每模块一个集中文件，没有增加碎片测试文件。没有 coverprofile / coverage artifact，Lexer 与 Parser 语句覆盖率仍为**未测量**；语言解析 100% 目标尚未验收。
- 本轮没有修改生产解析逻辑或堆叠猜测性测试。下一步必须先取得可执行 Runner 或可访问源码的本地环境，运行 `go test ./...` 和两个包的独立 coverprofile，再按真实未覆盖语句补测。

## 2026-12-17 — main HEAD 6ca57d5：Actions Job 分配阶段证据复核

- 当前 main HEAD：`6ca57d55a2e08eee0baaf50f1a3e6c7121184f05`。本轮只更新开发记录，不修改 Lexer/Parser 生产代码或测试断言。
- 对 Go CI Run `50060428863`（#1091，attempt 2）直接读取 Jobs REST 结果：Job `154330090612` 创建于 `13:10:34Z`、完成于 `13:10:36Z`，`runner_id=0`、`runner_name=""`、`steps=[]`。Run 在启动后数秒内失败，未分配实际 runner，也未执行 checkout、Go 或任何测试步骤。
- 对 Runner Diagnostic Run `50060429056`（#379，attempt 2）四个 Job 逐一核验：Windows `154330103359`、macOS `154330103821`、Ubuntu 24.04 `154330103944`、Ubuntu 22.04 `154330104165`，全部 `runner_id=0`、空 runner 名称、`steps=[]`；均未进入工作流脚本。
- 尝试下载上述五个 Job 日志，GitHub 日志端点均返回 `BlobNotFound`。这与无 runner 分配、无 steps 的 REST 记录一致。证据将故障范围进一步收窄至 GitHub Actions job/runner 分配之前或分配阶段；但当前权限与 API 回包不足以区分仓库 Actions 策略、账户/计费限制或 GitHub 服务端问题，不能擅自指定根因。
- 工作流 run 与 job 均已被 GitHub 接受并创建，故 workflow YAML 至少已被识别；但不能据此证明执行环境可用。需要仓库所有者在 GitHub 仓库 Settings → Actions → General 及账户 Billing/Actions 页面核对 Actions 是否启用、使用限制/额度与 runner 可用性；也可查看 GitHub Status 的 Actions 事件。
- 本轮没有可运行的 Go 环境，未执行 `go test ./...`、Race、Fuzz、Vet；没有生成 Lexer/Parser coverprofile。语句覆盖率继续标记为**未测量**，100% 目标未验收。
- 测试组织保持不变：Lexer 测试集中于 `lexer/lexer_test.go`，Parser 测试集中于 `parser/parser_test.go`。待 runner 恢复后，先执行全量测试和两个包的独立 coverprofile，再按未覆盖语句在原测试文件中补测。

## 2026-12-17 — main HEAD 1116941：Go CI #1088 / Runner Diagnostic #376 复核

- 当前审计基线：`main` HEAD `1116941120ca6b1db7ba62a0f5579f0b09283216`。Parser 测试文件 blob 为 `ded8de4795669a3f331d656aca5c2ac25c769f05`，Lexer 测试文件 blob 为 `40a31a6fdef7f885e776822bcf4f3039fe6b88d6`；测试仍分别集中在 `parser/parser_test.go` 与 `lexer/lexer_test.go`，没有新增分散测试文件。
- 最新 Go CI Run `50059119996`（#1088）Job `154325769506` failure，Jobs API 返回 `steps=null`、`logs_url=null`。同一提交的 Runner Diagnostic Run `50059120016`（#376）中 Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个平台 jobs `154325780347`、`154325780924`、`154325781141`、`154325780784` 全部 failure，均无 steps / 可用日志。
- CI workflow 已包含全量 `go test ./...`、Lexer/Parser 独立 coverprofile、race、三组 fuzz 与 vet；Runner Diagnostic workflow 仅执行最小环境输出。两类 workflow 都未产生 step 记录，当前证据支持“Job 未进入步骤执行阶段”，但不足以判定平台侧具体根因。
- 本轮未运行 Go 测试、Race、Fuzz、Vet；没有生成 `lexer.cover` / `parser.cover`。Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。测试声明数与静态代码审查不能替代覆盖率数据。
- 因缺少真实 Go 执行环境，本轮不对 Parser 生产逻辑或测试断言作猜测性修改。下一步仍是先恢复可执行 Runner 或本地源码环境，再执行全量测试和独立 coverprofile，按逐函数报告在现有两个测试文件中定向补齐。

## 2026-12-17 — main 最新快照复核（Go CI #1085 / Runner Diagnostic #373）

- 本轮读取的 Parser 测试文件 blob：`ded8de4795669a3f331d656aca5c2ac25c769f05`；Lexer 测试文件 blob：`40a31a6fdef7f885e776822bcf4f3039fe6b88d6`。
- 静态扫描顶层测试声明：Parser `parser/parser_test.go` 共 130 个 Test/Fuzz 声明；Lexer `lexer/lexer_test.go` 共 172 个 Test/Fuzz 声明；两文件均未发现重复函数名。测试仍按模块集中在各自单一文件，没有增加测试文件。
- 最新 Go CI Run `50058886233`（#1085）Job `154324162653` 失败，GitHub Jobs API 未提供 steps（`steps=null`）。同提交 Runner Diagnostic Run `50058886284`（#373）四个平台 jobs（macOS `154324162696`、Windows `154324163054`、Ubuntu 22.04 `154324163092`、Ubuntu 24.04 `154324163378`）均失败；没有任何 step 执行记录。
- Diagnostic workflow 仅运行平台信息输出，不依赖 Go、checkout 或项目源码；四个平台均未产生 steps，进一步表明故障发生在 job/runner 执行前。但现有 API 证据仍不足以确定具体根因，不能断言是账户额度、GitHub 服务或仓库配置。
- 本轮未运行 Go 测试、Race、Fuzz、Vet；未生成 `lexer.cover` / `parser.cover`。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 本轮不提交猜测性的解析器代码或重复测试。有效下一步仍是获得可执行 Runner/本地源码环境，执行 `go test ./...` 和两个包的独立 coverprofile，再依据逐函数报告补测。测试文件继续保持模块内聚，不拆分。

## 2026-12-17 — main HEAD 81c48bf：解析覆盖率审计与执行环境复核

- 审计基准：`main` HEAD `81c48bff67af7bb13f39df2e78a2f6362c268817`。Lexer 与 Parser 的测试仍分别集中在 `lexer/lexer_test.go`、`parser/parser_test.go`；本轮未新增测试文件，也未将同模块测试拆散。
- 重新核对 `lexer/lexer.go`、`parser/parser.go` 与现有测试声明。当前测试已覆盖 PLRM 数值词法、名称/字符串转义、ASCII85、二进制 token/BOS 对象、复合结构边界、原子 payload、BOS 数组引用图、Parser token 快照与共享/循环 payload 图等大量路径。
- 最新 Go CI Run `50057653080`（#1084）Job `154319933919` 失败，`runner_id=0` 且 `steps=[]`；同一 HEAD 的 Runner Diagnostic Run `50057653125`（#372）中 Ubuntu、Ubuntu 22、macOS、Windows 四个 Job 均为 `runner_id=0`、无 steps。工作流没有启动任何测试命令，因此该 failure 不是 Go 测试断言失败的证据。
- 本地尝试克隆仓库运行测试时，环境无法解析 `github.com`（DNS lookup failure）；未产生本地测试结果。
- 当前没有可核验的 `lexer.cover` / `parser.cover` 或 `go tool cover -func` 输出。Lexer/Parser 语句覆盖率继续标记为**未测量**，不能根据测试数量或静态审查声称达到 100%。
- 本轮不为了增加测试声明而重复添加测试。下一步应在可执行环境先运行 `go test ./...`，再分别生成 Lexer/Parser coverprofile；根据逐函数未覆盖语句在现有两个模块测试文件中补测，最后复跑 race、fuzz、vet 与全量测试。

## 2026-12-17 — 跨 token 的 payload 图快照

- 生产修复提交 `276ac40d34057f40a99d74017485949b463c6781`：`NewWithMaxDepth` 不再对每个 token payload 单独创建克隆上下文，而是在整个 token 列表范围内共享 BinaryObjectSequence、`[]any` 和 `[]byte` 的克隆登记表。
- 回归测试提交 `b746a7485737564f3eb2c368516a6c6b16ba08c0`：新增 `TestNewPreservesSharedByteSliceAcrossTokenValues`，验证两个 token 引用同一字节 backing array 时，Parser 快照仍保留克隆后的共享关系，并与调用方源数据隔离。
- 此修复解决的是跨 token payload 的共享关系丢失；任意非包含型重叠切片视图仍未解决。
- CI 是否实际执行测试及语句覆盖率仍待 Runner 恢复后测量。

## 2026-12-17 — 跨 BinaryObjectSequence 的字节切片别名测试

- 测试提交 `dcfee6390cf3ffe78c85f5431138728b495ee342`：新增 `TestCloneTokenValuePreservesByteSliceIdentityAcrossBinarySequence`，验证同一 `[]byte` 同时出现在顶层 token payload 与 `BinaryObjectSequence.Objects` 时，克隆后仍共享 backing array，同时与原始数据隔离。
- 本测试覆盖共享缓存跨递归容器传递的契约；没有改变生产逻辑。
- 本次测试尚未获得 Go 执行结果，语句覆盖率仍为**未测量**。

## 2026-12-17 — 同一 backing array 内偏移视图的克隆共享

- 源码提交 `dc22bc3d229ef00031396d658180bb3cc14c14ab` 与初始化修正 `aff5380d84c1efe4ec2b2731ada1c81b3955cee5`：将 `[]any` / `[]byte` 的精确视图缓存改为 backing region 登记。后续视图若起点位于已登记区域内、且其完整容量范围也被该区域包含，则返回同一克隆 backing array 上对应偏移的视图。
- 测试提交 `317e726b4fd5dbe06944d471140a92125783c6b5`：在既有 `parser/parser_test.go` 增加 `TestCloneTokenValuePreservesContainedOverlappingSliceViews`，覆盖 `[]any` 与 `[]byte` 的不同起点重叠视图、长度/容量、共享写入和原始数据隔离。
- 当前实现能正确处理“后访问视图完整包含于先登记视图容量范围”的情形；若两个视图部分相交、彼此都不包含，或较大视图先于较小视图访问，尚不能保证合并为同一克隆 backing store。需要进一步的图预扫描/分配策略，不能宣称已支持任意重叠切片。
- 测试和覆盖率仍需 Runner 正常后真实执行确认；本轮未获得可核验的本地或 CI 测试结果，语句覆盖率仍为**未测量**。

## 2026-12-17 — 同起点、不同长度的共享 backing slice 视图

- 源码提交 `90e3e82f7ff8d07c8f09e38f0d66649a8e4a54ea`：`[]any` 和 `[]byte` 克隆缓存键改为底层起点指针 + 容量；命中缓存时按当前视图长度 reslice 返回。此前缓存键还包含长度，会把同一 backing array 的前缀视图错误地复制成独立数组。
- 测试提交 `5954bc4c763ed7850a0bdefbcfb1e7ceae2b9247`：在既有 Parser 测试文件增加 `TestCloneTokenValuePreservesPrefixViewsOfSharedBacking`，分别覆盖 `[]any` 和 `[]byte` 的同起点、同容量、不同长度视图，检查长度/容量、共享写入及源数据隔离。
- 该修复保留了同一 backing array 的前缀视图关系；偏移量不同的任意重叠子切片仍需进一步设计统一的 backing-store 克隆机制，不将本次修复夸大为覆盖所有重叠切片布局。
- Go CI 仍需实际运行确认；本次用例未获得可核验的执行结果，语句覆盖率仍为**未测量**。

## 2026-12-17 — Parser 共享字节切片克隆身份补齐

- 源码提交 `98f6c7321a5f96331c046139b2e431c69a26273f`：为 `cloneTokenValueWithSeen` 增加独立的 `[]byte` 克隆缓存。相同指针、长度、容量的重复字节切片引用现在复用同一克隆 backing array，同时完整复制容量范围，继续与调用方原始数据隔离。
- 测试提交 `b973c8a1208a137490cc2fc7e04ee0ac5f84b4c6`：在既有 `parser/parser_test.go` 增加 `TestCloneTokenValuePreservesSharedByteSliceIdentity`，验证共享身份、容量保留、原始内存隔离和克隆内部共享行为。
- 这是对克隆函数“preserves graph identity”契约的补齐；此前 `[]any` 有身份缓存，而 `[]byte` 每次都独立复制，导致同一 token payload 图中的重复字节切片引用丢失共享关系。
- 尚未获得可核验的 Go 测试执行或 coverprofile。语句覆盖率仍为**未测量**；必须由真实运行结果确认编译、测试及覆盖率。

## 2026-12-17 — Parser 零长度切片容量与身份边界补测

- 在既有 `parser/parser_test.go` 中新增 `TestCloneTokenValuePreservesEmptySliceCapacityAndIdentity`，覆盖 `len==0` 但 `cap>0` 的 `[]any` 视图。
- 用例验证克隆保留可 reslice 的完整容量范围、重复引用相同空视图时仍共享克隆 backing array，并且与原始数组隔离。这针对切片克隆逻辑中依赖 data pointer、length、capacity 的缓存键边界；此前空切片测试主要覆盖零容量场景。
- 代码提交：`f634437d4c8725a5a5dbe75a184dea88f8c182c1`。测试仍集中在 Parser 既有测试文件。
- 当前 Actions job 日志下载接口返回 `BlobNotFound`，且 job steps 为空；新增用例尚未获得可核验的 Go 执行结果。覆盖率继续标记为**未测量**，不能将分支针对性补测等同于覆盖率数字提升。

## 2026-12-17 — Parser 共享切片克隆身份分支补测

- 在既有 `parser/parser_test.go` 中新增 `TestCloneTokenValuePreservesSharedSliceIdentity`，覆盖两个入口引用同一个 `[]any` 切片时，克隆图应复用同一克隆切片，同时与原始 backing array 隔离。
- 该用例针对 `cloneTokenValueWithSeen` 中按切片指针、长度、容量命中既有克隆的分支；此前已有循环切片及重叠视图测试，但没有明确断言完全相同切片视图的共享身份。
- 代码提交：`614e3860609086b685cee0630f6fbbf201ffb7d3`。测试仍归档在 Parser 单一测试文件中，没有新增测试文件。
- 本次提交尚无可核验的 Go 测试执行结果；Lexer/Parser 语句覆盖率仍为**未测量**。待 runner 正常后执行全量测试和两个包的独立 coverprofile，确认实际覆盖情况。

## 2026-12-17 — 最新提交 CI 执行状态复核

- 最新文档提交 `c7679800b7939a96423d121b44d4de1252764a39` 对应 Go CI Run `50048879082`（#1019），Job `154289851964`（test）以 failure 结束，但 GitHub 返回的 Job steps 为 `null`。
- 同提交的 Runner Diagnostic Run `50048879010`（#307）中，Ubuntu、Windows、macOS、Ubuntu 22.04 四个 smoke-test jobs（`154289853605`、`154289854202`、`154289854241`、`154289854606`）全部 failure，steps 同样为 `null`。
- 这表明本次工作流仍未提供任何实际测试步骤的执行证据；不能把 run 的 failure 解释为 Go 测试断言失败，也不能视为测试通过。
- 本轮再次审查 Parser 测试文件，确认已有集中测试覆盖 token 快照克隆、循环/共享引用、切片容量隔离、原子 payload 合法与非法输入、复合结构入口防御等路径。没有发现足以在缺少 coverprofile 时可靠断言为“未覆盖”的分支，因此不为制造测试数量而重复添加用例。
- 当前无可用 `lexer.cover` / `parser.cover`，Lexer/Parser 语句覆盖率继续为**未测量**。恢复可运行 Runner 后，必须先执行全量测试并采集独立 coverprofile，再以 `go tool cover -func` 的逐函数结果指导下一轮补测。

## 2026-12-17 — Parser 原子 Token 校验分支补测

- 当前代码提交：`262b616e75f8e5c6f641c491c71a5074f7f2efd5`。
- 在既有 `parser/parser_test.go` 中新增表驱动 `TestValidateAtomPayload`，直接覆盖整数、实数、名称、字面名称、立即求值名称、字符串、布尔值、编码系统名称、Null、Mark 的合法/非法 payload，以及非原子 token 的忽略行为；没有新增测试文件。
- 本次只增加测试，不改变 Parser 运行语义。新增测试尚未获得实际 Go Runner 执行结果；本提交对应的 push workflow 查询暂未返回 run。
- Lexer/Parser 语句覆盖率仍为**未测量**。下一步必须先恢复真实测试执行，再用 `go test -coverprofile` 和 `go tool cover -func` 获取逐函数数据；不得将新增测试声明视为覆盖率提升的证明。

## 2026-12-17 — main HEAD 2cd0a67：Parser 覆盖率与 Runner 最新复核

- 当前 `main` HEAD：`2cd0a67ee7c1658ea4dd92d88fdd41b31f9340b0`。
- 测试组织保持集中：Lexer `lexer/lexer_test.go` 171 个 Test/Fuzz 声明；Parser `parser/parser_test.go` 115 个 Test/Fuzz 声明。声明数量不代表执行次数或语句覆盖率。
- 最新 Go CI Run `50044631009`（run #999）失败，Job `154275358633` 没有 steps，且没有可下载的 job 日志；Runner Diagnostic Run `50044631003`（run #287）中 Ubuntu Job `154275360118` 与 Windows Job `154275359546` 同样没有 steps。两个 run 均没有 artifacts。
- 最新执行记录显示工作流未进入任何 step。此前同类 runner 诊断任务的 `runner_id=0`，说明没有成功分配 runner；目前不能将其描述为 Go 测试失败。
- CI 已配置独立 Lexer/Parser coverprofile、全量测试、race、fuzz、vet。当前没有 coverprofile 或 `go tool cover -func` 输出；覆盖率状态为**未测量**，不是 0%，也不能宣称已达到 100%。
- Parser 静态审查涉及 EOF/尾随 token、复合结构/字典闭合、原子 payload 验证、BOS 类型与引用边界、循环引用和深度限制、token 快照克隆等路径。静态检查不能代替行覆盖率证据。
- 后续门禁：先获得可用 runner 并执行 `go test ./...`；分别采集 `go test -coverprofile=lexer.cover ./lexer` 和 `go test -coverprofile=parser.cover ./parser`；检查 `go tool cover -func` 输出，只针对真实未覆盖语句扩充既有测试文件，随后重新运行全套质量检查。不得虚报测试结果或覆盖率。


## 2026-12-17 — Go CI 失败任务复跑记录

- Go CI Run `50045368251`（run #1000）失败任务已重跑，结果仍为 failure；Job `154277894128` 没有 steps 或可用日志。
- Runner Diagnostic Run `50045368182`（run #288）中 Ubuntu Job `154277894276`、Windows Job `154277893645` 均没有 steps。工作流未执行测试命令，不能据此判断测试断言失败或通过。
- 本次复跑没有产出 `lexer.cover` / `parser.cover`。Parser 语句覆盖率仍未测量；不能用 115 个测试声明或静态审查代替覆盖率数据。
- 执行恢复后的验收顺序：`go test ./...`；分别生成 Lexer/Parser coverprofile；检查每个函数未覆盖语句；仅在现有 `lexer/lexer_test.go`、`parser/parser_test.go` 内补齐同模块用例；最后复跑 race、fuzz、vet 和全量测试。


## 2026-12-17 — 最新 CI 阻塞复核

- Go CI 最近三次运行 `50045809706`、`50045819362`、`50045827359` 均失败；最新 Job `154279480240` 没有 steps 或日志。
- Runner Diagnostic 最近三次运行 `50045809658`、`50045819463`、`50045827501` 均失败；最新 Ubuntu/Windows Jobs `154279481584` / `154279481841` 没有 steps。当前证据表明工作流未进入测试命令，不是测试断言失败的证据。
- 本地尝试使用 Go 1.23.2 克隆仓库执行测试，但容器 DNS 无法解析 `github.com`，因此没有本地测试结果。
- `lexer.cover`、`parser.cover` 均未生成，覆盖率状态仍为**未测量**。恢复真实执行能力后，分别执行 Lexer/Parser 覆盖率采集和 `go tool cover -func`，再针对未覆盖语句在现有模块测试文件中补测。


## 2026-12-17 — Ubuntu 22.04 Runner 探测结果

- 为验证是否仅 Ubuntu 24.04 runner 池异常，新增 Ubuntu 22.04 smoke-test，并保留 Ubuntu 24.04 与 Windows 探测。
- Diagnostic Run `50046142410`（#295）三个 jobs（Ubuntu 22.04 `154280564579`、Ubuntu 24.04 `154280564434`、Windows `154280564064`）全部在无 steps/日志状态下失败；Go CI Run `50046142848`（#1007）Job `154280566865` 同样无 steps/日志。
- 更换 runner 镜像版本未能启动任何 job，故测试命令仍未执行，不能得出测试通过/失败结论。没有 `lexer.cover` / `parser.cover`，覆盖率仍为**未测量**。


## 2026-12-17 — 最新 Job 日志与产物核验

- Go CI Run `50046209162`（#1010）Job `154280792311` 没有 steps；Diagnostic Run `50046209300`（#298）三个平台 jobs `154280791862`、`154280792390`、`154280792451` 也都没有 steps。
- 对每个 job 查询 steps 均返回空数组；下载 job logs 均返回 `BlobNotFound`；两个 workflow run 的 artifacts 均为空。
- 目前没有任何可核验的测试日志、`lexer.cover` 或 `parser.cover`。Parser 覆盖率保持**未测量**；不能以 CI failure 直接推断代码测试失败，也不能声称达到 100%。

## 2026-12-17 — 跨平台 Runner 探测复核

- 在 main 提交 `44073d7be062ab60075860d57d2e5a2379797561` 中增加 macOS smoke-test，扩大 Runner 池诊断范围。
- 对应 Diagnostic Run `50047754098`（#302）：Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个 Job 全部 failure；Job ID 分别为 `154286077459`、`154286077002`、`154286077458`、`154286077343`。
- Go CI Run `50047754076`（#1014）Job `154286076995` 同样 failure。
- 五个 Job 均没有 steps 或可用日志；逐个请求日志均返回 `BlobNotFound`。Diagnostic Run 没有 artifacts。跨平台探测未能启动实际命令，因此不能归因于 Go 代码或测试断言。
- 结论：当前 Actions 执行基础设施对多个 Runner 平台均未提供可执行 Job；继续增加平台探测或重复重跑不能产生覆盖率证据。需要先恢复仓库 Actions Runner/服务可用性。
- Lexer/Parser 覆盖率仍为**未测量**，没有 `lexer.cover` / `parser.cover`。恢复执行后仍须先运行全量测试，再分别生成并审查两个包的覆盖率报告；不得将 CI 的基础设施失败表述为测试通过或代码失败。


## 2026-12-17 — 最新 main 快照与 Runner 再核验

- 本次源码审查开始时，最新代码提交为 `e2661446e4a77a3ed91f424b7e44572320f88423`；本次随后仅更新了本覆盖率记录文档，形成文档提交 `9266fc747133c454a175c17389df26993adebe54`。此前文档顶部记录的 HEAD `2cd0a67...` 与审查开始时的提交检索结果不一致，不能继续将其当作当前代码 HEAD。
- 当前源码/测试快照：`lexer/lexer.go` blob `2d5eeb0683af3d9d1ace0f965c83bad6ccf7b0ce`，`lexer/lexer_test.go` blob `63d8c49434d3f622ca608b1724ca3430aaa664fa`；`parser/parser.go` blob `fe1c5d4f4679770dc490131ea4438814b15c49f2`，`parser/parser_test.go` blob `f1bf15def6ecb04458a885edd4b32cffd42948db`。测试仍集中在 Lexer/Parser 各自的单一测试文件中。
- 最新可见 Go CI Run `50047892432`：Job `154287604638` 已结束为 failure，但 job 没有 steps、日志 URL 或 artifacts。最新 Runner Diagnostic Run `50047892332` 的 Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个 jobs（`154286525999`、`154286526710`、`154286526582`、`154286526711`）均 failure；均无 steps，run 无 artifacts。
- 已读取当前 `.github/workflows/ci.yml`，确认工作流定义了全量测试、Lexer/Parser 独立覆盖率采集、race、三组 fuzz 与 vet；但没有任何本轮 job 执行这些步骤的证据。当前不能将 workflow 配置视为测试结果。
- 静态交叉检查仅发现若干内部函数名没有在测试文件中直接出现；它们可能由公开入口间接覆盖，不能据此判定遗漏。必须等待真实 coverprofile 后逐条判断，避免为了表面覆盖率添加重复或无效测试。
- 本轮没有执行 Go 测试，没有生成覆盖率文件，也没有修改源码。覆盖率继续标记为**未测量**，不宣称达到 100%。在 Runner 恢复前，继续重复触发同类 jobs 不会提供有效覆盖率证据。

## 2026-12-17 — 最新 main 快照与 Go CI Runner 阻塞复核（20:15 +08:00）

- 本轮按 `main` 读取的源码快照：`parser/parser.go` blob `5b0daf413b0365034708f4a94437a65f3f1008d2`；`parser/parser_test.go` blob `1351708638f02e12d94f5b910fb935e93ac5f4e8`；`lexer/lexer_test.go` blob `63d8c49434d3f622ca608b1724ca3430aaa664fa`。
- 测试仍按模块集中：Lexer 单文件 `lexer/lexer_test.go`，171 个 Test/Fuzz 声明；Parser 单文件 `parser/parser_test.go`，123 个 Test/Fuzz 声明。没有拆分出额外测试文件；声明数量不等于实际执行次数或覆盖率。
- 最新可见 Go CI Run `50050548857`（run #1040）Job `154295553619` 以 failure 结束，但 `steps=null`、`logs_url=null`。同轮 Runner Diagnostic Run `50050548842` 的 Ubuntu 22.04、Windows、Ubuntu、macOS 四个 jobs（`154295552962`、`154295553469`、`154295553569`、`154295553592`）全部 failure，且均为 `steps=null`、`logs_url=null`。
- 因所有平台均未进入任何工作流 step，本轮没有证据表明 Go 格式检查、`go test ./...`、Lexer/Parser 覆盖率采集、race、fuzz 或 vet 实际执行。该状态属于 Runner/Actions 启动层阻塞，不能解释为 Go 测试断言失败，也不能视为通过。
- 静态复核现有 Parser 测试覆盖了 ASCII 结构语法、原子 token/payload 校验、EOF 与分隔符错误、嵌套深度、BOS 对象类型/引用/循环/深度、homogeneous arrays、执行属性、源位置、缓存并发及 token payload 快照。未获得 coverprofile 前，不根据函数名或测试声明猜测未覆盖语句，也不为增加测试数量重复造例。
- 本轮没有生成 `lexer.cover` / `parser.cover`，语句覆盖率继续为**未测量**，不能宣称语言解析达到 100%。当前下一步的有效动作是恢复可执行 Runner 后运行全量测试、分别采集两个包的 coverprofile，并按 `go tool cover -func` 的实际未覆盖语句补测；新增用例继续放在现有两个模块测试文件中。

## 2026-12-17 — 最新 CI 重跑结果与静态覆盖映射复核

- 对 Go CI Run `50050548857`（#1040）执行 failed-jobs 重跑，生成 Go CI Run `50050805996`（#1041）；Job `154296444174` 仍以 failure 结束，steps 为空，日志下载返回 `BlobNotFound`。因此仍无实际 Go 命令执行证据。
- 对 Runner Diagnostic Run `50050806015`（#329）执行 failed-jobs 重跑。Ubuntu 22.04、Ubuntu、macOS、Windows 四个 jobs（`154297053740`、`154297054069`、`154297054212`、`154297054236`）再次全部 failure，steps 为空。跨平台重跑仍未启动 step。
- 静态映射复核：Parser 的 `cloneTokenValueWithSeen` 虽没有测试源码直接调用，但由 `NewWithMaxDepth` 对 token payload 的克隆路径间接执行；不能将“无直接引用”误报为未覆盖。Lexer 内部扫描函数同样主要通过 `Next`/`All` 间接执行。覆盖率缺口必须以 coverprofile 为准。
- 本轮没有新增测试文件，也没有为追求测试声明数量而添加重复用例。Lexer/Parser 语句覆盖率仍为**未测量**；没有可验证的 `go test`、race、fuzz、vet 或覆盖率执行结果。
- 后续优先事项仍是恢复 Actions Runner 执行能力；一旦出现实际 step 和日志，立即检查格式、全量测试、两个包的覆盖率报告，并按真实未覆盖语句在现有模块测试文件中补齐。

## 2026-12-17 — 逆序重叠切片快照缺陷修复

- 在既有 `parser/parser_test.go` 增加 `TestCloneTokenValuePreservesOverlapsWhenInteriorViewAppearsFirst`，分别构造 `[]any` 与 `[]byte`：先遍历从 backing array 中部开始的内部视图，再遍历起点更早的宽视图；断言克隆后的重叠位置仍指向同一存储、写入可见且与源数组隔离。
- 该用例揭示了旧实现的遍历顺序依赖：旧缓存只能复用此前登记且覆盖当前视图的区域，无法在先遇到内部视图、后遇到更宽视图时回溯扩展已有克隆，因此同一 backing array 可能被拆成两份。
- Parser 修复提交：`270f604b83a2ecaa27380e8011316a3bf778d5f3`、`ffb0c6c7a1def085c9ccd0cd65dbfb04ccd3b3e0`、`003e3ef665cb97cd387450aa33883647f673391a`。现在在克隆前先遍历可达 token payload / binary sequence，按地址区间排序并合并重叠的 `[]any` / `[]byte` 视图，再从统一的 detached backing region 生成各个切片视图；`[]any` 区域采用延迟填充并先标记已填充，避免循环引用递归。
- 回退克隆路径也在登记 region 时先标记为 populated，防止循环 payload 在递归克隆期间重复填充。相邻但不重叠的地址区间不合并，避免把独立分配误当成共享 backing array。
- 测试文件仍集中在 `parser/parser_test.go`，没有新建单测文件。当前 GitHub Actions 仍未提供可验证的 Go 测试 steps / logs；本次修复与回归用例尚未获得实际执行结果。Lexer/Parser 语句覆盖率仍为**未测量**，不能宣称该回归用例已通过或覆盖率已达 100%。

## 2026-12-17 — 跨 Token 快照的逆序别名回归

- 在现有 `parser/parser_test.go` 增加 `TestNewPreservesReverseOrderOverlappingAnySlicesAcrossTokens`，通过 `New` 的真实构造入口传入两个 token：第一个携带内部视图，第二个携带起点更早的宽视图。
- 测试检查两个 token payload 克隆后仍共享同一重叠元素，修改其中一个克隆视图可从另一个视图观察到，同时原始 backing array 的后续修改不会污染 Parser 快照。
- 测试集中原则保持不变，没有新增文件。对应测试提交：`3eeb69ff94d7ea3b175cda22d820a832216254d8`。
- 截至本次查询，GitHub 提交工作流查询尚未返回该提交的 workflow run；此前 Runner Diagnostic 的四平台 jobs 均无 steps / logs。该新增用例尚未执行验证，覆盖率仍未测量。不得将静态审查等同于测试通过。

## 2026-12-17 — 循环引用 Token Payload 快照回归

- 在既有 `parser/parser_test.go` 增加 `TestCloneTokenValuePreservesCyclicPayloadGraphs`，覆盖自引用 `[]any` 和自引用 `*lexer.BinaryObjectSequence`。
- 两个子测试均验证克隆后循环闭合到克隆图自身，而不是原始输入图；随后修改原始图，克隆图仍保持独立。
- 该测试针对快照预扫描的 visited 集合、延迟填充标记和 Sequence 身份缓存之间的协作，避免递归图在克隆时无限递归或错误回指原对象。
- 对应代码提交：`3f0278f21edf91b002275b6fa925d59ea5c2c1bb`。截至记录时该提交尚未出现 push workflow run；最近可见的前序 Go CI 和 Runner Diagnostic 仍报告 jobs 的 steps / logs 为空，因此新增测试尚无实际执行结果。

## 2026-12-17 — 互相递归切片与共享 Sequence 快照回归

- 在 `parser/parser_test.go` 增加 `TestCloneTokenValuePreservesMutuallyRecursiveInterfaceSlices`：构造两个 `[]any` 节点互相引用，验证克隆图的回边指向克隆节点，并验证原图变更不会污染克隆图。
- 增加 `TestNewPreservesSharedBinarySequenceIdentityAcrossTokens`：两个 Token 引用同一个 `*BinaryObjectSequence`，验证 Parser 快照仍共享同一个克隆指针，同时与调用方对象隔离。
- 新增用例集中在现有 Parser 测试文件，没有拆分测试文件。代码提交：`c3d31931c77de95f36ec769469037e27f112a8e8`。
- 查询时该提交尚未返回 push workflow run；当前不能声称用例已通过。后续必须取得真实 Go CI 结果及 `go tool cover -func` 报告，才能量化解析器覆盖率。

## 2026-12-17 — Token 间字节切片重叠与容量边界

- 在 `parser/parser_test.go` 增加 `TestNewPreservesReverseOrderOverlappingByteSlicesAcrossTokens`，验证跨 Token 的 `[]byte` 内部视图先出现、宽视图后出现时，克隆仍保留重叠别名且与原始 backing array 隔离。
- 增加 `TestNewPreservesSameStartSlicesWithDifferentCapacities`，覆盖相同起始地址但容量不同的 `[]any` 视图，检查克隆保留各自容量、共享容量范围内的底层存储，并隔离调用方修改。
- 测试仍集中在 `parser/parser_test.go`。代码提交：`d055ac45380e9eef724de302d63308b63053703c`。
- 提交查询时尚未返回对应 push workflow run。测试没有本地或 CI 执行证据，覆盖率数据仍缺失；本条记录不代表测试通过。

## 2026-12-17 — Runner 日志接口与 Go CI 失败任务重试

- 对最近一次 Go CI Run `50052236974`（#1055）及 Runner Diagnostic Run `50052236855`（#343）检查 jobs：Go CI Job `154301343759` 与诊断 Jobs 均返回 `steps: null`、`logs_url: null`。
- 尝试下载 Go CI Job 日志，GitHub 日志存储返回 `BlobNotFound`；当前无法从日志确认 runner 初始化失败的具体根因，也没有测试命令执行证据。
- 已通过 GitHub Actions 重试失败的 Go CI jobs；重试后 Run `50052236974` 状态为 `queued`，等待重新分配 runner。
- 本轮复核 Parser 既有测试集中已覆盖大量入口防御、Token 分派、复合结构、BOS 引用图、深度边界和快照克隆场景。没有 coverprofile 时不凭静态猜测堆叠重复用例；下一步以重试是否真正进入 steps 为先决条件，争取取得 `go test ./...` 与独立 Lexer/Parser coverprofile。
- 当前语句覆盖率仍为**未测量**，不能宣称 100%。

## 2026-12-17 — Go CI 重试 #1056 与 Parser 结构分支复核

- 对 Run 50052236974 的失败任务重试后，GitHub 为同一提交创建 Go CI Run 50052469061（#1056）；该 Run 再次 failure。Job 154302146129 仍返回 steps: null、logs_url: null。
- 同提交触发的 Runner Diagnostic Run 50052469252（#344）中，Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个平台 jobs 均 failure，且都没有 steps / logs。没有证据表明 Go 命令已经启动。
- 复核了 parseComposite、parseDictionary 的所有显式控制分支，并逐项对照既有用例：nil/空流、opening token 不匹配、closing token 参数不匹配、非法 NodeKind、深度上限、正确闭合、EOF/缺失闭合、错误闭合符、子节点解析错误以及 defer 深度恢复均已有对应测试。未添加重复测试。
- 当前仍无可用 coverprofile；Parser / Lexer 语句覆盖率为**未测量**。接下来以 CI runner 恢复为阻塞解除条件，获得真实 go test ./... 和 go tool cover -func 数据后，再按函数级未覆盖语句补测。

## 2026-12-17 — 再次重试 Go CI #1057

- 对 Go CI Run 50052469061 的 test Job 单独执行 rerun；GitHub 接受了重试请求，但随后的同提交 workflow 仍生成 Go CI Run 50052673165（#1057）并失败。
- 新 Go CI Job 154302856341 仍为 steps: null、logs_url: null；Runner Diagnostic Run 50052673039（#345）的 Windows、Ubuntu 22.04、Ubuntu 24.04、macOS jobs 同样没有 steps / logs。
- 再次调用 Job steps 接口得到空数组；日志下载接口返回 BlobNotFound；Run 没有 coverage artifacts。
- 这轮没有改动 Parser/Lexer 代码，也没有添加推测性测试。原因是当前所有平台在 runner 启动前就失败，尚未执行 gofmt、go test、coverage、race、fuzz 或 vet；在没有执行证据时制造代码提交会掩盖真正阻塞。
- 语句覆盖率依旧未测量。恢复 runner 后的第一优先级仍是取得 Go CI 的实际测试和覆盖率报告。


## 2026-12-17 — main HEAD dd9c997：最新 Runner 分配状态与解析器静态复核

- 最新 Go CI Run `50052864508`（#1058）对应 Job `154303511733`：`runner_id=0`、`runner_name` 为空、`steps=[]`，没有进入 checkout、setup-go 或任何 Go 命令。
- 同提交 Runner Diagnostic Run `50052864259`（#346）的 Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个 jobs 均为 `runner_id=0` 且 `steps=[]`。这继续指向 Runner 分配/启动层，而非 Parser 测试断言或 Go 编译错误。
- 本轮尝试从容器克隆私有仓库进行本地执行，但当前执行环境无法解析 `github.com`（DNS lookup failure）；因此没有本地 `go test`、`gofmt` 或 coverprofile 结果。
- 对当前 `parser/parser.go` 进行分段静态复核，重点检查 token 快照切片区域预扫描、重叠视图合并、递归引用、复合结构闭合、EOF、原子 payload 校验及二进制数组深度限制。静态审查不能替代运行覆盖率；未发现足以在没有 coverprofile 时可靠判定为未覆盖的解析分支，因此本轮不添加重复或猜测性测试。
- 测试组织仍保持 Lexer 单文件 `lexer/lexer_test.go`、Parser 单文件 `parser/parser_test.go`，没有按单个语法点新增碎片测试文件。
- 当前 Parser/Lexer 语句覆盖率仍为**未测量**，不是 0%，也不是 100%。下一步需要先恢复至少一个可分配的 Runner 或本地网络/执行环境，再运行全量测试、独立 coverprofile 与逐函数覆盖率审计；只有获得真实报告后，才针对实际未覆盖语句补测。


## 2026-12-17 — 测试声明重复审计与修复

- 对 parser/parser_test.go 与 lexer/lexer_test.go 的全部顶层 Test* / Fuzz* 函数声明进行名称重复检查。修复前 Parser 文件存在两个同名 TestCloneTokenValuePreservesCyclicPayloadGraphs；已将后一个（包含 self-referential 子测试的版本）改名为 TestCloneTokenValuePreservesSelfReferentialPayloadGraphs。
- 修复后 Parser 共 130 个 Test/Fuzz 声明、Lexer 共 171 个 Test/Fuzz 声明，两个文件均无重复声明。数量仅用于静态完整性核查，不代表测试执行或语句覆盖率。
- 修复提交 4dd8fa1ff6f4d81ddf3bada007b48ca64141afa9 的 Go CI Run 50053336236（#1061）和 Runner Diagnostic Run 50053335749（#349）仍失败；所有 jobs 的 steps 均为空/未返回，测试命令没有执行证据。
- 当前 Parser/Lexer 语句覆盖率仍为**未测量**。新发现的重复函数声明已修复，但必须在可执行 Runner 上运行 go test ./... 确认编译，再生成两个包的独立 coverprofile；不能将静态名称审计当作编译或测试通过。


## 2026-12-17 — 最新 CI Runner 阻塞与测试声明复核（HEAD `0864901095c99997a273108128857fa4313bc197`）

- 重新扫描 `parser/parser_test.go` 与 `lexer/lexer_test.go` 顶层 `Test*` / `Fuzz*` 声明：Parser 130 个、Lexer 171 个，均无重复名称；测试文件仍各自集中在模块目录，没有增加碎片测试文件。
- Go CI Run #1064（`50053639808`）job `154306169068` 在约 3 秒内失败，`steps` / `logs_url` 均为空。
- Runner Diagnostic Run #352（`50053639747`）的 Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个最小 smoke-test jobs 均在约 4 秒内失败，且 `steps` / `logs_url` 均为空。诊断 workflow 不执行 Go 命令，也不需要 checkout；因此问题不是由当前 Parser/Lexer 测试断言直接触发。现有证据无法确定更具体的 GitHub Actions 根因。
- 已重试前一轮 Go CI #1063 与 Diagnostic #351；新运行仍失败。本轮未获得 gofmt、编译、测试、coverage、race、fuzz 或 vet 的执行记录，也没有覆盖率 artifact。
- 代码覆盖率继续标记为**未测量**，不能据此宣称 0% 或 100%。语法覆盖率的 100% 还要求完成规范逐项复核，并为每个适用语法项提供正例、反例/边界及解析结果断言；单纯的 Test/Fuzz 声明数量不构成验收。
- 本轮不修改 Parser/Lexer 生产代码，也不在没有 coverprofile 时凭猜测新增测试。待执行环境恢复后，先运行全量测试和两个独立 coverprofile，再按 `go tool cover -func` 的真实缺口补测。


## 2026-12-17 — Go CI #1068 / Runner Diagnostic #356 重试结果

- 对 Go CI `50053900667`（#1068）及 Runner Diagnostic `50053900426`（#356）执行失败任务重跑后，Go CI 仍失败，Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个 smoke-test jobs 也全部失败。
- 最新尝试的 Go CI job `154307406545` 和诊断 jobs `154307425784`、`154307426266`、`154307426293`、`154307426403` 均未返回步骤明细（`steps: null`）。当前无法验证任何 Go 命令是否执行。
- 现有结果不足以确定具体根因；不把失败归咎于 Parser/Lexer 代码，也不把它表述为已确认的 GitHub 平台事故。
- Parser/Lexer 测试仍按模块集中；上次静态声明审计为 Parser 130、Lexer 171，无重名。声明计数不是覆盖率。
- Lexer/Parser 语句覆盖率仍为**未测量**，无 coverprofile/coverage artifact。不得宣称 100%。恢复可执行环境后，以实际 `go test` 与 `go tool cover -func` 报告为依据补测，并结合 PostScript 规范逐项核对语言语法覆盖。


## 2026-12-17 — Actions Job 元数据复核

Go CI Run `50053900667` 第 2 次 attempt 的 Job `154307406545` 仅运行约 2 秒，`runner_id=0`、Runner 名称为空、`steps=[]`、`logs_url=null`。日志下载接口返回 `404 BlobNotFound`，Run 无 artifacts。Go CI workflow 本身状态为 `active`。这些证据说明本次尝试没有可审计的测试/覆盖率步骤输出，但不足以确定基础设施失败的具体责任方。Lexer/Parser 的测试执行与语句覆盖率仍未测量；不得把静态测试声明计数当作覆盖率或测试通过率。


## 2026-12-17 — CI #1072 / Runner Diagnostic #360

- Go CI Run `50054258362`（#1072）的 Job `154308276579` failure，无步骤与日志 URL。Runner Diagnostic Run `50054258384`（#360）中四个平台 smoke-test jobs 全部 failure，也无步骤与日志 URL。
- 当前集中测试文件静态声明计数为 Lexer 171、Parser 130，均无重复名称；早期记录的 Parser 115 属于较早快照，不作为当前计数。
- 测试声明数不代表分支/语句覆盖率。当前无 Lexer/Parser coverprofile，无实际 `go test` 执行证据，覆盖率继续为未测量。


## 2026-12-17 — CI #1075 与本地执行环境复核

- 最新 Go CI #1075 与四平台 Runner Diagnostic #363 均无 steps/logs_url；五个 job 的日志下载均返回 `404 BlobNotFound`。
- 当前容器访问 GitHub 远端失败于 DNS 解析（`Could not resolve host: github.com`），因此本轮无法建立本地源码副本执行 Go 测试。
- 无 Lexer/Parser coverprofile；无可核验的测试执行、race、fuzz、vet 结果。静态审计不计作覆盖率，100% 目标仍未验收。


## 2026-12-17 — CI attempt 2 验证

- Go CI #1078 attempt 2 的 job 在 runner steps 产生前失败；Runner Diagnostic #366 attempt 2 的 Ubuntu 22.04、Ubuntu 24.04、Windows、macOS jobs 也均无 steps。
- 本次重试未产生可用的 Lexer/Parser coverage profile；未获得真实 Go 测试执行结果。100% 解析覆盖率仍未验收。


## 2026-12-17 — Go CI #1082 / Runner Diagnostic #370 第三次重试

- 在当前 main HEAD `3a3ea31802cc690b35fd37270a2b0ce6b7b541dd` 上再次重跑 Go CI Run `50056357764`（#1082）与 Runner Diagnostic Run `50056357734`（#370）。GitHub 接受了重跑请求，但 Go CI Job `154318925845` 在约数秒内以 failure 结束，`runner_id=0`、`steps=null`、`logs_url=null`。
- Runner Diagnostic 第三次 attempt 的四个平台 jobs（Windows `154318942631`、Ubuntu 22.04 `154318942643`、Ubuntu 24.04 `154318943152`、macOS `154318944055`）全部 failure；每个 job 均为 `runner_id=0` 且 `steps=[]`。最小 smoke-test 也没有进入第一条 shell 命令。
- 本轮再次尝试通过本地容器克隆仓库时，DNS 无法解析 `github.com`；本地环境虽有 Go 1.23.2，但没有取得仓库源码副本，不能据此声称执行过本项目测试。
- 因此本轮没有实际执行 `gofmt`、`go test ./...`、race、fuzz、vet，也没有生成 `lexer.cover` / `parser.cover`。覆盖率继续标记为**未测量**；Actions job failure 不能解释为测试断言失败或通过。
- 继续保持测试集中于 `lexer/lexer_test.go` 与 `parser/parser_test.go`。在 runner 启动问题解决前，不为制造提交而盲目增加重复用例；下一有效验收动作仍是取得可执行环境，运行全量测试和两个包的独立 coverprofile，再依据实际未覆盖语句补测。


## 2026-12-17 — Go CI #1083 / Runner Diagnostic #371 结果核验

- 文档提交 `4bac60df4a35078abd16aa91b50b5b2ccbf3c1e8` 触发 Go CI Run `50057453196`（#1083）与 Runner Diagnostic Run `50057453128`（#371）；两个 run 均 completed/failure。
- Go CI Job `154319249321` 与四个平台诊断 Jobs（macOS `154319249249`、Ubuntu 22.04 `154319249717`、Windows `154319249744`、Ubuntu 24.04 `154319249767`）均未返回步骤记录（`steps=null`）或日志 URL（`logs_url=null`）。两个 run 的 artifacts 均为空。
- 因此 CI workflow 中虽配置了 gofmt、`go test ./...`、独立 coverprofile、race、fuzz、vet，但本次运行没有证据表明任何步骤已执行。此次 failure 不能当作 Go 测试断言失败，也不能当作测试通过。
- 本次未产生 `lexer.cover` / `parser.cover`；Lexer/Parser 语句覆盖率仍为**未测量**。测试文件继续分别集中于 `lexer/lexer_test.go` 与 `parser/parser_test.go`；下一步必须取得真实执行日志与两个包的覆盖率报告，再按未覆盖语句补测。


## 2026-12-17 — Binary Object Sequence 边界复核与 CI #1107

- 复核 `lexer/binary.go` 的 BOS 头部与记录区解析：短/扩展头、大小端选择、对象记录 8 字节边界、最早字符串/名称偏移、顶层对象数量、数组引用对齐与引用终点均有对应检查；空字符串和空数组的 value 字段按规范忽略。
- 复核各对象类型的字段约束：null、integer、real/fixed-point、name/system-name、boolean、string、array、mark 的长度/保留字段和值域检查均已存在。当前没有发现有充分依据的解析缺陷，因此不修改生产逻辑，也不重复增加已有测试覆盖的场景。
- 当前 main HEAD 为 `9eda0f6276ac31e904f72c620010a77278b24be6`。该提交触发 Go CI Run `50063357752`（#1107）与 Runner Diagnostic Run `50063357705`（#395）；Go CI job `154339653646` 以及四个平台 smoke-test jobs（`154339653890`、`154339654306`、`154339654465`、`154339654595`）均 failure，且全部 `steps=null`、`logs_url=null`。没有证据表明 workflow 已执行 checkout 或 Go 命令。
- 因此没有可核验的 `go test ./...` 结果，也没有 Lexer / Parser coverprofile；覆盖率继续为**未测量**。本轮仅完成源码审计和 CI 状态核对，不能据此宣称测试通过或达到 100%。


## 2026-12-17 — Binary Token 128–159 分支复核

- 按 PLRM 第三版 §3.2、§3.14 的编码分类复核普通二进制 Token 128–159：132–146 的整数、定点数、IEEE/native 浮点数、字符串和系统名称路径已有集中测试；149 的 homogeneous number array 覆盖 16/32-bit 定点数、IEEE/native real 及大小端组合。
- 147/148 对应当前实现明确拒绝的 Display PostScript encoded user-name 扩展；150–159 为未分配编码，已有非法输入测试。不能把这些拒绝路径误报为尚未实现的普通 PostScript 词法语法。
- 复核 advanceOpaque / pendingCR 的分段 CRLF 行号处理，已有跨 Token 边界及分段消费测试；本轮没有发现新的可证实缺陷，也没有重复添加用例。
- 官方规范依据：Adobe《PostScript Language Reference Manual》第三版，§3.2（数字语法）与 §3.14（二进制编码）。
- 本轮未能执行 Go 测试；GitHub Actions 最近一次仍然是 jobs steps=null，不能据此给出覆盖率数字。Lexer / Parser 100% 目标仍须等待真实 go test 与独立 coverprofile 验收。


## 2026-12-17 — main HEAD 61d8e6f：Parser 路径映射与 CI 重试

- 对照 `parser/parser.go` 与现有 `parser/parser_test.go`，确认 EOF 缺失/EOF 后尾随 token、未知 token kind、复合结构入口防御、数组/过程/字典闭合与错配、嵌套深度、homogeneous number array 的 payload 类型和元素类型、原子 payload 校验、BOS 对象 payload 与数组引用范围均已有针对性用例。
- Lexer 的二进制 token 128–159、BOS 短/扩展头、大小端、定点数/实数、系统名称和 opaque payload 行号边界已在前一轮完成静态映射。上述映射仅说明测试意图与代码路径对应，不代表这些语句已被执行。
- 最新 Go CI Run `50063762557`（#1109）重跑 attempt 2 的 job `154342897478` 仍 failure 且 `steps=null`。Runner Diagnostic Run `50063763221`（#397）重跑 attempt 2 的四个平台 jobs `154342916255`、`154342916708`、`154342916821`、`154342916830` 也全部 failure 且 `steps=null`。
- 本次没有 Go 测试日志、`lexer.cover` / `parser.cover` 或 coverage artifacts；本地环境也无法通过 DNS 克隆仓库。Lexer/Parser 语句覆盖率保持**未测量**，不得宣称达到 100%。
- 不为制造提交而增加重复测试或改动生产解析逻辑。取得可执行环境后，先运行 `go test ./...`，再分别生成 Lexer/Parser coverprofile，并根据 `go tool cover -func` 的实际未覆盖语句补齐当前两个测试文件。


## 2026-12-17 — Lexer opaque advance 防御分支补测

- 在现有 lexer/lexer_test.go 中增加 TestAdvanceOpaqueRejectsInvalidAdvanceState，集中验证 advanceOpaque 的防御性提前返回：负数/零推进量、负 offset、offset 等于输入长度、offset 超出输入长度，以及 nil receiver。
- 测试断言所有无效状态均不改变 Lexer 的 offset、line、column；正常推进与 CRLF 分段行为仍由现有测试覆盖。没有新增测试文件。
- 变更提交：1164919（test lexer opaque advance guard paths）。这是静态补测，不代表已执行成功或覆盖率已提升到某个数值。
- 当前 GitHub Actions runner 仍需单独核验；只有取得实际 go test 和 coverprofile 后，才能确认测试编译/通过并更新语句覆盖率。100% 解析覆盖目标仍未验收。


## 2026-12-17 — Parser composite helper 前置条件补测

- 在既有 parser/parser_test.go 中增加 TestParseCompositePreconditionErrors，覆盖 parseComposite 的 nil receiver、空 token 流、非法 NodeKind、错误 closing token、错误 opening token、最大深度拒绝路径。
- 增加 TestParseDictionaryPreconditionErrors，覆盖 parseDictionary 的 nil receiver、空 token 流、错误 opening token、最大深度拒绝路径，并检查拒绝时 depth 不被意外改变。
- 测试仍集中在 Parser 模块原有测试文件；未增加测试文件，未改动生产解析代码。
- 提交：2264e06。测试尚未执行；当前 Actions Runner 分配阻塞仍未解决，故不能报告编译/通过或覆盖率数值。


## 2026-12-17 — Parser precondition 补测与 Actions 复核

- 最新 main HEAD：`264660d78cf10d0335abcaa12a117146c667f871`。Parser 测试文件增加两个集中测试：TestParseCompositePreconditionErrors（6 类入口/状态）与 TestParseDictionaryPreconditionErrors（4 类入口/状态），测试文件仍为 parser/parser_test.go。
- Lexer / Parser 顶层 Test/Fuzz 声明数静态统计为 173 / 132；当前测试文件路径仍仅有 lexer/lexer_test.go 与 parser/parser_test.go。声明数不是测试执行数或覆盖率。
- 最新 Go CI Run `50068392655` 与 Runner Diagnostic Run `50068392541` 均 completed/failure。Go CI Job `154357...`（以 Jobs API 为准）`runner_id=0`、`steps=[]`；Diagnostic 四平台 jobs 同样 `runner_id=0`、`steps=[]`。这表示未进入工作流步骤，不能据此认定测试代码失败或通过。
- 未取得可运行 Go runner，未执行 go test、gofmt、race、fuzz、vet；没有 coverprofile。Lexer/Parser 语句覆盖率仍为未测量，100% 目标未验收。
- 下一步优先解决 Actions Runner 启动阻塞；恢复后先运行 gofmt 与 go test ./...，再采集两个包独立 coverprofile，依据真实未覆盖语句继续补测。


## 2026-12-17 — Parser composite precondition tests finalized

- 当前 main HEAD：`db6f1c6539e864fcf074d78fa4a0ab526fc93353`。Parser 测试文件新增 `TestParseCompositePreconditionErrors` 与 `TestParseDictionaryPreconditionErrors`，并整理新增代码格式；Parser 测试仍集中在 `parser/parser_test.go`。
- 静态审计：Lexer 173 个、Parser 132 个顶层 Test/Fuzz 声明，均无重复函数名；测试文件总数仍为两个：`lexer/lexer_test.go`、`parser/parser_test.go`。
- 对最新 HEAD 触发的 Go CI Run `50068566846`，Job `154357706199` failure、`runner_id=0`、`steps=[]`；Runner Diagnostic Run `50068567143` 的 Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个 Job（`154357705116`、`154357705630`、`154357705632`、`154357705777`）也全部 `runner_id=0`、`steps=[]`。Go 命令没有执行。
- 当前无可用 Go 执行结果和 coverprofile；本轮新增测试未验证编译/通过。Lexer/Parser 语句覆盖率仍为未测量，100% 目标未验收。


## 2026-12-17 — Binary array reference 边界补测

- 在既有 `parser/parser_test.go` 增加 `TestBinaryObjectNodeRejectsInvalidArrayReferenceRanges`，覆盖二进制数组引用的负 offset、负 length、offset 超出对象表、length 超出对象表四类非法范围，并校验错误位置。
- 新增测试随后整理格式，未新增测试文件、未修改生产解析代码。
- 代码提交：`609fd02`；格式整理提交：`4c596c4`。
- 本轮尚未取得 Go runner 执行结果，因此新增测试未宣称通过；语句覆盖率仍未测量。


## 2026-12-17 — Binary object executable attribute matrix

- 在 `parser/parser_test.go` 增加 `TestBinaryObjectNodeExecutableAttributeMatrix`，覆盖二进制对象类型 0/1/2/3/4/5/6/10 的 Executable 属性语义，以及 Type 3 编码系统名称 Literal 位优先规则、Type 6 忽略 Executable 位的规则。
- 每个用例同时校验 AST atom 类型、Token.Kind、源位置和原始 Value 保留情况。
- 代码提交：`86ecec4`；格式整理提交：`b6221d9`。测试文件仍按 Parser 模块集中，未新增文件、未改生产代码。
- 本轮尚未取得可执行 Go runner；新增测试未获得实际编译或执行结果，覆盖率仍未测量。


## 2026-12-17 — Latest CI verification after executable matrix

- 最新 main HEAD：`6a7e7ac28a185a1c246af045081347014eb65809`。静态统计 Lexer 173、Parser 134 个顶层 Test/Fuzz 声明，均无重名；仓库仍只有 `lexer/lexer_test.go` 与 `parser/parser_test.go` 两个测试文件。
- 最新 Go CI Run `50069108355` Job `154359596840` 已结束为 failure，但 `runner_id=0`、`steps=[]`；Runner Diagnostic Run `50069108331` 的已完成平台 jobs 同样没有 runner/steps（其中 Ubuntu 22.04 job 当时仍未分配 runner）。这仍是执行环境启动前失败，不是 Go 测试结果。
- 本轮没有 `go test` 执行记录、race/fuzz/vet 结果或有效 coverprofile；不能判定新增测试编译通过，解析语句覆盖率仍未测量。


## 2026-12-17 — String-backed atom payload validation

- 在现有 `parser/parser_test.go` 扩展 `validateAtomPayload` 专项验证：Name、LiteralName、ImmediatelyEvaluatedName、String 四类字符串载荷分别拒绝 nil、整数、字节切片和布尔值；同时确认四类均接受空字符串。
- 新增 `TestValidateAtomPayloadRejectsEveryStringBackedKind` 与 `TestValidateAtomPayloadAcceptsEmptyStringValues`，不改生产代码，不新增测试文件。
- 提交：`a1a6bc7`；格式整理：`3722139`。测试未能在本环境实际执行，不能据此宣称编译或测试通过；语句覆盖率仍未测量。


## 2026-12-17 — Composite parser depth restoration

- 在 `parser/parser_test.go` 新增 `TestCompositeDepthIsRestoredAfterEveryExit`，覆盖 Array 与 Dictionary 两种复合解析器在成功、子节点解析失败、输入未闭合三类退出路径后，均恢复调用前的 `Parser.depth`。
- 该测试直接验证 `parseComposite` / `parseDictionary` 的 defer 清理行为，不改生产代码；仍复用 Parser 单一测试文件。
- 提交：`f3ca840`（初始测试）、`04a472e`（修正子节点失败场景）、`e67bc46`（格式整理）。测试尚未实际执行，覆盖率未测量。


## 2026-12-17 — Verification snapshot

- 最新 main HEAD：`8abd3810fb8f2e3f80327e38441a02facdaaff90`。Lexer 173、Parser 137 个顶层 Test/Fuzz 声明，未发现重名；测试文件仍仅 `lexer/lexer_test.go`、`parser/parser_test.go`。
- Go CI Run `50069664656` 的 test job 以 failure 结束，但 `runner_id=0`、`steps=[]`；Runner smoke test Run `50069664896` 的已完成平台 jobs 也未分配 runner、没有步骤。失败发生在执行环境启动前。
- 本轮新增测试未实际编译或执行；未生成 coverprofile，100% 语句覆盖率目标仍未验收。


## 2026-12-17 — Negative parser cursor guard

- 审计 `Parser.current()` 时发现仅判断 `pos >= len(tokens)`，若内部游标意外为负数会发生切片越界 panic。现增加 `pos < 0` 防护，非法游标返回零值 Token 与 `false`；`endPosition()` 在该边界下回退到最后一个 Token 的 End 位置。
- 在既有 `parser/parser_test.go` 新增 `TestParserInternalBoundaryHelpersRejectNegativeCursor`，覆盖非法游标读取与错误位置回退。未新增测试文件。
- 生产代码提交：`20aab13`；测试提交：`3429ccb`；格式整理：`d1e04a9`。本轮测试未能在 Go runner 上实际执行，覆盖率仍未测量。


## 2026-12-17 — Latest CI runner check

- 最新 main HEAD：`36944d222cfb84ee015f62eddb6b9a3b6c450ba0`。静态统计 Lexer 173、Parser 138 个顶层 Test/Fuzz 声明，未发现重名；测试文件仍只有 lexer 与 parser 各一个。
- Go CI Run `50069946754` 的 test job 已完成失败，`runner_id=0`、`steps=[]`。Runner smoke Run `50069946852` 的四个平台 job 也全部以 `runner_id=0`、`steps=[]` 结束，未执行测试步骤。
- 未运行 go test、race、fuzz、vet，未生成有效 coverage profile；语句覆盖率未测量，100%目标未验收。


## 2026-12-17 — Array payload cursor atomicity

- 修复 `parseObject` 对 `BinaryObjectSequence` 与 `HomogeneousNumberArray` 的游标提交时机：先完成载荷类型、元素和子对象验证及 AST 构造，全部成功后才推进 `p.pos`。此前这两类路径在载荷非法或子对象解码失败时会提前消费 Token，与普通 Atom 的失败行为不一致。
- 在 `parser/parser_test.go` 新增失败时游标不变、成功时游标恰好前进一位的两组表驱动测试，覆盖二进制序列错误载荷类型、错误子对象、同质数组错误载荷类型和非法元素，以及两类合法载荷。
- 生产代码提交：`d9871b5`；测试提交：`5ddff5e`；格式整理：`d0e001a`。尚未在 Go runner 上执行测试，覆盖率未测量。


## 2026-12-17 — Post-change CI allocation check

- 最新 main HEAD（本次检查前）：`11a92ef42675a032c61d601fd1f79df93f6db4dd`。静态声明统计 Lexer 173、Parser 140，无重名；测试文件仍为 `lexer/lexer_test.go` 与 `parser/parser_test.go`。
- 对应 Go CI Run `50070307989` 的 test job 已失败，`runner_id=0`、`steps=0`。Runner smoke Run `50070308059` 中三个已结束平台 job 同样 `runner_id=0`、`steps=0`，Ubuntu 22 runner job 尚未分配。不能视为 Go 测试执行结果。
- 本轮改动尚未实际执行 `go test ./...`、race、fuzz、vet；无 coverage profile，100%语句覆盖率仍未验收。


## 2026-12-17 — Composite parse failure rollback

- 审计发现 `parseComposite` 与 `parseDictionary` 在解析子节点失败、遇到不匹配结束符或输入未闭合时，会留下已消费的开头和部分子节点 Token。改为事务式游标语义：解析成功提交完整游标；任何错误均恢复到复合对象起始 Token，同时仍通过 defer 恢复嵌套深度。
- 在现有 `parser/parser_test.go` 增加 `TestCompositeParsersRollbackCursorOnFailure`，覆盖 Array/Dictionary 的非法子节点、不匹配结束符、EOF 未闭合；增加 `TestCompositeParsersCommitCursorOnSuccess` 验证成功路径完整消费。
- 生产代码提交：`8157a62`；测试提交：`e923b33`；格式整理：`0769a99`。尚未在 Go runner 上执行测试，覆盖率未测量。


## 2026-12-17 — CI allocation verification

- 最新 main HEAD：`13fad3f4420d19515ab3c823abaa4884584c1622`。静态 Test/Fuzz 声明统计：Lexer 173、Parser 142，无重名；测试文件仍仅 `lexer/lexer_test.go` 和 `parser/parser_test.go`。
- 对应 Go CI Run `50070657252` 的 test job 已结束失败，`runner_id=0`、`steps=0`。Runner smoke Run `50070657119` 的 macOS、Windows、Ubuntu jobs 已同样以 `runner_id=0`、`steps=0` 结束，Ubuntu 22 job 仍排队且未分配。以上均不是测试失败报告，而是 Runner 未启动。
- 本轮没有实际运行 `go test ./...`、race、fuzz、vet；没有 coverage profile，100%语句覆盖率尚未验收。


## 2026-12-17 — Nested composite rollback propagation

- 在已有 Array/Dictionary 游标回滚测试基础上，增加嵌套错误传播验证：Array 内嵌 Array、Array 内嵌 Dictionary、Dictionary 内嵌 Array、Dictionary 内嵌 Dictionary。子结构失败时，所有外层解析器均回滚到最外层起始 Token，且 `depth` 恢复为 0。
- 测试集中追加到 `parser/parser_test.go`，未创建新测试文件。测试提交：`068f1d5`；格式整理：`493fc58`。尚未在 Go runner 上执行测试，覆盖率未测量。


## 2026-12-17 — Go CI retry still blocked before runner allocation

- 当前 main 基线：`11ca90fc1e4fd67c943f12ee9987668b4bbe5bea`。本轮对 Go CI Run `50072796300` 的失败 Job 发起重试（attempt 2）；重试 Job `154374236389` 很快以 failure 结束，Jobs API 返回 `runner_id=null`、`steps=null`、`logs_url=null`。下载该 Job 日志端点返回 `BlobNotFound`，没有 checkout、Go setup、测试或覆盖率命令的执行证据。
- 同一提交 Runner Diagnostic Run `50072796364` 的四个平台 Job 均在数秒内失败，`runner_id=0` 且 `steps=[]`。结合 Go CI 的重试结果，问题仍位于 Actions Job/Runner 分配或启动阶段；现有证据不足以断言是仓库配置、账户额度还是 GitHub 服务端原因。
- 重新读取当前测试入口，Lexer 与 Parser 仍分别集中在 `lexer/lexer_test.go` 和 `parser/parser_test.go`，未新增分散测试文件。本轮不基于静态猜测补写覆盖率测试，也不修改解析器生产逻辑。
- 本轮未执行 `go test ./...`、Race、Fuzz、Vet，未生成 `lexer.cover` / `parser.cover`。Lexer/Parser 语句覆盖率继续标记为**未测量**，100% 目标未验收。恢复 Runner 后，必须先取得实际 coverprofile，再按未覆盖语句在现有模块测试文件中补齐。


## 2026-12-17 — Latest push-triggered CI allocation failure

- 上一轮文档提交触发 Go CI Run `50073504467`（run #1208），Job `154374942293` 已结束 failure；Jobs API 未提供 runner、steps 或 logs_url。该结果仍不能证明 Go 编译或测试命令运行过。
- 同提交 Runner Diagnostic Run `50073504377` 中 Ubuntu 与 Windows smoke jobs 已失败且无可用步骤信息，macOS 与 Ubuntu 22.04 jobs 当时仍排队。当前证据继续指向 Actions 执行环境未正常启动，但无法仅凭 API 响应确定根因。
- 不以 Runner 分配失败替代代码验证，也不盲目新增测试。Lexer/Parser 测试仍集中在各自单一测试文件；本轮没有生产代码变更、没有执行 `go test` / race / fuzz / vet，也没有有效 coverprofile。两模块语句覆盖率仍为未测量，100% 目标未验收。

## 2026-12-17 — Latest main coverage-run verification (ae9b542)

- `main` HEAD `ae9b542aef38c3ae886b8b772f1bca6b59cf3e76` 的专用覆盖率 Run `50074186091`（attempt 2）失败。Job `Go tests and package coverage` 的 Jobs API 字段为 `runner_id=0`、空 `runner_name`、`steps=[]`；没有 Go 命令执行证据，也没有 `lexer.cover` / `parser.cover` artifact。
- 同一提交 Go CI Run `50074186449`（attempt 2）与 Runner Diagnostic Run `50074186196` 四平台 jobs 同样在无 runner、无 steps 状态下失败。现有证据只支持“Runner 未分配/未启动”，不能归因为测试代码错误或断言失败。
- 不根据静态测试声明数量推算覆盖率，不在缺少覆盖报告时盲目堆叠测试。继续将 Lexer 与 Parser 测试分别集中在 `lexer/lexer_test.go`、`parser/parser_test.go`。
- 当前 Lexer/Parser 语句覆盖率均为**未测量**，100% 尚未验收。Runner 可用后执行 `go test ./...`，随后分别采集 `go test -coverprofile=lexer.cover ./lexer` 与 `go test -coverprofile=parser.cover ./parser`，再以 `go tool cover -func` 的真实未覆盖语句作为补测依据。

## Latest CI retry evidence (2026-12-17)

The failed jobs in Go CI run `50075073352` and Runner Diagnostic run `50075072969` were retried (attempt 2). Both attempts again concluded `failure`. The Go CI job and all four runner diagnostic jobs returned empty step arrays from the Actions jobs API. Consequently there is still no evidence that the runner started a shell, checked out source, or executed `go test`; no `lexer.cover` or `parser.cover` profile is available. Do not interpret this as a measured coverage result or as a test assertion failure. The 100% lexer/parser statement-coverage target remains open and unverified.


## 2026-12-17 — Check-run evidence for runner startup failure

- 最新 main HEAD 9dd1b63fa03a3beaad47276da53ccb15ba0e5c7c 的 Go CI Run 50075471988、Runner Diagnostic Run 50075471987 均失败。Run 时间戳显示 Go CI 约 3 秒结束；四个平台诊断 jobs 约 2–7 秒结束。
- Check-runs API 确认所有对应 jobs 均 completed/failure，且各自带有 1–2 条 annotations；但 Jobs API 没有 steps，runner ID 为 0 或未提供，job 日志下载返回 BlobNotFound。由此只能确认未取得 runner/步骤/测试证据，不能归因为 Go 测试断言失败。当前连接无法读取 annotation 正文。
- 本轮未生成 lexer.cover 或 parser.cover，也未运行 go test。两个包的语句覆盖率仍为**未测量**，100% 目标未验收；测试继续集中在 lexer/lexer_test.go、parser/parser_test.go。


## 2026-12-17 — Latest runner availability check

- main HEAD `87a0415417363bc59672ce47f9ede7f2b3911e5d` 的 Go CI Run `50075893716` 与 Runner Diagnostic Run `50075893792` 均在数秒内失败；test job 和四个平台 smoke jobs 均没有可用 steps。前一轮对应 job 日志下载返回 `BlobNotFound`。
- 静态复核三份 workflow 配置，均为 active 且包含有效步骤，runner 标签为 GitHub-hosted 标准标签；Go 版本配置与 `go.mod` 的 1.22 一致。未发现有证据支持的 workflow 配置错误，因此不修改 CI 或解析器代码。
- 本轮没有执行 go test、没有生成 lexer.cover / parser.cover。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。测试继续集中在 `lexer/lexer_test.go` 和 `parser/parser_test.go`。


## 2026-12-17 — Retry result

- 重试 Go CI Run `50076141970` 的失败 job 后，attempt 2 再次在数秒内失败，job `154384738895` 无 steps。Runner Diagnostic Run `50076142082` 的 attempt 2 中 Ubuntu 22.04、Ubuntu 24.04、Windows smoke jobs 也再次失败且无 steps；macOS job 在最后检查时仍 queued。
- 因未取得 runner 和测试步骤证据，本轮没有 `go test` 结果、`lexer.cover` 或 `parser.cover`。Lexer/Parser 语句覆盖率仍**未测量**，100% 目标未验收。未更改解析器或测试代码。


## 2026-12-17 — Latest workflow run remains blocked before test steps

- 最新 HEAD `7befdb4` 对应 Go CI Run `50076402419`：job `154385158630` failure、无 steps。Runner Diagnostic Run `50076402458`：Ubuntu 22.04 / Ubuntu 24.04 / Windows jobs failure、无 steps，macOS job 在检查时仍 queued。
- 对前一轮 attempt 2 的 job 进一步请求 steps 与 logs：steps API 返回空数组，日志 API 返回 `BlobNotFound`，未能取得 runner 分配/启动错误正文。当前 GitHub 连接无法读取仓库 Actions 管理设置或 Billing 信息。
- 需要仓库管理员核实 Settings → Actions → General 的 Actions/runner policy，以及账户/组织 Billing → Usage 的 Actions 使用额度/付款状态。未取得测试执行证据，因此未运行或报告覆盖率；Lexer/Parser 100% 仍未验收。


## 2026-12-18 — Latest main CI evidence (07bb35b)

- Go CI run `50097848650` (attempt 2) failed before any observable job steps. Job `154462603411` returned an empty Steps API result; log retrieval returned `BlobNotFound`; no workflow artifacts were produced.
- Runner Diagnostic run `50097848635` was still queued when checked. The dedicated coverage workflow remains configured with package-specific coverprofiles and a strict 100.0% gate, but this documentation-only commit did not match its source-path push filter.
- No valid `lexer.cover` or `parser.cover` profile exists for this HEAD. Both statement-coverage values remain **unmeasured**, not zero and not passing. Keep tests in the existing module-level test files; resume branch-driven additions only after executable coverage reports are available.


## 2026-12-18 — main HEAD 95dd44f：Runner retry 与解析覆盖率验收阻塞

- 审计基线：`main` HEAD `95dd44f15a0c25d02213833a7aa4fe0458689ed1`；本轮仅在 `main` 上操作。
- 最新 Go CI Run `50114295633`（#1306）首次 Job `154519253161` 在启动后约 3 秒 failure，Jobs API 没有 runner ID、runner 名称或执行 steps。已显式重试失败 Job，attempt 2 的 Job `154537771144` 同样约 3 秒 failure，仍无任何 steps；因此 checkout、Go setup、`go test`、coverage、Race、Fuzz、Vet 均未得到执行证据。日志下载端点返回 HTTP 404 `BlobNotFound`。
- 同提交 Runner Diagnostic Run `50114295686`（#594）：Ubuntu 22.04、Ubuntu 24.04、Windows smoke-test jobs 均在无 runner、无 steps 状态下失败；macOS job 仍 queued。跨平台结果支持“Actions 执行环境未启动”的判断，但无法从当前 API 证据确定账户额度、组织策略或 GitHub 服务端的具体根因。
- 复核 `.github/workflows/ci.yml`：全量测试、Lexer/Parser 独立 coverprofile、100.0% 语句覆盖率门禁、artifact 上传、Race、Fuzz、Vet 已配置；本次失败发生在步骤执行前，配置存在不代表命令已运行。
- Lexer 与 Parser 测试仍分别集中于 `lexer/lexer_test.go`、`parser/parser_test.go`，未新增分散测试文件。没有实际 coverprofile 和未覆盖语句清单，不猜测性改动生产解析器或堆叠测试用例。
- Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。恢复可执行 Runner 后，先执行 `go test ./...` 和两个包的独立 coverprofile，再根据 `go tool cover -func` 的逐函数结果集中补测，直至两个包均达到 100.0%。


## 2026-12-18 — Go CI retry #1307 与本地网络复核

- 基线：`main` HEAD `5670036ab4c4fec55ea9cd17e7e52ddf41c7ce2c`。针对 Go CI Run `50119689071` 的失败 Job 发起 attempt 2 重试；重试 Job `154538696034` 仍以 failure 结束，`runner_id=0`、`steps=[]`。没有 checkout、Go setup、编译、测试或覆盖率命令执行证据。
- 同提交 Runner Diagnostic Run `50119689128` 的 Ubuntu 24.04 Job 同样无 runner、无 steps 后失败；Ubuntu 22.04、Windows、macOS jobs 在检查时仍 queued。不能仅据此确定组织策略、账户额度或 GitHub 服务端的具体根因。
- 再次尝试本地执行：Go `1.23.2` 已安装，但 `git ls-remote https://github.com/jilieryuyi/go-PostScript.git HEAD` 因当前容器 DNS 无法解析 `github.com` 而失败；源码未能 checkout，未运行任何 Go 测试。
- Lexer 与 Parser 测试文件仍分别集中于 `lexer/lexer_test.go`、`parser/parser_test.go`。本轮没有 coverprofile，两个包的语句覆盖率继续为**未测量**，100% 目标未验收。无真实未覆盖语句清单，不猜测性修改生产解析器或添加测试。
- 后续需先恢复 GitHub Actions Runner 或本地网络执行通道；随后运行 `go test ./...`、两个包独立 coverprofile、Race、Fuzz、Vet，并按真实未覆盖语句定向补齐。


## 2026-12-18 — main HEAD d0aff22：再次重试 Go CI 仍未进入测试步骤

- 基线：`main` HEAD `d0aff2205d4cc8322a70599dd79f3c314d67bbe7`。Go CI Run `50124230312`（#1309）原 attempt 3 的 test Job `154556839343` 已失败且 Steps API 返回空数组；本轮通过 GitHub 接受该 Job 重跑。重跑后 Run 显示 attempt 4，Job `154558511900` 在数秒内再次 failure，Jobs API 仍为 `steps=null`，日志下载返回 `BlobNotFound`，没有 checkout、Go setup、`go test` 或 coverage 执行证据。
- 同提交 Runner Diagnostic Run `50124230398`（#597）检查时 Ubuntu 22.04、Ubuntu、Windows jobs 均 failure 且无 steps；macOS job 仍 queued。该结果仍不能确定具体是账户额度、组织策略、Runner 服务还是其他 GitHub 执行环境原因。
- 当前 `lexer/lexer_test.go` 含 173 个 Test/Fuzz 声明，`parser/parser_test.go` 含 156 个；两个文件均无测试声明重名。测试仍集中在各自模块文件，没有新增拆散测试文件。声明数量不代表语句覆盖率。
- 本轮没有可用 coverprofile 或未覆盖语句清单；Lexer / Parser 语句覆盖率继续为**未测量**，100% 目标未验收。没有真实执行证据，不做猜测性解析器改动或重复堆积测试。
- 下一步仍是先恢复可执行 Runner/本地源码通道，再运行 `go test ./...`、分别生成两个包的 coverprofile，并仅根据实际未覆盖语句在现有测试文件内集中补齐。


## 2026-12-18 — main HEAD 89c6895：Go CI #1311 与执行通道复核

- 最新基线：`main` HEAD `89c6895b4ce8ca39614c031154c42b2d78bf0ba4`。Go CI Run `50125567177`（#1311）test Job `154558848208` 再次 failure，Jobs API 的 `steps=null`；没有可下载日志或覆盖率 artifacts。
- 同提交 Runner Diagnostic Run `50125567282`：Ubuntu 22.04、Ubuntu 24.04、Windows smoke-test jobs 均 failure 且无 steps，macOS job 检查时仍 queued。不能据此断言具体根因。
- 本轮再次尝试从 GitHub 克隆 main 到本地执行环境，失败原因为 DNS 无法解析 `github.com`；未取得源码工作树，未运行 `go test`。
- 复核 `.github/workflows/ci.yml` 与 `.github/workflows/parser-lexer-coverage.yml`：两者均已配置测试与独立覆盖率收集；主 CI 还配置 100.0% 门禁、Race、Fuzz、Vet。专用覆盖率工作流支持 `workflow_dispatch`，并在 lexer/parser 源码变更时触发。当前阻塞发生在 Runner 未启动阶段，调整 Go 测试参数无法解决。
- Lexer / Parser 测试仍分别集中在 `lexer/lexer_test.go`、`parser/parser_test.go`。没有可用 coverprofile，两个包语句覆盖率仍为**未测量**；100% 目标未验收。不得把 Runner 启动失败记作测试失败，也不得把测试声明数量当作覆盖率。
- 下一步：恢复 GitHub Actions Runner 或本地 DNS/网络后，优先取得实际 coverprofile；在此之前不凭猜测改动解析器实现或重复添加测试。


## 2026-12-18 — main HEAD 97ad5cb：CI #1313 与本地执行通道复核

- 基线：`main` HEAD `97ad5cbbf2f7df149c6aad1daee6304d65cae0dc`。Go CI Run `50125773230`（#1313）test Job `154559579633` failure，Steps API 返回 `steps=null`，Run artifacts 为空；未见 checkout、Go setup、测试或覆盖率步骤。
- Runner Diagnostic Run `50125773313`（#601）检查时仍 queued；前几轮诊断中多个平台的 smoke-test jobs 已在无 steps 状态失败。尚无可用 Runner 启动日志，不能确定具体根因。
- 本轮在执行容器再次尝试 `git clone --depth 1 --branch main`，仍因 DNS 无法解析 `github.com` 而失败。未获得本地工作树，因此未运行 Go 测试、Race、Fuzz、Vet 或覆盖率工具。
- Lexer / Parser 语句覆盖率继续为**未测量**，100% 目标未验收。测试文件组织维持 `lexer/lexer_test.go` 与 `parser/parser_test.go` 各一个；本轮不凭空添加用例或修改解析器实现。
- 下一步必须先恢复至少一条真实执行通道（Actions Runner 或本地 GitHub 网络/DNS）。一旦恢复，第一批命令为 `go test ./...`、`go test ./lexer -coverprofile=lexer.cover`、`go test ./parser -coverprofile=parser.cover`，再按覆盖率报告补齐遗漏语句。

## 2026-12-18 — Go CI #1323 重试与 Runner Diagnostic #611 复核

- 审计基线：`main` 当前 HEAD `bb33599b9e0a01c42635c2d97281c92eead9bd08`。对 Go CI Run `50127455018` 的 test Job 发起单 Job 重试；新 Job `154568267706` 再次 completed/failure。Jobs API 未提供可用 steps/logs，日志下载返回 `BlobNotFound`，Run 无 coverage artifacts。
- 同提交 Runner Diagnostic Run `50127455048`：Ubuntu、Ubuntu 22.04、Windows jobs `154565458552`、`154565459053`、`154565459080` 均 failure 且无 steps；macOS job `154565459085` 在本次检查时仍 queued。诊断仍未提供可用执行环境。
- 复核 `.github/workflows/ci.yml`：工作流已包含 gofmt、`go test ./...`、Lexer/Parser 独立 coverprofile、100.0% 门禁、race、fuzz 与 vet。由于 Job 未进入任何可观察步骤，不能将失败归因于源码，也不能声称这些命令已运行。
- 本轮没有可用本地源码执行环境（此前克隆因 DNS 无法解析 github.com 失败），未执行 Go 测试、Race、Fuzz、Vet，未生成 `lexer.cover` / `parser.cover`。Lexer 与 Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 测试组织保持模块集中：`lexer/lexer_test.go` 与 `parser/parser_test.go`。不再对无步骤失败 Job 做无效连续重试；待 Runner 恢复或取得可执行源码环境后，先运行全量测试与两个独立 coverprofile，再按真实未覆盖行补测。


## 2026-12-18 — main 最新 Go CI #1341 attempt 5 复核

- 当前 `main` HEAD 为 `b804c32b3aa9f18a08ec098b3fa6b26486e8a88e`；该 HEAD 相对最近代码触发提交 `0d90d936791149c1600bfce8bfd3a9bd5ee48a6e` 的后续变更是覆盖率阻塞文档记录。Go CI 配置仅对 Go 源码、模块文件和 workflow 路径触发，因此本次文档提交本身不触发新的 Go 测试。
- 最近一次代码变更对应 Go CI Run `50187775092`（#1341，push，attempt 5）已 completed/failure。Jobs API 对 test Job `154810181497` 返回 `runner_id=0`、空 `runner_name`、`steps=[]`；即仍未分配 Runner，checkout、Go setup、gofmt、`go test` 和 coverage 命令均无执行记录。
- CI workflow 当前仍包含全量测试、Lexer/Parser 独立 coverprofile、100.0% 语句覆盖率门禁、Race、Fuzz、Vet。配置已存在，但本次运行没有执行步骤或 coverage artifacts，不能据此推断源码通过或失败。
- 本轮重新核对 `main` 文件树：Lexer 测试仍集中于 `lexer/lexer_test.go`，Parser 测试仍集中于 `parser/parser_test.go`；没有新增同模块分散测试文件。
- **Lexer / Parser 语句覆盖率仍为未测量，100% 目标未验收。** 当前连接只提供 GitHub 文件读写能力，不能在该连接中运行 Go 命令；此前容器克隆又受 GitHub DNS 解析失败阻塞。没有真实 coverprofile，不猜测性修改解析器或添加重复测试。
- 本轮只更新本审计记录，不重试已确认无 Runner 的 Job，也不制造未经执行验证的代码提交。下一步需要仓库/组织管理员检查 Actions hosted-runner 可用性、Billing/使用额度及策略，或恢复本地 GitHub 网络；取得执行环境后立即运行 `go test ./...` 和两个包独立覆盖率报告，再按实际未覆盖语句补测。


## 2026-12-18 — Go CI #1341 attempt 7 最新复核

- 当前 `main` HEAD：`4cb8f0d150e0983c611cc871dee56266bff85ffe`。最新 Go CI Run `50187775092`（#1341，head SHA `0d90d936791149c1600bfce8bfd3a9bd5ee48a6e`，attempt 7）已 failure；Job `154818338942` 的 Jobs API 返回 `runner_id=0`、空 runner 名称、`steps=[]`。
- Job 日志下载返回 `BlobNotFound`，Run Artifacts 接口返回 `artifacts=[]`。因此没有 checkout、Go setup、测试、coverprofile 或覆盖率门禁的执行证据；不能将此次失败归类为 Go 测试失败或通过。
- 已重新核对 `.github/workflows/ci.yml`：全量测试、Lexer/Parser 独立 coverprofile、100.0% 门禁、race、fuzz、vet 均在工作流中配置，但这些步骤尚未被 runner 执行验证。
- 本轮不重复重试同一类无 steps 的 Job，也不对解析器/词法器作无依据改动。Lexer/Parser 语句覆盖率仍为**未测量**，100% 未验收。测试继续集中于 `lexer/lexer_test.go` 与 `parser/parser_test.go`。
- 下一步应先由仓库所有者检查 GitHub Actions/runner 可用性与失败 annotation，再在 runner 恢复后执行 `go test ./...` 和两个独立 coverprofile，按真实未覆盖语句补测。


## 2026-12-18 — PLRM §3.14.2–§3.14.3 二进制对象语义交叉审计

- 依据 Adobe PLRM 第三版 §3.14.2、§3.14.3、§3.14.4 复核 binary object sequence 的四种 token type、normal/extended header、八字节对象记录、literal/executable 属性、type 3 name 与 type 6 immediately evaluated name、系统名称索引和数组引用语义。
- 核对 `lexer/binary.go` 与 `parser/parser.go`：BOS 根节点保留 executable-array 属性；type 6 忽略记录自身的 literal/executable 位；type 3 的属性由记录位决定；type 9 数组保留自身属性并通过对象表引用展开；共享/递归数组在语法树物化阶段保持有限展开。现有集中测试已覆盖上述关键语义，包括 `TestLexBinaryObjectSequenceImmediatelyEvaluatedSystemNameIgnoresAttribute`、`TestParseBinaryObjectSequencePreservesNameExecutionAttributes`、`TestParseBinaryObjectSequenceCycleHonorsMaxDepth`。
- 本次交叉审计未发现足以证明需要改变解析语义的缺陷，因此不做推测性生产代码修改，也不重复添加已有测试。该结论仅是规范与源码静态核对，不是运行时验证或覆盖率结果。
- 当前 Lexer / Parser 语句覆盖率仍为**未测量**；必须取得独立 coverprofile 才能确认 100%。CI Runner 未启动步骤不阻止继续审计与后续实现。

## 2026-12-18 — Parser slice-clone fallback coverage increment 22

- 静态检查 `cloneTokenValueWithSeen` 中 `[]any` / `[]byte` 在 slice-region registry 缺失时的独立复制分支；正常 `cloneTokenValue` 会预先建立 registry，因此新增直接 helper 调用用例验证防御性 fallback。
- `parser/parser_test.go` 新增 `TestCloneTokenValueWithoutSliceRegionRegistry`，覆盖 interface slice、嵌套 byte slice、直接 byte slice 的值保留与底层存储隔离。
- 这是新增语句覆盖候选，不代表已取得 coverprofile；需待 Go Runner 可执行后以报告确认覆盖率变化。

### 增量 22 的执行状态

- 新增 fallback 用例已写入并回读确认，但没有本地或 CI 执行结果。
- Go CI #1407 与 Runner Diagnostic #721 均在 steps 为空、logs_url 为空的状态下失败；未执行任何 Go 命令。
- 不将 Runner 启动失败记为源码测试失败或通过。Lexer / Parser coverprofile 仍缺失，100% 语句覆盖率继续标记为未测量。

## 2026-12-18 — Parser slice-clone capacity-tail coverage increment 23

- 继续补充 nil slice-region registry fallback 的 capacity-tail 边界：slice 的 len 小于 cap 时，clone 必须复制完整容量范围，而不只是可见长度。
- 现有集中测试新增 `[]any` hidden tail（包含嵌套 `[]byte`）和 `[]byte` hidden tail 场景，并检查克隆数据与源 backing storage 隔离。
- 新用例仍只是覆盖候选；没有 Go 执行或 coverprofile 证据，不能据此声称覆盖率提升或 100% 达标。

### 增量 23 的执行状态

- Go CI #1408 / Runner Diagnostic #729 均未产生 job steps、logs 或 coverage artifacts；没有 Go 命令实际执行的证据。
- 不将 Runner 启动失败当作源码测试结果；不重复重试无 steps 的 Job。Parser / Lexer coverage 仍未测量，100% 未验收。

## 2026-12-18 — Parser nil / empty slice-clone fallback coverage increment 24

- 对 nil slice-region registry 的直接 fallback 调用补充 typed-nil 与非 nil 零容量 payload 边界。
- 覆盖 typed-nil `*BinaryObjectSequence`、`[]any`、`[]byte`，并检查非 nil 空 slice 的 nilness / len / cap。
- 用例仍待实际 Go 执行确认；没有 coverprofile，不据此推断语句覆盖率或宣称 100% 达标。

### 增量 24 Runner 结果

- Go CI #1409 与 Runner Diagnostic #739 均在无 steps / 无 logs 状态下失败；没有 Go 测试或 coverage 执行证据。
- Parser / Lexer 语句覆盖率仍未测量，100% 未验收；不重复重试无步骤 Job。

## 2026-12-18 — Parser binary-sequence fallback graph-clone coverage increment 25

- 补充 `cloneTokenValueWithSeen` 对 `*BinaryObjectSequence` 的 fallback 图克隆用例。
- 覆盖对象 slice 容量尾部、共享 clone identity、嵌套可变 byte payload 隔离，以及 capacity-tail 中递归回指到 clone 的场景。
- 该用例尚未通过 Go 命令执行；未取得 coverprofile，不据此宣称覆盖率提升或 100% 达标。

### 增量 25 Runner 结果

- Go CI #1410 / Runner Diagnostic #749 均未产生 job steps、logs 或 coverage artifacts；没有 Go 测试实际执行证据。
- Parser / Lexer 语句覆盖率仍未测量，100% 未验收；不重复重试无步骤 Job。

## 2026-12-18 — Lexer token-span fuzz coverage increment 26

- 新增 Lexer fuzz target，针对任意字节输入检查 token source span 的单调性与边界、Token.Text 与原始输入切片一致、EOF 重复调用稳定，以及扫描步骤有界。
- 固定 seeds 覆盖文本、注释、复合对象、字符串、十六进制 / ASCII85、二进制 token introducer 和混合控制字节。
- Fuzz target 尚未执行；没有 coverprofile，不据此推断覆盖率提升或宣称 100% 达标。

### 增量 26 Runner 结果

- Go CI #1411 / Runner Diagnostic #759 均无 job steps、无 logs、无 coverage artifacts；没有 Go tests 或 fuzz 实际执行证据。
- Lexer / Parser 语句覆盖率仍未测量，100% 未验收；不重复重试无步骤 Job。

## 2026-12-18 — Binary object sequence decoder fuzz increment 27

- 增加 decoder 级 fuzz target，覆盖 token type、top-level count、header size、任意 payload 与 endian flag 组合。
- 对成功解码结果验证元数据一致性、对象数量以及 BinaryArrayReference 的有效范围。
- Fuzz 尚未执行；没有 coverprofile，不据此推断覆盖率提升或宣称 100% 达标。

### 增量 27 Runner 结果

- Go CI #1412 / Runner Diagnostic #769 均无 job steps、无 logs、无 coverage artifacts；没有 Go tests 或 fuzz 实际执行证据。
- Lexer / Parser 语句覆盖率仍未测量，100% 未验收；不重复重试无步骤 Job。

## 2026-12-18 — Parser AST composite-depth fuzz invariant increment 28

- 扩展既有 arbitrary-token-stream fuzz 成功路径的 AST 结构校验，要求复合节点嵌套深度不超过配置的 maxDepth。
- 统计数组、过程、字典和 BOS 物化数组的复合深度；Atom 不增加深度。
- Fuzz 尚未执行；没有 coverprofile，不据此推断覆盖率提升或宣称 100% 达标。

### 增量 28 Runner 结果

- Go CI #1413 / Runner Diagnostic #779 均无 job steps、无 logs、无 coverage artifacts；没有 Go tests 或 fuzz 实际执行证据。
- Lexer / Parser 语句覆盖率仍未测量，100% 未验收；不重复重试无步骤 Job。

## 2026-12-18 — PostScript name escape decoder fuzz increment 29

- 新增 name decoder 级 fuzz target，针对任意字节序列验证普通字节保留、`#xx` 十六进制转义解码，以及截断 / 非十六进制转义的错误处理。
- 使用独立参考算法作为成功结果 oracle，测试保留在 `lexer/lexer_test.go`。
- Fuzz 尚未执行；没有 coverprofile，不据此推断覆盖率提升或宣称 100% 达标。

### 增量 29 Runner 结果

- Go CI #1414 / Runner Diagnostic #789 均无 job steps、无 logs、无 coverage artifacts；没有 Go tests 或 fuzz 实际执行证据。
- Lexer / Parser 语句覆盖率仍未测量，100% 未验收；不重复重试无步骤 Job。

## 2026-12-18 — PostScript numeric grammar classification fuzz increment 30

- 新增数字词法分类 fuzz target，使用独立参考算法检查 radix integer、signed decimal integer、decimal real 的语法分类。
- 对 `parseNumber` 额外验证：不接受语法无效 token，成功转换的实数必须有限。
- Fuzz 尚未执行；没有 coverprofile，不据此推断覆盖率提升或宣称 100% 达标。

### 增量 30 Runner 结果

- Go CI #1415 / Runner Diagnostic #799 均无 job steps、无 logs、无 coverage artifacts；没有 Go tests 或 fuzz 实际执行证据。
- Lexer / Parser 语句覆盖率仍未测量，100% 未验收；不重复重试无步骤 Job。

## 2026-12-18 — ASCII85 arbitrary-payload round-trip fuzz increment 31

- 新增 ASCII85 任意负载往返 fuzz，覆盖 PostScript 空格、Tab、LF、CR、FF、VT 在编码数据中的穿插。
- 核对解码字节、token 类型、完整源文本和 EOF 偏移。输入单例上限 4096 字节。
- Fuzz 尚未执行；没有 coverprofile，不据此推断覆盖率提升或宣称 100% 达标。

### 增量 31 Runner 结果

- Go CI #1416 / Runner Diagnostic #809 均无 job steps、无 logs、无 coverage artifacts；没有 Go tests 或 fuzz 实际执行证据。
- Lexer / Parser 语句覆盖率仍未测量，100% 未验收；不重复重试无步骤 Job。


## 2026-12-18 — ASCII85 whitespace grammar correction increment 32

- 对照 PostScript lexical whitespace 规则复核 ASCII85 fuzz oracle，确认 Vertical Tab（0x0B）不属于 PostScript whitespace；标准集合为 NUL、HT、LF、FF、CR、Space。
- 修正 `FuzzASCII85RoundTripWithPostScriptWhitespace` 的生成字节集合，并在既有 `lexer/lexer_test.go` 增加 VT 拒绝回归断言。生产 `isWhite` 已正确，无需改动。
- Go tests / fuzz / coverprofile 尚无执行证据；Lexer / Parser 语句覆盖率仍未测量，100% 未验收。


### Increment 32 — runner outcome

- Go CI #1418 and Runner Diagnostic #825 failed before runner allocation (`runner_id=0`, `steps=[]`). No checkout, Go setup, tests, fuzz, or coverage steps ran.
- Lexer / Parser coverage remains unmeasured; 100% remains unaccepted. L32-05 stays pending and runner allocation failure is not classified as a source failure.


## 2026-12-18 — Parser homogeneous-array depth matrix increment 33

- 扩展现有 Parser 深度边界测试，覆盖 Homogeneous Number Array 位于 array、procedure、dictionary 内时共享同一 composite-depth budget。
- 该测试扩展是覆盖候选；未取得 Go 执行或 coverprofile 前，不推断覆盖率提升。100% 语句覆盖率仍未测量、未验收。


### Increment 33 — validation update

- Normalized the dictionary delimiter literal in `parser/parser_test.go` for gofmt consistency.
- Runner Diagnostic #837 failed before runner allocation (`runner_id=0`, `steps=[]`). Go CI #1420 remained queued at the latest check; Parser coverprofile is not available and 100% remains unaccepted.


## 2026-12-18 — Parser BOS metadata boundary matrix increment 34

- 新增最大合法 fixed-point real scale（31）接受断言，扩展不支持 BOS object type 7/8 的拒绝矩阵。
- 这些是解析器验证边界的回归覆盖候选；未取得 Go 执行或 coverprofile 前，不推断覆盖率提升。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


### Increment 34 — validation outcome

- Go CI #1421 failed before runner allocation (runner_id=0, steps=[]). No Parser test execution or coverprofile was produced. The 100% statement-coverage target remains unmeasured and unaccepted.


## 2026-12-18 — Parser BOS empty-reference boundary increment 35

- 新增 BOS 数组引用 Offset=len(Objects)、Length=0 的合法边界测试，并扩展 Parser arbitrary-token Fuzz 种子以覆盖普通引用、自引用和尾部空区间。
- 该增量增加边界断言与 fuzz corpus reachability；未取得 Go 执行或 coverprofile 前，不推断覆盖率提升。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


### Increment 35 — validation outcome

- Go CI #1422 failed before runner allocation (runner_id=0, steps=[]). No Parser test/fuzz execution or coverprofile was produced. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


## 2026-12-18 — Parser atom-payload non-atomic kind matrix increment 36

- 新增非原子 Token fallback 矩阵测试，验证 validateAtomPayload 对结构 Token、BOS/Homogeneous Number Array 和未知 kind 不执行原子 payload 断言。
- 未取得 Go 执行或 coverprofile 前，不推断覆盖率提升。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser malformed atomic payload cursor invariant increment 37

- 新增原子 Token 畸形 payload 的 parseObject 直接测试，覆盖错误类型、源位置保留和失败时游标不前进。
- 未取得 Go 执行或 coverprofile 前，不推断覆盖率提升。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


### Increment 37 — validation outcome

- Go CI #1424 failed before runner allocation (runner_id=0, steps=[]). No Parser test or coverprofile was produced. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


## 2026-12-18 — Parser BOS UTF-8 byte-length metadata increment 38

- `binaryObjectNode` 的 BOS Name / ImmediatelyEvaluatedName / String 长度元数据按 UTF-8 字节数校验；新增多字节值正反向测试锁定该契约。
- Go tests 与 coverprofile 尚待 Runner 实际执行；Lexer / Parser 100% 语句覆盖率未测量、未验收。


### Increment 38 — validation outcome

- Go CI #1425 failed before runner allocation (runner_id=0, steps=[]). No Parser test or coverprofile was produced. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


## 2026-12-18 — Parser BOS reachable-record validation increment 39

- BOS 对象表的验证范围由声明的顶层记录与递归数组引用决定；新增测试锁定未引用尾记录与可达非法记录的区别。
- Go tests 与 coverprofile 尚待 Runner 实际执行；Lexer / Parser 100% 语句覆盖率未测量、未验收。


### Increment 39 — validation outcome

- Go CI #1426 failed before runner allocation (runner_id=0, steps=[]). No Parser test or coverprofile was produced. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


### Increment 40 — BOS empty-name payload boundaries

- Added TestBinaryObjectNodeAcceptsEmptyNamePayloadBoundaries for zero-byte Type 3 / Type 6 names and 0xffff system-name sentinel handling, including executable attributes.
- Go tests and coverprofile remain pending; Lexer / Parser 100% statement coverage is not measured or accepted.


### Increment 40 — validation and review

- Go CI #1427 failed before runner allocation (runner_id=0, steps=[]); no Go tests or coverprofile were produced. P40-06 remains pending.
- Clarified the Type 3 default non-executable empty-name test label; no behavior changed. 100% statement coverage remains unmeasured and unaccepted.


### Increment 41 — oversized radix base

- Extended Lexer tests for a decimal radix-base prefix that overflows host int: numericSyntax rejects it, parseNumber rejects it, and Next falls back to Name.
- Go tests and coverprofile remain pending; Lexer / Parser 100% statement coverage is not measured or accepted.


### Increment 41 — validation outcome

- Go CI #1430 failed before runner allocation (runner_id=0, steps=[]). No tests, fuzzing, or coverprofile were produced. P41-06 remains pending; 100% Lexer / Parser statement coverage is not measured or accepted.


## 2026-12-18 — Lexer opaque-CR continuation coverage increment 52

- 在既有 lexer/lexer_test.go 增加 TestAdvanceAfterOpaqueCRDistinguishesFollowingBytes，覆盖 opaque payload 以 CR 结束后，后续非 LF 字节分别经 advance / advanceOpaque 消费的 pendingCR 清理分支。
- 验证非 LF 字节只推进列号，紧随其后的 LF 再推进行号；不改变生产代码，不新增测试文件。
- Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser payload graph discovery coverage increment 53

- 在 parser/parser_test.go 增加 TestPrepareTokenSliceClonesSkipsEmptyPayloadsAndTerminatesSequenceCycles，明确覆盖 prepareTokenSliceClones 对 nil / 零容量切片、nil BOS、nil Objects、自引用 BOS 和空输入的保护分支。
- 无生产代码改动，无新增测试文件。Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser empty BOS object-table increment 54

- 新增 TestCloneTokenValuePreservesNonNilEmptyBinaryObjectTable，针对 BinaryObjectSequence.Objects 的非 nil 空切片分支验证克隆后的 nilness 与 len/cap。
- 无生产代码改动，无新增测试文件。Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser zero-length BOS capacity-tail increment 55

- 新增 TestCloneTokenValueDetachesZeroLengthBinaryObjectCapacityTail，覆盖 BinaryObjectSequence.Objects len=0/cap=1 的隐藏容量尾部对象与嵌套可变 byte payload 的克隆隔离。
- 无生产代码改动，无新增测试文件。Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser empty byte payload increment 56

- 新增 TestCloneTokenValueDetachesEmptyBytePayloadInZeroLengthObjectTail，覆盖 BOS Objects len=0/cap=1 隐藏记录中的非 nil、len=0、cap>0 byte payload，验证克隆容量及底层存储隔离。
- 无生产代码改动，无新增测试文件。Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser interior empty slice views increment 57

- 新增 TestCloneTokenValuePreservesInteriorEmptyViews，覆盖 interior offset 的空 []any / []byte 视图先于 wider view 被发现时，偏移与共享克隆 backing 的保留行为。
- 无生产代码改动，无新增测试文件。Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser transitive overlapping slice views increment 58

- 在 `parser/parser_test.go` 强化 `TestCloneTokenValueMergesTransitiveOverlappingSliceRegions`，移除重复测试函数，覆盖 []any / []byte 的三段传递重叠视图，专门命中 region 被连续扩展两次的路径。
- 测试断言克隆容量、视图偏移关系、克隆内部别名一致性和源 backing 隔离。
- 当前只有源码级测试增量，没有 Go 执行或 coverprofile 证据；不得据此声称覆盖率已经提升。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser []any cross-BOS graph identity increment 59

- 新增 TestCloneTokenValuePreservesAnySliceIdentityAcrossBinarySequence，补齐 []any 在顶层 token payload 与 BinaryObjectSequence.Objects 嵌套 payload 之间的共享 backing identity 覆盖。
- 验证相同 len/cap 与底层地址、克隆内部跨容器修改可见、容量尾部仍共享，以及源 backing 与克隆隔离。
- 测试集中在 parser/parser_test.go，无生产代码改动、无新增测试文件。Go tests / coverprofile 尚未执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser cross-token []any/BOS identity increment 60

- 新增 TestNewPreservesSharedAnySliceIdentityAcrossBinarySequenceTokens，覆盖 NewWithMaxDepth 全 Token 克隆上下文中，顶层 Token []any payload 与另一个 Token 的 BinaryObjectSequence.Objects payload 共享 backing 的场景。
- 验证跨 Token 底层地址身份、len/cap、双向修改可见、容量尾部共享及源数据隔离。
- 测试集中在 parser/parser_test.go，无生产代码改动、无新增测试文件。Go tests / coverprofile 尚未执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Parser default max depth increment 61

- 新增构造器默认深度覆盖：NewWithMaxDepth 接收 0、-1、-256 时均回退到 256；New 默认 maxDepth 为 256。
- 测试集中在 parser/parser_test.go，无生产代码改动、无新增测试文件。Go tests / coverprofile 尚未执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Parser default-depth test consolidation increment 62

- 清理重复构造器测试，将 -256 纳入已有行为边界矩阵；实际解析测试验证默认深度 256 的接受与超限拒绝。
- 无生产代码改动、无新增测试文件。Go tests / coverprofile 未执行；Lexer / Parser 100%语句覆盖率仍未测量、未验收。
- Increment 62 复核补充：TestParseDefaultDepthForNonPositiveLimit 也覆盖 -256；与 NewWithMaxDepth 深度边界行为测试共同验证默认值回退。尚无实际测试执行证据。

## 2026-12-18 — Parser BOS length metadata increment 63

- 新增非法 BOS 对象长度元数据回归用例，覆盖 null/mark、integer、real scale、name/sentinel、boolean、string 及 immediately evaluated name。
- 无生产代码改动、无新增测试文件。Go tests / coverprofile 未执行；Lexer / Parser 100%语句覆盖率未测量、未验收。

## 2026-12-18 — Parser test consolidation increment 64

- Increment 63 新增用例与既有 TestBinaryObjectNodeRejectsInvalidLengthMetadata 重复，已移除重复函数；原有九类用例现在断言具体错误消息。
- 本轮为测试质量修正，不代表覆盖率提升。Go tests / coverprofile 未执行；100%语句覆盖率未验收。

## 2026-12-18 — Parser branch audit increment 65

- 静态核对 Parser 主分支组与集中测试：token/EOF/atom/homogeneous array、composite rollback/depth、BOS payload/metadata/reference graph、token graph cloning、Parse cache/concurrency 均已有对应测试主题。
- 本轮未新增测试或生产代码，避免无覆盖率报告时重复堆积用例。静态审计不代表实际语句覆盖率；Go tests / parser.cover 仍待可用 Runner。

## 2026-12-18 — CI trigger cleanup increment 66

- Runner Diagnostic 已移除文档目录 `docs/**` 的 push / pull_request 触发条件，保留 Go 源码、go.mod、go.sum、workflow 及手动诊断触发。
- 仅为 CI 触发治理；未运行 Go 测试，未生成覆盖率报告，100% 目标未验收。


## 2026-12-18 — Shared BOS token AST independence increment 92

- Extended the existing `TestNewPreservesSharedBinarySequenceIdentityAcrossTokens`: two tokens retain one shared, detached BinaryObjectSequence snapshot and are then parsed independently.
- Both materialized roots are checked for the expected array containing integer 7. Mutating the first AST leaf must leave the second AST leaf unchanged.
- No production changes, no new test function or file. Test commit: `c6fcd3c9107275407f1223500ec4594963ed02b3`; plan: `docs/plans/2026-12-18-parser-coverage-increment-92.md`.
- Go tests and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.


### Increment 92 — exact CI evidence

- Go CI Run `50286892316` (#1606), Job `155106984111`: failure; Jobs API returned `steps=null`, `logs_url=null`; a separate steps query returned an empty list.
- Runner Diagnostic Run `50286892343` (#1220), Job `155106983440`: failure; Jobs API returned `steps=null`, `logs_url=null`; a separate steps query returned an empty list.
- No Go test output or coverage artifact is available. The test remains execution-unverified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.


## 2026-12-18 — Shared cyclic BOS sibling expansion increment 93

- Extended the existing `TestBinaryObjectNodeSharedAndCyclicReferences` with one parent array referencing the same self-cyclic array record from two sibling positions.
- Both sibling branches must independently expand and terminate in a finite cycle-closing array leaf, exercising path-local cycle marker cleanup.
- No production changes, no new test function or file. Test commit: `7aa66db4ae9ded01ad48aeee188eaabd9864397b`; plan: `docs/plans/2026-12-18-parser-coverage-increment-93.md`.
- Go tests, gofmt and coverprofiles remain unexecuted; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.


### Increment 93 — exact CI evidence

- Go CI Run `50287185913` (#1607), Job `155107962973`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50287185862` (#1221), Job `155107961978`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- No Go test output or coverage artifact is available. The regression remains execution-unverified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
