# Language Front-End Coverage Audit

Updated: 2026-12-17

## Scope

This audit covers the source-language front end only:

- `lexer`: byte-oriented scanning, textual PostScript tokens, binary tokens, binary object sequences, source positions, and lexical diagnostics.
- `parser`: structural parsing, composite delimiters, execution attributes, binary object materialization, nesting limits, and syntax diagnostics.

It does **not** claim complete PostScript LanguageLevel 1/2/3 compatibility. Parsing coverage, Go statement coverage, operator coverage, and semantic conformance are separate measurements.

## Current test organization

Keep tests grouped by implementation package. Related cases belong in the existing package test file; do not create one-file-per-case test sprawl.

| Package | Test file | Test functions at audit | Focus |
| --- | --- | ---: | --- |
| lexer | `lexer/lexer_test.go` | 171 | Text grammar, PLRM numeric conformance corpus, numeric/name/string forms, byte boundaries, binary token families, BOS decoding, positions, resolver behavior, errors, fuzzing |
| parser | `parser/parser_test.go` | 115 | Atoms, arrays/procedures/dictionaries, malformed streams, depth limits, binary arrays/BOS, array-reference bounds, cycle handling, path cleanup after failed expansion, exhaustive unsupported BOS byte type codes, attributes, source spans, concurrency/cache behavior, fuzzing |

Test-function counts are inventory counts, not coverage percentages.

## Language grammar regression corpus

`lexer/lexer_test.go` includes a compact numeric-token corpus based on Adobe's *PostScript Language Reference*, 3rd edition, section 3.2. It checks the published decimal integer, real, and radix-number examples, preserving source spelling and verifying decoded values. Numeric-looking words outside the grammar are separately checked as names. This corpus is a targeted regression set, not a substitute for a complete PLRM grammar corpus. The name-escape regression iterates all 256 decoded byte values; the string-octal corpus iterates all 512 three-digit octal spellings and separately verifies the three-digit consumption limit. ASCII85 regression cases cover out-of-alphabet bytes, tuple overflow, invalid `z` placement, and opening-delimiter diagnostic positions. Parser BOS references now explicitly cover the valid empty range at the exact one-past-the-end object-table offset and reject a non-empty range from that offset.

## Coverage gates

The CI workflow currently runs:

1. `go test ./...`
2. Package coverage collection for `./lexer` and `./parser`
3. `go test -race ./...`
4. Lexer source fuzzing
5. Parser source fuzzing
6. Parser arbitrary-token-stream fuzzing
7. `go vet ./...`

Coverage profiles are uploaded as the `parser-coverage-reports` artifact when the runner reaches those steps.

The latest inspected push runs are Go CI Run `50026321050` (Job `154212387017`) and Runner Diagnostic Run `50026321126` (Jobs `154212387195` and `154212387875`), triggered by main commit `f9a89f56453180d55f87ecc08288124f942935cd`. All concluded with failure; the Jobs API returned `steps=null` and no job logs for each. The Go CI run has no artifacts. There is no evidence that a runner began checkout or executed any Go command. The failure therefore cannot be attributed to Go code, and no measured statement-coverage percentage is available. Do not treat an unavailable report as zero coverage or as a passing test run.

## Rules for the 100% parser-implementation coverage target

- Measure lexer and parser independently with `go test -coverprofile` and `go tool cover -func`.
- Close every uncovered statement/branch with a behavior-focused test; do not add tests that merely call private helpers without asserting externally meaningful behavior unless the branch is otherwise unreachable.
- Keep malformed-input tests asserting error type, message, and source position where applicable.
- Keep binary-format cases table-driven and grouped with their token family.
- Preserve fuzz targets and add minimized regression cases to the package's existing test file.
- Run the complete suite, race detector, fuzz targets, and vet after each implementation batch.
- Report measured percentages only from actual coverage profiles. A passing CI run is required before declaring a coverage milestone complete.

## Next audit sequence

1. Restore a usable CI runner and collect fresh lexer/parser coverage profiles.
2. Use the profiles to identify remaining uncovered statements in `lexer` and `parser`.
3. Prioritize missing grammar productions and malformed syntax paths over runtime/operator work.
4. Add related cases to `lexer/lexer_test.go` or `parser/parser_test.go`; only split files when a package's test file becomes materially difficult to navigate.
5. Re-run all quality gates and update this audit with the measured results and commit SHA.

Latest lexer numeric grammar commit: `784c3e24d55c5e6079e9f7e7a4e9017920f57748`; exhaustive name-escape byte corpus: `8cfc18be51d9406e8eb592099adab68b3d67f921`. Latest parser delimiter-matrix commit: `60dc9dbfa1f0179b035f0b78007b976e49e7048c`. GitHub workflow-run lookups returned no push run for these commits at the time of the audit; the new tests have therefore not yet been independently confirmed by CI.


Lexer binary fixed-point follow-up: `TestLexFixedPointRepresentationCodesExhaustive` now exercises every assigned representation byte in the four-byte and two-byte fixed-point families, in both big-endian and little-endian forms (96 representation codes), checking integer-vs-real token kinds and exact scaled values.


## 2026-12-17 — Homogeneous number-array representation audit

