# BOS 外部样例发现与 Parser→Object→VM 交界验证（Increment 3468）

日期：2026-12-24  
分支：main  
规范依据：Adobe PostScript Language Reference, Third Edition, §3.14.2；Ghostscript BOS scanner/encoder implementation（仅作独立实现交叉参考）。

## 结果摘要

- 已根据 PLRM §3.14.2 与 Ghostscript 的公开 scanner/encoder 实现继续追查真实 BOS 文件。当前可核验资料能证明 BOS 的结构定义和成熟解释器实现存在，但本轮没有找到同时具备可直接复现的外部原始文件字节、明确来源和可再分发许可的 BOS 文档。
- 因此真实外部 BOS corpus 计数继续保持 **0**；不将手工构造的 128–131 token fixtures、binary token 0x92 样例或派生数据计入真实 BOS 样例。
- 新增 Object 层真实 EPS corpus 转换回归：`TestConvertPublicDomainSimpleEPSCorpus`，在现有 `object/object_test.go` 中验证 9 个对象的类型、Name executable 属性和原始字节 span。
- 新增 VM 端到端交界回归：`TestInterpreterExecutesParsedBooleanAndNullNamesEndToEnd`，在现有 `vm/vm_test.go` 中验证 ASCII `true`/`false`/`null` 作为 executable Name 经 systemdict 查找得到 Boolean/Null 对象，literal `/true` 保持 LiteralName，且 `19 23 add` 执行结果为 42。
- VM 测试输入是独立的短 ASCII PostScript 语义 probe，不伪称为真实 EPS 样例；真实 EPS 已覆盖 Lexer→Parser→Object。该 EPS 的图形操作符目前不在 VM 核心子集内，因此不使用假 no-op graphics operator 冒充真实执行。
- 用户已反馈全量测试通过的结果发生在本增量新增 Object/VM 测试之前；本轮新增代码仍为 **VALIDATION PENDING**。

## BOS 外部来源发现记录

### 规范证据

- PLRM §3.14.2 将 BOS 定义为单一 token，描述 executable array；其元素可为简单对象、字符串或嵌套数组。
- BOS 在直接扫描执行上下文中的语义为 immediate execution；在 deferred context（例如 ASCII procedure 内或 token operator 消费）中则不采用该特殊时机。
- 结构由 header、8-byte records、subsidiary array records 与 string data 组成。
- 参考：<https://pdfa.org/norm-refs/PLRM.pdf#page=177>、<https://paulbourke.net/dataformats/postscript/psref.pdf#page=177>。

### 独立实现证据

- Ghostscript `psi/iscanbin.c` 有专门 `scan_bos` 路径，按 binary token type 区分 BOS，并解析 normal/extended header；另提供 BOS encoder。
- 参考：<https://sources.debian.org/src/ghostscript/9.27~dfsg-2%2Bdeb10u5/psi/iscanbin.c/>。
- 这证明可从独立实现研究 BOS 互操作行为，但源码本身不是可作为项目真实 corpus 的 BOS PostScript 文档。
- 本轮搜索未取得可验证的 Ghostscript 输出 BOS 文档文件，也未找到具有明确授权的第三方 BOS 样例。因此不把“有 scanner/encoder 源码”错误记为“已有真实 BOS 样例”。

## 新增交界测试

### EPS → Parser → Object

文件：`object/object_test.go`  
测试：`TestConvertPublicDomainSimpleEPSCorpus`

- 从 `testdata/postscript/test-simple.eps` 读取原始 183-byte 公有领域 EPS。
- 调用 `parser.ParseSource`，再调用 `object.Convert`。
- 断言 9 个 root object 的 Kind 顺序：Name、Integer、Integer、Name、Integer、Integer、Name、Name、Name。
- 断言 5 个 PostScript 操作符名称保持 executable；整数保持 literal。
- 逐对象核对源码 span 对应的原始字节词素（gsave、0、0、moveto、100、100、lineto、stroke、grestore）。

### ASCII PostScript → Parser → Object → VM

文件：`vm/vm_test.go`  
测试：`TestInterpreterExecutesParsedBooleanAndNullNamesEndToEnd`

输入：
`true false null /true 19 23 add`

验证：
- Lexer/Parser/Object 层前三个 token 都是 executable Name，而非 Lexer Boolean。
- VM 初始化 systemdict 后将 true/false/null 解析为 Boolean/Boolean/Null 对象。
- `/true` 保持 literal name，不执行查找。
- `19 23 add` 通过标准 operator registry 得到整数 42。
- 最终 operand stack 精确为 true、false、null、literal-name true、integer 42。

该测试针对此前 Lexer ASCII boolean 语义修复与 VM systemdict 常量绑定建立端到端契约，不代表完整 PostScript VM 或图形渲染器。

## Corpus 统计与边界

| 类别 | 数量 | 计数规则 |
|---|---:|---|
| 真实外部公有领域 PS | 1 | DoreTree |
| 真实外部公有领域 EPS | 1 | Tex Live test-simple.eps |
| 真实混合 ASCII/Binary Token PS | 1 | lcd_binary.ps；hexdump 重建，保留 provenance 限制 |
| 真实外部 BOS | 0 | 本轮未找到许可与原始字节均可核验的文件 |
| 派生 mixed-token PS 变体 | 1 | 单独统计 |
| 人工构造 BOS fixtures | 多组 | 仅编码边界测试，不进入真实 corpus 通过率 |
| VM 语义 probe | 1 | 合成短 ASCII source；不计真实外部文档 |

## 可复现验证

从仓库根目录运行：

```sh
go test ./object -run 'TestConvertPublicDomainSimpleEPSCorpus$' -count=1 -v
go test ./vm -run 'TestInterpreterExecutesParsedBooleanAndNullNamesEndToEnd$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

- 本轮未执行 Go 测试。
- 用户本轮全量测试反馈早于上述两个新增测试，不能用来标记本增量 VERIFIED。
- 不将 CI 状态替代用户本地全量测试反馈。

## 本增量修改清单

- 更新 `object/object_test.go`：增加真实 EPS 的 Object 转换测试，未新增测试文件。
- 更新 `vm/vm_test.go`：增加 Parser→Object→VM ASCII 常量名与算术执行测试，未新增测试文件。
- 新增本审计文档。
- 未修改生产代码。
- 真实 BOS 样例缺口保持显式开放。

## 验收状态

- [x] 查阅 PLRM §3.14.2，确认 BOS 的 executable-array 和 immediate-execution 语义。
- [x] 查阅 Ghostscript 独立 scanner/encoder 实现，交叉确认 BOS 是独立二进制编码。
- [x] 记录本轮未找到合格真实 BOS 外部文档；不虚报样例。
- [x] 新增 EPS Parser→Object 转换回归。
- [x] 新增 ASCII Name→systemdict→VM 端到端回归。
- [x] 保持真实 corpus、派生变体、合成 VM probe 和 BOS synthetic fixtures 独立统计。
- [ ] 等待用户对本轮 Object/VM 新增测试的全量 Go 测试反馈。
- **状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING。**

## 下一步

Increment 3469：根据用户测试反馈完成本增量验收；随后围绕真实 PS/EPS 样例的 Object 共享/可变属性、程序执行失败原子性、VM 资源限制和错误位置建立跨层契约矩阵。真实 BOS 外部样例继续作为单独 research gap，不影响对已有 BOS 编码单元测试的准确统计。
