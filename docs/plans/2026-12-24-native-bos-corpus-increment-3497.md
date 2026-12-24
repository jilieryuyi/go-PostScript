# Increment 3497 — Native BOS corpus discovery and reproducible fallback

日期：2026-12-24  
分支：main  
目标：继续关闭 PLRM §3.14.2 BOS 真实语料证据缺口，同时严格区分真实外部文档、独立实现生成的互操作参考向量和人工构造边界 fixture。

## 已完成的来源检索

1. **PLRM Third Edition §3.14.2**：确认 BOS 是完整的单一二进制 token，内部包含 top-level object records、subsidiary arrays 和 string data。PLRM 将 binary encodings 描述为面向机器生成；规范 PDF 可作为 normative reference，但不是可直接当作真实 BOS 文档语料的文件。
   - https://pdfa.org/norm-refs/PLRM.pdf#page=177
   - https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=178
2. **Ghostscript**：公开源码 `psi/zbseq.c` 包含 BOS encoder / `writeobject` 相关实现；这是独立实现证据，不是外部 BOS 文档文件。
   - https://fossies.org/linux/misc/ghostpdl-10.08.1rc1.tar.xz/ghostpdl-10.08.1rc1/psi/zbseq.c
3. **PSCatLabs/pscat**：`tests/binobj.rs` 有由独立 Rust PostScript 实现生成的 BOS byte-vector / round-trip tests，包含 known integer、nested arrays、四种 format、writeobject file output。它可作为独立互操作参考向量来源，但这些 bytes 是测试运行时生成的，不是已发布的真实用户文档。
   - https://github.com/PSCatLabs/pscat/blob/cea3fdc0f357480aefc929c267d68c99aa380f58/tests/binobj.rs
   - `Cargo.toml` 声明代码许可为 MIT OR Apache-2.0；如提取测试向量，仍需单独记录向量生成方式、上游版本和许可来源。
4. **AndyCappDev/stet**：`unit_tests/file_tests.ps` 覆盖 setobjectformat / writeobject 操作符，但检索到的该文件是文本操作符测试，不是已发布 BOS 二进制文档。
5. 本仓库现有 `lcd_binary.ps` 是 Binary Token Encoding（0x92 system-name），不是 BOS；现有 BOS test fixtures 是人工构造。二者均不得统计为真实外部 BOS 文档。

## 当前结论

- **真实外部 BOS 文档：0 个**。本轮检索未找到同时具备可复现原始文件字节、外部作者/来源和可再分发许可的真实 PS/EPS BOS 文档。
- PLRM、Ghostscript encoder 源码和 PSCat 独立实现测试可支持规范/互操作交叉验证，但均不能冒充真实文件 corpus。
- 不为凑数将独立实现测试向量标记为真实文档；应单列为 `reference-vector` 类别。
- 当前状态：SOURCE SEARCH COMPLETE / FALLBACK DESIGN IN PROGRESS / VALIDATION PENDING。

## 下一步执行

- [ ] 固定 PSCatLabs/pscat 的精确 commit 和 `tests/binobj.rs` 对应向量，确认测试源码与 package license；仅提取必要的短 byte vector，注明由独立实现生成。
- [ ] 在既有 `lexer/lexer_test.go` 或 `parser/parser_test.go` 增加一条 reference-vector interoperability regression；优先扩展已有 BOS test，不新增测试文件，不复制整段第三方测试代码。
- [ ] 用本项目 Lexer/Parser 对 reference vector 做类型、属性、tag、值、消费长度和错误边界断言；该用例计入 cross-implementation reference evidence，不计入真实外部文件数量。
- [ ] 继续核查是否存在授权可用的外部 BOS document；若无，明确记录限制，不阻塞以规范向量推进编码符合性。
- [ ] 更新 corpus README / requirements inventory / roadmap / status / log，分开统计 real-document 与 reference-vector。
- [ ] 等待用户对代码增量的本地全量 `go test ./... -count=1 -v -timeout 300s` 反馈；不重复执行用户已明确反馈通过的测试，不读取或引用 CI 结果。

## 验收标准

- 真实 BOS 文件计数只有在原始文件字节、来源和许可都核验后才能从 0 增加。
- 独立实现向量有固定上游 commit、生成程序、期望 bytes、许可来源和本项目解析断言。
- 测试追加到现有 Lexer/Parser 测试文件。
- 不宣称 100% 解析覆盖率；本增量仅关闭可复现的互操作参考证据。


## 2026-12-24 progress update

- [x] Source search across PLRM, Ghostscript, PSCatLabs/pscat and stet completed; no qualifying redistributable real-world BOS document found.
- [x] Fixed independent PSCatLabs/pscat source to commit `cea3fdc0f357480aefc929c267d68c99aa380f58`; verified `bytes_for_a_known_object` expected vector and Cargo.toml code license (MIT OR Apache-2.0).
- [x] Added the 12-byte reference vector to the existing `parser/parser_test.go` test `TestParseBinaryObjectSequencePreservesTagMetadata`; no new test file and no copied third-party test code.
- [x] Documented source, pin, vector and category distinction in `testdata/postscript/README.md`.
- [ ] Wait for user-reported local full Go test result after this new Parser regression; earlier passing feedback predates this change.
- [ ] Continue search only if a concrete source can establish original bytes, author/source and redistribution rights; do not overstate external BOS corpus.

**Current progress: 67% (source audit + reference-vector integration implemented; local test validation pending).**
**Real external BOS documents: 0. Reference vectors: 1.**


## 完成记录（2026-12-24）

- [x] 用户反馈 main 最新代码 `go test ./... -count=1 -v -timeout 300s` 全部通过；本增量新增 BOS 参考向量 Parser 回归已通过。
- [x] 独立参考向量来源、上游 commit、12 字节值和 MIT OR Apache-2.0 上游代码许可已固定。
- [x] 真实外部 BOS 文档数量维持 0；未将参考向量冒充真实语料。
- [x] 更新语料 README、需求清单和路线图。
- [x] 继续推进到 Increment 3498：建立机器可读 corpus manifest 与文件身份一致性测试。

**状态：COMPLETED / 100%。**
**真实外部 BOS 文档：0；独立 BOS 参考向量：1。**