- Added one table-driven Lexer test covering all 100 assigned representation bytes in PLRM Table 3.13: 32-bit and 16-bit fixed point, IEEE real, native real, big-endian and little-endian forms.
- The test encodes the two-byte element count using the byte order selected by the representation byte and checks decoded element kind/value, original token bytes, and EOF.
- Tests remain centralized in `lexer/lexer_test.go`; no test files were added.
- Commits: `d4751f1`, `48dbfa8`, `738919b`.
- Latest observed Go CI run for this batch (Run 842, commit `d4751f1`) failed before any job step: runner_id=0 and steps=[]. This is not evidence of a Go test failure or success. The new test has not yet been executed by CI; coverage remains unmeasured.


## 2026-12-17 — Test inventory refresh

- Re-counted the current `main` test files directly: `lexer/lexer_test.go` contains 144 `Test`/`Fuzz` functions and `parser/parser_test.go` contains 98. The inventory table above now reflects the files rather than the prior stale counts.
- Test files remain grouped by package. No test files were split or added in this inventory refresh.
- Latest inspected push workflows remain blocked before execution: Go CI Run `50019711903` and Runner Diagnostic Run `50019712096` expose `steps=null` on their jobs. No test, race, fuzz, vet, or coverage command was confirmed as executed.
- Lexer and Parser statement coverage remains unmeasured; the 100% target is not yet verified.

## 2026-12-17 — Latest main audit (commit e03c477)

- Rechecked the live `main` tree and confirmed test consolidation remains intact: `lexer/lexer_test.go` and `parser/parser_test.go` are the only package test files. Current inventory is 148 Lexer test/fuzz functions and 99 Parser test/fuzz functions; counts are not coverage measurements.
- The latest Go CI run is 870 (run ID `50022284370`) and the runner diagnostic is 158 (run ID `50022284373`). Both failed before job steps were created; both diagnostic jobs expose `steps=null` and `logs_url=null`. This is consistent with runner provisioning/availability failure, not evidence of a Go source failure.
- CI already has explicit lexer/parser coverage collection, artifacts, race, fuzz, and vet steps. Since no runner reached any step, changing test commands cannot produce trustworthy coverage until GitHub Actions starts a runner.
- No Lexer/Parser coverage percentage is available. Do not infer zero coverage, passing tests, or a 100% milestone from the failed workflow status.
- Next engineering action remains to obtain an actual Go execution environment, run `go test ./...`, collect independent package profiles, inspect `go tool cover -func`, then add only behavior-focused cases for measured uncovered parser/lexer paths. Keep all related tests in the two existing package test files.


## 2026-12-17 — 修复 BOS 顶层节点数回归断言

- 审查 `parser/parser_test.go` 中的 `TestParseBinaryObjectSequenceHandlesMutualAndSharedArrayReferences`，发现断言期望 `len(root.Children) == 6`，但输入元数据 `TopLevelCount == 4`，而 Parser 只应将前四条记录作为顶层数组元素；原断言与 BOS 头部定义矛盾，必然失败。
- 将断言改为与 `seq.TopLevelCount` 对照，并在失败信息中输出实际/预期值。没有修改 Parser 实现逻辑。
- 另外检查了其他 BOS 顶层节点数断言和数组引用重叠用例；暂未发现同类计数不一致。此为静态审查，不能替代实际执行。
- 修复提交：`2802d041bc8de2bc8c0311185215388b003de043`。
- 当前测试函数数：Lexer 149，Parser 100。测试数量不等于覆盖率。
- 本次提交对应 Go CI Run `50025123175` 和 Runner Diagnostic Run `50025123190` 均失败；三个 Job 的 `steps` 与 `logs_url` 仍为 null，未启动测试步骤。完整 `go test ./...` 和覆盖率报告仍未取得。


## 2026-12-17 — Comment terminator and parser inventory re-audit

- Rechecked PLRM third edition §3.2 against `skipSpaceAndComments` and the focused comment tests: comments terminate at newline or form feed. The existing lexer implementation and tests agree with the specification; no source change was warranted.
- Rechecked literal-string line-ending normalization and escaped CR/LF continuation against §3.2. Existing implementation normalizes CR, LF, and CRLF to one LF and removes escaped line continuations; focused tests already cover all three line-ending forms.
- Recounted the current centralized test files: Lexer 149 Test/Fuzz functions; Parser 100. Updated the inventory table above. Counts are not statement/branch coverage percentages.
- Latest inspected runs for main `c2a46e9d0abb32bc2df7e2ea45f3aa022b4f47b6`: Go CI Run `50025198451` / Job `154208482365`; Runner Diagnostic Run `50025198445` / Jobs `154208482125` and `154208482562`. All failed with `steps=null` and `logs_url=null`; no Go test command was observed.
- Full test execution and Lexer/Parser coverage profiles remain unavailable. Do not report a coverage percentage or passing result without an actual run.


## 2026-12-17 — Latest runner retry audit

- Rechecked `main`: HEAD remains `87b5014e940b799aa5713abf4ca3c2aaf4eeac96` (`docs: refresh parser coverage audit and lexical spec checks`). The two latest workflow runs for that commit were retried: Go CI Run `50025529032` and Runner Diagnostic Run `50025529189`.
- Both retries completed with failure, but the Go CI job and both diagnostic jobs report `runner_id=0` and zero steps. No checkout, Go test, race, fuzz, vet, or coverage command ran. This remains a runner allocation/provisioning blocker; it is not a source-test result.
- Current consolidated inventory: Lexer `lexer/lexer_test.go` has 149 Test/Fuzz functions; Parser `parser/parser_test.go` has 100. No additional test files are introduced. Function counts are not coverage percentages.
- The CI workflow already contains separate Lexer and Parser coverage collection and uploads `parser-coverage-reports`; changing coverage commands without an executing runner would not yield evidence. Keep coverage status **unmeasured** until actual profiles are produced.
- Static re-audit of binary token dispatch, BOS object-record boundaries, payload type validation, array-reference bounds, Parser execution attributes, cycle handling, and nesting limits did not identify a new defect with sufficient evidence to justify changing production behavior.
- Next step: obtain a runner that executes the existing workflow; then inspect both package profiles and close uncovered language-front-end statements with behavior-focused tests in the existing package test files.


## 2026-12-17 — Post-audit commit CI inspection

- The documentation-only commit `d0742a29920619648198f584a5acd98592998595` triggered Go CI Run `50026174692` and Runner Diagnostic Run `50026174694`.
- Go CI job `154211866314` and diagnostic jobs `154211866766` / `154211867243` all completed as failures with `steps=null`; the API exposes no executed step list. No coverage artifact can be expected from this attempt.
- Reviewed both workflow definitions. The Go CI is configured for `ubuntu-24.04`, Go `1.22.x` (matching `go.mod`'s Go 1.22 directive), package-specific coverage, race, fuzz, and vet. The diagnostic independently requests Ubuntu 24.04 and Windows latest. No workflow configuration mismatch was identified that explains the jobs failing before step creation.
- Rechecked Parser and Lexer entry paths and current consolidated test files. No additional production change was justified by static evidence. The required next signal is a job that actually starts a runner; until then all test and statement-coverage claims remain unverified.


## 2026-12-17 — Latest main run and artifact audit

- Verified current `main` HEAD is `f9a89f56453180d55f87ecc08288124f942935cd`.
- Go CI Run `50026321050` and Runner Diagnostic Run `50026321126` both completed with failure. Their three jobs expose `steps=null`; the Go CI job has no logs URL, and the workflow run exposes no artifacts.
- Confirmed the active Go CI workflow still targets Ubuntu 24.04 with Go 1.22.x, matching `go.mod`, and already requests package-specific coverage, race, fuzz, and vet. No workflow YAML defect was found that explains failure before job steps.
- Re-audited Lexer binary token dispatch and BOS object-record parsing, including fixed-point and homogeneous-array representation families. No additional production change was justified by static evidence.
- Test inventory remains Lexer 149 and Parser 100 Test/Fuzz functions in the two consolidated package test files. These counts are not execution or coverage evidence.
- `go test`, race, fuzz, vet, and both package coverage profiles remain unverified. Do not claim a pass or a 100% coverage milestone until an actual runner produces results.


## 2026-12-17 — main 最新提交与 Runner 执行证据复核

- 当前检查到的 main HEAD：`a47354155439d592abbdde33f444d92a5c1e2c17`（`docs: record PostScript comment rule correction`）。测试组织仍为每模块一个集中测试文件：`lexer/lexer_test.go` 与 `parser/parser_test.go`；本轮没有拆分测试文件。
- 该提交触发 Go CI Run `50027369494`（Run 898）和 Runner Diagnostic Run `50027369487`（Run 186）。Go CI Job `154215967469`、Ubuntu Diagnostic Job `154215967354`、Windows Diagnostic Job `154215967799` 均以 failure 结束，Jobs API 的 `steps=null`；下载 Job 日志返回 BlobNotFound。没有 checkout、Go 测试或 coverage 命令执行证据。
- 因 Runner 未启动，本轮不能生成或读取 `lexer.cover` / `parser.cover`。Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收；不把 workflow failure 误报为源码测试失败，也不把测试函数数当作覆盖率。
- 再次静态核对 `lexer/lexer.go`、`lexer/binary.go`、`parser/parser.go` 与现有回归测试：本轮未发现有充分规范依据且可在未运行条件下安全修改的解析缺陷。没有为了制造提交而添加重复测试或改动解析器行为。
- 下一步优先恢复可执行 Runner / 可访问仓库的 Go 环境；执行 `gofmt`、`go test ./...`、Lexer/Parser 独立 `-coverprofile`、`go tool cover -func`，再按实际未覆盖语句定点补齐，并继续把相关测试放在原有两个测试文件中。


## 2026-12-17 — Failed workflow retry result

- 对上一轮失败的 Go CI Run `50027369494` 和 Runner Diagnostic Run `50027369487` 发起了 GitHub Actions failed-job retry（attempt 2）。Go CI attempt 2 再次以 failure 结束，Job `154217500930` 仍为 `steps=null`、`logs_url=null`；Runner Diagnostic attempt 2 也失败。重试没有产生测试执行或覆盖率 artifact。
- 结论不变：Runner/Job provisioning 是当前验证阻塞；源码测试结果和 Lexer/Parser 语句覆盖率仍未测量。不可将重试触发成功误认为测试成功。


## 2026-12-17 — Latest runner retry audit

- Recounted the checked-in test files: `lexer/lexer_test.go` has 149 `Test`/`Fuzz` functions and `parser/parser_test.go` has 100. Tests remain consolidated by package; no per-case files were added.
- Latest Go CI push run: `50027894353`, attempt 2, job `154218818870`, commit `71817a018da531fd978918308834bf81d18d5d29`. The job completed as failure with `runner_id=0` and an empty `steps` array. The Actions API exposes no executed step or Go command output.
- The `Go CI` workflow is enabled. This retry still provides no source-level pass/fail evidence and no coverage artifact. Lexer/Parser statement coverage remains unmeasured; do not infer a percentage from test count.
- No new test files were created. The next code change should be driven by a real `go test -coverprofile` report, not speculative branch tests.


## 2026-12-17 — Cross-platform Runner provisioning recheck

- Verified current `main` HEAD remains `7c04dc890c88b8a2bc21f73e9836af26512d0a19`. The only package test files remain `lexer/lexer_test.go` (149 Test/Fuzz functions) and `parser/parser_test.go` (100 Test/Fuzz functions).
- Latest Go CI Run `50028899394` / Job `154221207439` failed with `runner_id=0` and `steps=[]`. The separate Runner Diagnostic Run `50028899401` also failed before steps on both `ubuntu-24.04` (Job `154221208022`) and `windows-latest` (Job `154221207443`); both report `runner_id=0` and empty steps.
- Retried the previous Go CI failed jobs (Run `50028889274`, attempt 2). The retry again ended before runner allocation (Job `154221765295`, `runner_id=0`, `steps=[]`). This confirms the blocker is not specific to the Go test job's Ubuntu image; the independent Windows smoke test is affected too.
- Attempted a local shallow clone of `main` to run Go tests, but the execution environment could not resolve `github.com`; the clone failed before any Go command ran.
- Rechecked Parser's direct composite error cases and BOS materialization tests. Existing grouped tests already exercise invalid node kinds/closers/openers, invalid payload shapes, all unsupported BOS type codes, recursion and range checks. No source behavior change is justified without executable tests or a measured coverage profile.
- No production source or test file was changed. Coverage remains **unmeasured**; no claim is made that tests pass or that 100% has been reached. Next action remains restoring an executable runner or network-accessible Go workspace, then collecting independent package profiles before adding targeted tests.


## 2026-12-17 — Nil binary scanner entry-point regression

- Added `TestBinaryScannerNilReceiversReturnLexicalErrors` to the existing `lexer/lexer_test.go`; no new test file was created.
- The test directly exercises the defensive nil-receiver branches in `(*Lexer).scanBinary` and `(*Lexer).scanBinaryObjectSequence`, asserting both the `*LexError` type and exact message/source position.
- Commit: `7dd716d3ede47201c2de0e8bad548bae8244447c`. The consolidated Lexer test inventory is now 150 Test/Fuzz functions; this count is not a coverage percentage.
- The commit's Go CI Run `50029491677` and both independent Runner Diagnostic jobs in Run `50029491586` failed before runner allocation (`runner_id=0`, `steps=[]`). The new regression test has not been executed by CI. Lexer/Parser statement coverage remains unmeasured.

## 2026-12-17 — Latest main audit (commit a152b61)

- Re-read the current `main` source and package tests after the latest parser token-kind regression commit. The consolidated test inventory is Lexer 152 Test/Fuzz functions in `lexer/lexer_test.go` and Parser 101 in `parser/parser_test.go`; tests remain grouped by module and no test files were added.
- The latest Go CI run is `50030550806` (attempt 2), job `154228217750`. It concluded with failure before runner allocation: `runner_id=0`, `steps=[]`. This provides no evidence that checkout, Go tests, race, fuzz, vet, or coverage collection executed.
- A local shallow clone was also attempted, but this environment could not resolve `github.com`; no local Go command could run. Therefore lexer/parser statement coverage remains **unmeasured** and no pass/fail claim is made about the current source.
- Static review confirms the recent parser tests now cover unknown token kinds and retain the existing malformed-payload, binary-reference, recursion-path, and depth-boundary suites. Without an executable coverage profile, adding speculative tests would not identify the remaining uncovered statements. Next action is to restore an executing runner or Go workspace, collect independent package coverage profiles, and target only measured gaps.

## 2026-12-17 — Runner retry follow-up

- Retried Go CI run `50032985460` (attempt 2); it again completed as `failure` before any job steps were exposed (`steps=null`). No coverage artifacts were produced. The job log endpoint returned no stored log, so the precise infrastructure error is unavailable.
- The independent Runner Diagnostic run `50032985348` also failed for both `ubuntu-latest`-class Ubuntu and `windows-latest` jobs. This corroborates an Actions runner provisioning/availability blocker across operating systems, rather than a parser test failure.
- No source or test behavior is changed based on an unverified infrastructure symptom. The existing module-local test layout remains unchanged. Parser and lexer coverage percentages remain unmeasured until a runner executes the coverage steps.


## 2026-12-17 — Latest main runner allocation audit (commit bb6b08a)

- Verified current `main` HEAD: `bb6b08a397b91e4ea4270a5ce3c6e580a69a6ff6`. The only package test files remain `lexer/lexer_test.go` (152 Test/Fuzz functions) and `parser/parser_test.go` (101 Test/Fuzz functions); same-module tests remain consolidated.
- Latest Go CI Run `50033231261` (attempt 2) failed before job execution. Job `154236770843` reports an empty step list and no runner allocation. The independent Runner Diagnostic Run `50033231513` also failed before execution on Ubuntu Job `154236407740` and Windows Job `154236409821`; both report `runner_id=0` and `steps=[]`.
- The workflow definitions already contain full tests, independent Lexer/Parser coverage collection, race, fuzz, and vet. The current evidence points to runner allocation/provisioning, not a failing Go test. No test command ran and no coverage artifact was produced.
- Lexer/Parser statement coverage remains **unmeasured**; 100% is not yet achieved or verified. Do not add speculative tests or claim success without executable coverage profiles. Next source batch must be driven by the first valid `go test -coverprofile` output, while preserving the existing two test files.

## 2026-12-17 — BOS reference-graph regression follow-up

- Added `TestParseBinaryObjectSequenceReferenceGraphTraversal` to the existing `parser/parser_test.go`.
- The multi-node-cycle subtest verifies that a two-array cycle is rejected when its closing node exceeds `maxDepth`, and is materialized as a finite leaf at the exact allowed depth.
- The shared-reference subtest verifies that two sibling arrays can independently expand the same subsidiary object range; traversal-path cleanup must not mistake the second sibling for a recursive cycle.
- The Parser Test/Fuzz inventory is now 103 functions. This is an inventory count, not a coverage percentage.
- Commits: `7961f0d21cc56e7a7b4fdfc5861f9c2f13f83e2b` (tests), `8dc80e1586f2db08361f99dd4d2b1eea29e0e9a7` (inventory).
- The latest Go CI Run `50035335448` and Runner Diagnostic Run `50035337254` failed before job steps were created. Their Jobs API records expose `steps=null` and `logs_url=null`; no Go command or coverage artifact is evidenced. The new regression tests are therefore not yet runtime-verified.
- A further static comparison against PLRM §3.14.2 confirms the BOS header's four number-representation variants and the executable-array nature of the sequence; no additional parser behavior change was justified by this review. Lexer/Parser statement coverage remains unmeasured.

## 2026-12-17 — Parser token snapshot isolation

- `Parser` previously copied only the outer `[]lexer.Token`. Mutable payloads such as `*lexer.BinaryObjectSequence` (including its `Objects` slice) and homogeneous-number `[]any` remained aliased to caller-owned memory, contradicting the parser's immutable-snapshot assumption.
- `NewWithMaxDepth` now clones known mutable token payloads recursively. Binary object record values, homogeneous arrays, and byte slices are detached; immutable scalar values remain shared safely.
- Added `TestNewDetachesMutableTokenPayloads` to the existing parser test file. It mutates the original token slice, BOS records, and homogeneous array after construction and verifies parsing uses the captured values.
- Parser Test/Fuzz inventory: 104 functions. This is not a coverage percentage.
- Commits: `a6aef4028cfa6c726cf16d7e92f0e8b0103cf587` (implementation), `b7ac267b70148f4d439bbcc558bc93878c51f404` (regression test).
- Runtime validation remains blocked by GitHub Actions jobs failing before step creation; the regression test is not yet reported as passing.

## 2026-12-17 — Byte-slice snapshot boundary

- Corrected `cloneTokenValue` so cloning a non-nil empty `[]byte` preserves its non-nil empty state instead of collapsing it to nil. Nil byte slices remain nil, and non-empty slices are detached.
- Added `TestCloneTokenValueByteSlicesDetachesBytesAndPreservesNilness` to the existing `parser/parser_test.go`. It checks direct and nested byte-slice cloning, mutation isolation, empty/nil distinction, and a typed-nil binary sequence. No new test file was created.
- Parser Test/Fuzz inventory: 105 functions. This is an inventory count, not a coverage percentage.
- Commits: `1f90919042f2366ee9db01d91c253dfcd01d5513` (implementation), `e5774c65b9e17b249148ed815c50eeb67d218194` (regression test).
- Validation remains blocked: Go CI Run `50035933512` and Runner Diagnostic Run `50035933421` both failed before job steps were created. Their Jobs API records expose `steps=null` and `logs_url=null`; no Go test, race, fuzz, vet, or coverage command is evidenced. Lexer/Parser statement coverage remains unmeasured, and 100% is not claimed.

- Follow-up validation for the byte-slice regression: Go CI Run `50036196846` and Runner Diagnostic Run `50036196883` also failed before job steps were created. The Go job and both diagnostic jobs report `steps=null` and `logs_url=null`; this retry still provides no evidence that any Go command executed.

## 2026-12-17 — Homogeneous payload nilness boundary

- Static review found the same nil-versus-empty normalization issue in `cloneTokenValue` for `[]any`: `make([]any, 0)` converted a nil homogeneous payload into a non-nil empty slice. The clone now preserves nilness while continuing to detach non-nil arrays.
- Extended the existing `TestCloneTokenValueByteSlicesDetachesBytesAndPreservesNilness` regression test to assert both nil and non-nil empty `[]any` behavior. The test remains in `parser/parser_test.go`; no additional test file or test function was added.
- Commits: `3390f5cc30477b9b687d6f3fd9e7a42dfa7c101c` (implementation), `5a3352fae91ffab6f7f6f5e10f9345e9621565ac` (test).
- Runtime validation is still unavailable because the latest workflow attempts fail before runner steps are created. Coverage remains unmeasured; this change is not represented as a passing test or a measured coverage gain.
- CI follow-up for this change: Go CI Run `50036406124` and Runner Diagnostic Run `50036406066` both failed before job steps were created. The Go test job and Ubuntu/Windows smoke jobs expose `steps=null` and `logs_url=null`; no test or coverage command is evidenced.

## 2026-12-17 — Cyclic token-payload snapshot graphs

- Defensive cloning previously recursed without tracking object identity. A caller-supplied self-referential []any or a BinaryObjectSequence whose object payload points back to the sequence could recurse indefinitely during New/NewWithMaxDepth.
- Added identity-aware cloning for []any and *BinaryObjectSequence, preserving cycles while still detaching the cloned graph from caller-owned mutable storage.
- The cycle-safe implementation was reviewed against the full BinaryObjectSequence definition; the clone copies the complete struct before replacing its Objects slice, preserving TokenType, Tag, Executable, TotalSize, and future metadata fields.
- Added TestCloneTokenValuePreservesCyclicPayloadGraphs to the existing parser/parser_test.go, covering cyclic slices, sequence self-references, and metadata retention. No new test file was added.
- Commits: ae6a5c7 (cycle-safe clone), 1763b0f (cycle regression), da04b80 (preserve sequence metadata), 74b1e0a (metadata assertion).
- Tests have been added but not yet executed in a Go runtime. Coverage remains unmeasured.
- CI follow-up for this batch: Go CI Run `50036630596` and Runner Diagnostic Run `50036630788` both failed before job steps were created. The test job and Ubuntu/Windows smoke jobs report `steps=null` and `logs_url=null`; no Go test command executed, so the new regression cases remain unverified.

## 2026-12-17 — Overlapping slice-view snapshot identity

- A further review found that using only a slice's backing-array start pointer as the cycle-detection key conflates distinct views that begin at the same element but have different lengths/capacities. For example, `backing[:1]` and `backing[:3]` could incorrectly reuse the first clone and silently truncate the second view.
- Snapshot identity now includes backing pointer, length, and capacity. This retains cycle detection for the exact same slice view while distinguishing overlapping views with different descriptors.
- Added `TestCloneTokenValueDistinguishesOverlappingSliceViews` to the existing `parser/parser_test.go`; it verifies both view lengths and mutation isolation. No new test file was added.
- Commits: `f3c2089` (identity-key fix), `9da48ec` (regression test).
- Tests have not yet been executed in a Go runtime. Coverage remains unmeasured.
- CI follow-up: Go CI Run `50036808646` and Runner Diagnostic Run `50036808689` failed before any job steps were created. The Go test job and both runner smoke jobs report `steps=null` and `logs_url=null`; these results do not validate the newly added test.

## 2026-12-17 — Full-capacity slice snapshot isolation

- Review found that cloning only `len([]any)` left the original backing array reachable through the cloned slice's remaining capacity. A caller could reslice the snapshot up to `cap` and observe later mutations to the original payload.
- The clone now preserves the original slice capacity and recursively detaches every element in the full resliceable range. Identity registration still occurs before traversing elements, so self-referential slices remain finite.
- Added `TestCloneTokenValuePreservesAndDetachesSliceCapacity` to the existing parser test file. It checks len/cap preservation and mutation isolation after reslicing.
- Commits: `d7c408b` (implementation), `4e24f2a` (regression test).
- Tests have not yet been executed in a Go runtime; coverage remains unmeasured.
- CI follow-up for the full-capacity snapshot change: Go CI Run `50036972977` and Runner Diagnostic Run `50036972893` failed before any job steps were created. Go test and both OS smoke jobs have `steps=null` and `logs_url=null`; no formatting, test, coverage, race, fuzz, or vet step ran.
- Workflow configuration review: `.github/workflows/ci.yml` already runs `gofmt`, `go test ./...`, separate lexer/parser coverage profiles, race detection, parser/lexer fuzz targets, and `go vet`. The diagnostic workflow independently requests Ubuntu and Windows hosted runners. Because both OS smoke jobs and the Go job fail before steps, there is no evidence of a Go-code or individual test failure; the runner startup blocker remains unresolved.

## 2026-12-17 — Capacity isolation for every mutable slice payload

- Follow-up review extended the same reslicing threat to the other mutable containers accepted by token snapshots: `[]byte` and `BinaryObjectSequence.Objects`. Their clones previously truncated capacity to length, allowing callers to reslice into original backing storage.
- Byte slices now retain capacity and copy the full resliceable range. Binary object sequences now preserve nil `Objects` and clone the full capacity range, recursively detaching each object payload while preserving sequence metadata and cycles.
- Added `TestCloneTokenValuePreservesByteAndBinaryObjectCapacity` to the existing parser test file. It checks byte reslicing, object-record reslicing, and nil-slice preservation.
- Commits: `b4abfef` (implementation), `aab1c39` (regression test).
- Tests have not yet been executed in a Go runtime; statement coverage remains unmeasured.

## 2026-12-17 — Binary object payload and reference rejection matrix

- Audited `binaryObjectNode` validation against all supported binary object kinds. Added a table-driven regression test for malformed null, integer, real, name, immediately-evaluated-name, boolean, string, array-reference, mark, and unsupported object payloads.
- Added a separate reference-range matrix for negative offsets, negative lengths, offsets beyond the object list, and ranges extending beyond the object list.
- Both tests are in `parser/parser_test.go`; no new test file was introduced.
- Commit: `4bc89b5`.
- The test suite has not been executed in a Go runtime; coverage remains unmeasured.
- CI result for commit `4bc89b5`: Go CI Run `50037447381` and Runner Diagnostic Run `50037447507` both failed before step initialization. The test job and both Ubuntu/Windows smoke jobs expose `steps=null` and `logs_url=null`; the new malformed-payload tests therefore remain unexecuted, and no coverage percentage is available.

## 2026-12-17 — Remove unreachable BOS count guard

- Decoder control-flow audit found a redundant `topCount < 0` check after `topCount <= 0` had already returned. Removed the unreachable half of the later bounds condition; the independent negative-count regression test remains in `lexer/lexer_test.go`.
- Commit: `f84a5dd`.
- This is a control-flow cleanup, not a claim of increased measured coverage. Go tests and coverage have not been executed in this environment.
- CI follow-up: Go CI Run `50037671829` and Runner Diagnostic Run `50037671714` both failed before step initialization. Their jobs report `steps=null` and `logs_url=null`; no test or coverage result is available.

## 2026-12-17 — Reject malformed encoded-name token payloads

- Parser atom dispatch previously accepted `lexer.EncodedName` with any payload type and silently treated non-`EncodedSystemName` values as non-executable. The lexer contract emits `EncodedSystemName` when a system-name reference remains unresolved; a malformed payload must be a syntax error, not a silently reinterpreted name.
- Added explicit payload validation in `parseObject` and `TestParseRejectsMalformedEncodedNamePayload` for nil, string, integer, and wrong-pointer payloads. Existing valid encoded-name tests continue to cover literal/executable attributes.
- Changes are confined to `parser/parser.go` and the existing `parser/parser_test.go`.
- Commits: `0829393` (fix), `1cd66d2` (tests).
- Tests have not been executed in a Go runtime; coverage remains unmeasured.
- CI follow-up for `1cd66d2`: Go CI Run `50037850765` and Runner Diagnostic Run `50037850885` failed before step initialization. The test job and both runner smoke-test jobs report `steps=null` and `logs_url=null`; no Go test or coverage result was produced.

## 2026-12-17 — Validate all atomic token payload contracts

- Extended the encoded-name audit to every atomic token kind. Previously the Parser trusted the token kind but passed arbitrary or nil payloads through for integers, reals, names, strings, booleans, null, and mark tokens. Such malformed externally supplied token streams could produce structurally valid AST atoms whose Kind and Value disagree.
- Added `validateAtomPayload` and invoke it before accepting an atom. Enforced lexer representations: `int64`, `float64`, `string`, `bool`, `EncodedSystemName`, and nil for Null/Mark.
- Added grouped malformed and valid payload matrices to the existing `parser/parser_test.go`; no test file was added.
- Commits: `c673dc9` (validation), `b7dc2a8` (tests).
- Runtime tests and coverage have not yet been executed; coverage remains unmeasured.
- CI follow-up for `b7dc2a8`: Go CI Run `50038072584` and Runner Diagnostic Run `50038072559` failed before step initialization. The Go test job and both Ubuntu/Windows smoke-test jobs expose `steps=null` and `logs_url=null`; no Go test or coverage command is evidenced.

## 2026-12-17 — Main-branch continuation audit (HEAD d735f39)

- Re-read the live `main` tree and verified the test layout remains consolidated: `lexer/lexer_test.go` and `parser/parser_test.go` are the only package test files. Current inventory: Lexer 171 Test/Fuzz functions; Parser 115 Test/Fuzz functions. These counts are not coverage measurements.
- The latest commit is `d735f39a9cbba0bfdaf0d79f801a7975f0ea6f03` (`test(lexer): correct ASCII85 boundary offsets`). Recent changes continue to concentrate lexical grammar/binary boundary tests in the existing lexer test file.
- Latest push Go CI Run `50040272493` (Job `154260337957`) and Runner Diagnostic Run `50040272695` (Jobs `154260338810`, `154260339329`) all failed before any runner was assigned: `runner_id=0`, empty `steps`, and no Go command execution. This is not evidence of a source or test failure, and it does not validate the recent tests.
- The parser implementation and parser regression matrix were statically re-audited. The current CI configuration already contains `go test ./...`, separate Lexer/Parser coverage profiles, race detection, fuzzing, and `go vet`; changing test code or workflow commands cannot yield trustworthy coverage while hosted runners never start.
- No statement-coverage percentage is reported. The 100% target remains open. Next required step is a real Go execution: run the complete suite, generate `lexer.cover` and `parser.cover`, inspect `go tool cover -func`, then add behavior-focused cases only for measured uncovered paths. Keep tests grouped in the two existing package files.

## 2026-12-17 — CI retry attempt

- Re-ran the failed Go CI jobs for Run `50040272493` using GitHub's failed-job retry operation. GitHub accepted the retry; attempt 2 was observed in `queued` state at 2026-12-17T11:24:35Z. This is a queued retry, not a test result. Coverage remains unmeasured until the job actually starts and uploads its coverage artifact.

## 2026-12-17 — Follow-up after retry attempt 2

- Rechecked the retry of Go CI Run `50040272493`: attempt 2 completed with failure. Its job `154265093450` exposes an empty step list; fetching the job log returned GitHub's `BlobNotFound` response. No checkout, setup-go, test, coverage, race, fuzz, or vet step is evidenced.
- The latest push also triggered Go CI Run `50041677286` and Runner Diagnostic Run `50041677197`; both completed with failure before usable job-step evidence was produced. This continues to indicate an Actions runner/startup or log-availability problem, not a demonstrated Go source failure.
- No Go test suite or coverage profile was produced. The 100% Lexer/Parser statement-coverage objective remains unverified. Do not add speculative tests or alter parser behavior until execution evidence is available.
- Test organization remains limited to the existing `lexer/lexer_test.go` and `parser/parser_test.go`; no additional test files were introduced.

## 2026-12-17 — Latest runner failure and retry

- Inspected the newest runs for HEAD `c277fec8181d0d1aba9fbe72da094a2546bc0590`: Go CI Run `50041760979` and Runner Diagnostic Run `50041761016` both completed with failure.
- The Go test job `154265451867` and Ubuntu/Windows smoke jobs `154265451573` / `154265452097` all expose empty step lists. All three job-log requests return `BlobNotFound`; no runner execution or Go command is evidenced.
- Because even the independent Ubuntu and Windows smoke jobs fail before their first step, the available evidence points to GitHub Actions runner provisioning/log infrastructure rather than a demonstrated lexer/parser regression. The exact platform-side cause is not exposed by the available job metadata.
- Requested a failed-job retry for Go CI Run `50041760979`; GitHub accepted the request. This is only a retry request, not a successful run.
- Coverage remains unmeasured. No source/test changes were made without executable feedback; the two-module test-file organization is unchanged.

## 2026-12-17 — Test inventory correction

- Recounted declarations directly from the current `main` test sources: `lexer/lexer_test.go` contains 171 Test/Fuzz functions and `parser/parser_test.go` contains 115.
- Corrected the inventory table above, which had fallen behind subsequent test additions (152/105).
- These are declaration counts only; they do not measure executed tests, statement coverage, branch coverage, or pass status. No new test files were added.

## 2026-12-17 — Latest main CI startup audit

- Checked Go CI Run `50042024223` and Runner Diagnostic Run `50042024277`, both triggered by HEAD `99b86b835cc1ac5232024802bdcffe75462cc265`. Both completed with failure.
- The Go test job `154266369307` and both independent smoke jobs (`154266370177` Ubuntu, `154266370836` Windows) expose empty step arrays. Fetching job logs again returned GitHub `BlobNotFound`. No runner step or command execution is evidenced.
- The CI workflow was reviewed directly: it already includes gofmt, `go test ./...`, separate Lexer and Parser coverage profiles, artifact upload, race detection, three fuzz targets, and `go vet ./...`. The diagnostic workflow independently checks Ubuntu and Windows runner startup. The failure occurs before any of those steps, so editing test commands would not address the observed blocker.
- No workflow-dispatch action is available through the connected GitHub tools in this session. Coverage artifacts remain unavailable; statement coverage is unmeasured, not zero.
- No production or test source was changed in this audit. Test organization remains one consolidated test file per package; the corrected declaration inventory remains Lexer 171 / Parser 115.
- Next action: restore an executing GitHub Actions runner or run the repository in an independently available Go environment, then collect and inspect the two coverage profiles before adding more tests.

## 2026-12-17 — Retry result for latest runner failures

- Retried the failed jobs for Go CI Run `50042134660` and Runner Diagnostic Run `50042134417` (commit `734aac5cacc85eed5d797a1598ac133f839abc8c`). GitHub accepted both retry requests.
- The Go CI retry created Job `154267011741`, which again completed as failure with an empty step list and no coverage artifacts. Both Ubuntu and Windows diagnostic retry jobs also completed as failure before exposing any steps.
- This confirms the retry did not reach checkout or the repository's test commands. It does not establish a source-code test failure or success. No coverage percentage can be reported.
- No source/test change is justified by this runner-only failure. Keep the 171/115 centralized test inventory and prioritize obtaining an actual Go execution before further speculative test additions.
