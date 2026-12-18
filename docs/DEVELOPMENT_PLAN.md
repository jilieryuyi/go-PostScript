# go-PostScript 开发计划

> 状态：规划基线（Draft / v1）  
> 目标分支：`main`  
> 最后更新：2026-12-17  
> 项目目标：以 Go 自主实现 PostScript LanguageLevel 1/2/3 解释器与 Runtime。  
>
> 本文是开发执行计划，不代表所列功能已经实现。所有完成状态必须由代码、测试和可复现结果证明。

## 1. 项目目标与执行原则

### 1.1 总体目标

构建模块化、可嵌入 Go 应用的 PostScript 解释器和图形 Runtime，最终以 PostScript LanguageLevel 3 为长期兼容目标，覆盖：

- 词法与语法：源代码扫描、对象语法、过程、注释、错误定位。
- 语言语义：对象模型、访问属性、名称解析、执行模型和标准栈。
- 操作符：按 LanguageLevel 和功能域逐项实现并验证。
- 图形与成像：Graphics State、CTM、路径、裁剪、绘制、颜色、字体和图像。
- 运行环境：文件/流、资源管理、安全策略、Go API 和 CLI。
- 输出与兼容：可插拔设备、真实 PS/EPS 文件、差分测试和性能质量。

### 1.2 必须遵守的原则

1. **先语义、后扩展**：先建立正确的对象模型和 VM，再大规模增加操作符。
2. **标准驱动**：每项功能关联 PostScript Language Reference 的章节或明确的规范依据。
3. **测试先行**：每个功能至少包含正常路径、类型错误、栈行为、边界条件和错误语义测试。
4. **按模块组织测试**：同一功能域的操作符及相关测试集中放置，避免一个操作符一个零散测试文件。
5. **覆盖率可追溯**：分别统计语法、操作符注册、操作符语义、图形语义和文档兼容性；不以名称注册率冒充协议兼容率。
6. **分层解耦**：语言 VM 不依赖具体图像编码器；图形语义不绑定单一输出设备。
7. **Go 优先**：核心解释器和 Runtime 自主实现，优先纯 Go；新增依赖须说明必要性。
8. **安全默认**：不可信输入不得默认获得无限制文件系统、进程或宿主机能力。
9. **持续集成但不阻塞开发**：CI 故障单独记录和归因；在不影响本地验证的情况下继续推进，不把忽略 CI 等同于忽略测试。
10. **直接在 main 推进**：本项目当前按用户要求直接在 `main` 分支开发；每个逻辑阶段形成清晰、可审查的提交。

## 2. 兼容性与完成度度量

必须维护独立的能力矩阵，避免用单一百分比掩盖实际缺口。

| 维度 | 统计对象 | 完成判定 |
| --- | --- | --- |
| 词法覆盖 | token、数字/名称/字符串形式、注释、转义等 | 每项有规范依据及正反例测试 |
| 语法覆盖 | 程序、过程、数组/字典构造、嵌套结构等 | 合法输入解析正确，非法输入诊断稳定 |
| 操作符覆盖 | 各 Level 的标准操作符 | 实现、注册、参数检查和测试全部具备 |
| 语义符合度 | 栈效果、类型、访问属性、副作用、错误 | 与规范行为一致，有边界和错误测试 |
| 图形符合度 | CTM、路径、裁剪、颜色、字体、图像等 | 几何/像素或设备输出测试通过 |
| 文档兼容性 | PS/EPS 样本及真实文件 | 样本来源、预期结果、已知差异均有记录 |

### 2.1 操作符状态定义

- `not-started`：尚未分析或实现。
- `specified`：已整理规范、参数、栈效果和错误行为。
- `implemented`：已有实现，但测试或语义验证不完整。
- `tested`：具备模块测试，当前已验证的行为通过。
- `conformant`：关键规范行为、错误语义和边界行为均有测试支撑。
- `unsupported`：明确不支持，并记录原因及影响。

只有达到 `conformant` 才计入严格语义覆盖率。若部分语义尚未覆盖，应在矩阵中标注部分支持，不得直接标记完成。

## 3. 总体阶段路线图

阶段按依赖顺序推进。每阶段结束必须更新开发日志、能力矩阵、测试结果和下一阶段计划。若某阶段提前完成，先制定并写入下一阶段的细化计划，再继续编码。

| 阶段 | 名称 | 主要交付物 | 阶段退出条件 |
| --- | --- | --- | --- |
| P0 | 项目基础与规范基线 | 设计决策、目录约定、规范索引、测试框架、能力矩阵 | 工程可重复构建测试，规范追踪方式确定 |
| P1 | Lexer 与 Parser | Lexer、Parser、源位置、语法错误体系 | 核心词法/语法用例及错误用例通过 |
| P2 | 对象模型 | 基础对象、复合对象、名称、访问属性、复制/比较规则 | 对象语义测试覆盖关键对象类别 |
| P3 | VM 核心 | operand/execution/dictionary stacks、查找、执行、错误展开 | VM 语义测试验证执行次序、栈效果和异常 |
| P4 | 核心语言操作符 | 算术、比较、栈、字典、数组、字符串、控制操作符 | Level 1 核心操作符逐项达到测试要求 |
| P5 | 文件、流与资源 | File、读写策略、流、资源限制、过滤器基础 | 文件语义测试与沙箱测试通过 |
| P6 | Level 1 图形基础 | Graphics State、CTM、Path、Fill/Stroke、Clip、Raster Device | 图形语义和 Golden Test 稳定 |
| P7 | Level 2 扩展 | Level 2 操作符、颜色/图像/Pattern/Form 等能力 | Level 2 能力矩阵逐项给出状态和测试 |
| P8 | Level 3 扩展 | Level 3 操作符、高级颜色与成像能力 | Level 3 能力矩阵逐项验证或明确标记缺口 |
| P9 | 字体与输出设备 | 字体体系、文本绘制、PNG/JPEG/TIFF 等设备及矢量输出评估 | 字体/设备测试集和能力说明齐备 |
| P10 | 兼容性与生产化 | 真实文件语料、差分测试、Fuzz、性能、安全、API 稳定 | 发布质量门槛和兼容性报告通过 |

阶段并非意味着所有功能只能在前一阶段完全结束后才开始探索；但依赖关系必须清楚，不能用后续功能绕开底层语义缺陷。

## 4. 分阶段执行细则

### P0：项目基础与规范基线

**工作项**

- 建立项目目录、Go module、包命名和错误处理约定。
- 确定最低 Go 版本及第三方依赖准入原则。
- 建立 Adobe PostScript Language Reference 第三版的章节索引。
- 建立操作符总表：名称、LanguageLevel、功能域、规范章节、预期栈效果、实现包、测试位置、状态。
- 建立语法能力清单和测试样本目录。
- 定义测试分层、Golden 文件管理和差分测试约定。
- 建立开发日志与阶段验收记录。

**交付物**

- `docs/DEVELOPMENT_PLAN.md`（本文）
- `docs/OPERATOR_SUPPORT.md`（操作符能力矩阵）
- `docs/SYNTAX_SUPPORT.md`（语法能力矩阵）
- `docs/ARCHITECTURE.md`（架构与关键语义决策）
- `docs/DEVELOPMENT_LOG.md`（阶段进度和验证记录）

**验收**

- 新环境可按文档执行构建与测试。
- 每个待实现功能都能映射到模块、规范和测试位置。
- 未实现能力明确标为未实现，不出现虚假的支持声明。

### P1：Lexer 与 Parser

**Lexer 范围**

- 空白符、注释及行列/偏移位置。
- 整数、实数及规范允许的数值形式。
- Literal name 与 executable name。
- 字符串括号、转义、八进制转义、跨行处理。
- 十六进制字符串、ASCII 编码字符串形式。
- 数组/过程/字典定界符及嵌套。
- 文件结束、非法字符、未闭合结构的诊断。

**Parser 范围**

- 将词法单元转换为可执行程序结构。
- 区分 literal object 与 executable object。
- 支持过程、数组、字典等复合结构的语法表示。
- 不在解析阶段错误执行程序语义。
- 保留必要的源位置，支持错误定位和后续调试。

**验收**

- 正常、边界、畸形输入的表驱动测试通过。
- Lexer/Parser 不因深度异常或超长输入失控；设置可配置的深度/输入限制。
- 对象类型区分准确，解析结果可供 VM 使用。

### P2：PostScript 对象模型

**工作项**

- Integer、Real、Boolean、Null、Name、String。
- Array、PackedArray（按实现策略）、Dictionary、Operator、File、Save 等对象。
- Literal/executable 属性及可执行性。
- Read/Write/Execute 等访问属性和相关检查。
- 对象复制、浅拷贝/深拷贝语义边界、等价比较。
- 复合对象共享、可变性和存储生命周期。

**验收**

- 每类对象有构造、访问、类型、复制/比较及错误测试。
- 访问属性不能仅作为装饰字段，相关操作必须执行检查。
- 复合对象引用和修改行为有明确设计及测试。

### P3：VM 核心

**工作项**

- Operand Stack、Execution Stack、Dictionary Stack。
- 系统字典、用户字典和标准初始化环境。
- 名称查找、动态绑定规则和字典查找顺序。
- Procedure 执行、递归和执行栈管理。
- Operator 调用、参数检查、结果压栈和错误传播。
- 控制流执行基础：条件、循环、停止/异常处理。
- 执行预算、Context 取消和最大递归/栈深度。

**重点语义风险**

- executable name 的动态查找与 literal name 的区别。
- procedure 的延迟执行及嵌套执行。
- `exec`、`bind`、`stopped`、`stop` 等执行控制行为。
- 错误发生时 operand/execution/dictionary stack 的状态。
- `save` / `restore` 与对象存储恢复模型。

**验收**

- 有完整的 VM 基础语义测试集。
- 测试覆盖名称解析、过程执行、栈溢出/下溢、类型错误和执行中断。
- 不允许通过简单逐 token 执行来替代正确的 PostScript 对象执行语义。

### P4：核心语言操作符

按功能域集中开发和测试：

1. Arithmetic：算术与数值转换。
2. Comparison / Boolean：比较、逻辑和关系操作。
3. Stack：栈操作。
4. Dictionary：字典创建、查找、定义和访问属性。
5. Array：数组构造、读取、写入和切片相关行为。
6. String：字符串构造、访问、修改和转换。
7. Control：条件、循环、过程执行和错误控制。
8. Type / Conversion：类型检查、转换及对象属性查询。

每个模块应包含一份集中测试文件或少量按主题拆分的测试文件；同一模块的正常用例、类型错误、栈错误和边界用例放在一起。避免按单个操作符创建大量碎片文件。

**验收**

- 对照操作符矩阵逐项推进。
- 每个操作符记录输入类型、栈效果、副作用、错误和 LanguageLevel。
- 测试不仅验证返回值，还验证操作数栈变化和字典/对象副作用。
- Level 1 核心语言程序可端到端执行。

### P5：文件、流与资源

**工作项**

- File 对象及读写/关闭状态。
- 标准输入输出错误流的抽象。
- 文件名解析与文件系统能力接口。
- 受限文件访问和内存流。
- 流操作符及编码/解码过滤器基础。
- 输入大小、解码大小和资源消耗上限。

**验收**

- 文件操作测试可在临时/内存文件系统中确定性运行。
- 默认策略不向不可信程序开放任意宿主文件。
- 错误路径、关闭状态和资源释放行为经过验证。

### P6：PostScript Level 1 图形基础

**工作项**

- Graphics State 与状态保存/恢复。
- CTM、坐标变换和矩阵运算。
- Path：moveto、lineto、curveto、arc、closepath 等。
- Fill、Stroke、线宽、线帽、线连接、虚线。
- Clipping Path。
- 基础颜色与灰度。
- 设备接口和最小可用 Raster Device。

**验收**

- 几何算法有独立单元测试。
- 通过路径、变换、裁剪、描边和填充 Golden Test。
- 图形操作符只调用图形抽象，不直接耦合 PNG/JPEG 编码。
- 建立一组可复现的 Level 1 PS 渲染样本。

### P7：Level 2 扩展

按标准清单逐项梳理并实现，重点评估：

- Level 2 新增语言和图形操作符。
- 高级颜色空间及颜色处理。
- Pattern、Form 等图形资源。
- Image 与图像采样/变换。
- Filter 和流处理扩展。
- 资源管理、复合字体及相关能力。
- 与设备相关的可选行为。

每项先确认规范适用条件、依赖、可测试性，再进入实现。不得因某个设备暂不支持就将语言语义和设备能力混为一谈。

### P8：Level 3 扩展

按 LanguageLevel 3 标准清单逐项建立任务。重点关注高级颜色与成像、相关操作符和设备能力，例如 Separation / DeviceN 等语义（以规范适用范围为准）。

**验收**

- Level 3 操作符和语义逐项有状态。
- 对不适用于当前设备的功能，区分“语言支持”和“设备不支持”。
- 明确列出尚未实现、部分实现和实现但无法在特定设备输出的能力。

### P9：字体与输出设备

**字体方向**

- 字体对象、字体字典和字符映射。
- Type 1、Type 3、CID 字体按规范和可行性分阶段推进。
- 字形定位、文本状态、文本矩阵和文本绘制。
- 字体加载、缓存和资源安全。

**设备方向**

- 首先稳定 Raster Device。
- 再评估 PNG、JPEG、TIFF 等位图输出。
- 评估 SVG/PDF 等矢量或文档输出设备的语义映射和限制。
- 设备接口应支持能力声明，不支持的操作应给出明确错误或降级说明。

### P10：兼容性与生产化

- 建立有来源和许可记录的 PS/EPS 测试语料。
- 选择可比较的程序与 Ghostscript 等成熟实现做差分测试。
- 对解析器和 VM 输入面实施 Fuzzing。
- 对解析、执行、路径处理和渲染做 Benchmark。
- 完善内存、时间、指令、图像尺寸和文件访问限制。
- 稳定公共 Go API、错误类型和 CLI 行为。
- 发布兼容性报告、已知限制和版本说明。

## 5. 操作符清单与测试组织规范

### 5.1 清单字段

`docs/OPERATOR_SUPPORT.md` 至少包含：

| 字段 | 说明 |
| --- | --- |
| Operator | 标准操作符名称 |
| LanguageLevel | 所属/引入的语言级别 |
| Domain | arithmetic、stack、graphics 等功能域 |
| Spec | 规范章节或页码索引 |
| Stack effect | 输入与输出栈效果 |
| Side effects | 字典、图形状态、文件等副作用 |
| Errors | 可能的标准错误 |
| Package | 代码归属包 |
| Tests | 集中测试文件或测试主题 |
| Status | 本计划定义的状态枚举 |
| Notes | 语义差异、限制和依赖 |

### 5.2 测试分组

建议采用按模块组织的方式，例如：

```text
operators/
  arithmetic/
    arithmetic.go
    arithmetic_test.go
  stack/
    stack.go
    stack_test.go
  dictionary/
    dictionary.go
    dictionary_test.go
  control/
    control.go
    control_test.go
```

具体目录可随实际实现调整，但同一模块相关测试应集中。测试函数名称应体现操作符或语义主题，测试数据可使用 table-driven tests。

### 5.3 每个操作符的最低测试维度

- 标准输入类型和正常结果。
- 最小/最大值及边界数值。
- 操作数不足。
- 操作数类型不匹配。
- 访问属性或执行属性限制。
- 操作数栈最终状态。
- 字典、对象、图形状态等副作用。
- 规范要求的错误类型。
- 与相邻操作符组合的集成场景。

## 6. 代码与文档约定

- 核心包保持职责单一，避免 VM、图形和编码器互相循环依赖。
- 对外 API 与内部实现分离；内部重构不应无意破坏公共 API。
- 错误应包含可判断的类别/名称和必要上下文，避免只返回无结构字符串。
- 对关键规范行为写注释并附规范索引，不复制大段标准文本。
- 新增功能同时更新支持矩阵、测试和开发日志。
- 每个阶段结束更新本文状态、遗留问题和下一阶段任务。
- 不得把编译通过、测试数量增加或操作符注册完成单独作为协议符合性证明。

## 7. 验证命令与质量门槛

随着工程文件建立，逐步固定并记录以下命令；若仓库实际命令不同，以项目脚本为准：

```bash
go test ./...
go test -race ./...
go vet ./...
go test -cover ./...
```

质量门槛：

1. 每个提交至少通过受影响模块的测试。
2. 阶段验收前运行完整测试套件。
3. 并发/共享状态相关代码增加 race 检查。
4. 新增解析入口必须有畸形输入测试；高风险输入面应增加 Fuzz Test。
5. CI 环境问题应记录为独立问题，不得伪装成测试通过；本地可验证的工作继续推进。

## 8. 当前执行顺序（首轮任务）

在本计划建立后，按以下顺序进入实现：

1. 建立 `docs/ARCHITECTURE.md`，明确 Lexer/Parser、Object、VM、Operator、Graphics、Device 的边界和依赖方向。
2. 建立 `docs/OPERATOR_SUPPORT.md`，以规范为依据整理 Level 1/2/3 操作符清单和状态。
3. 建立 `docs/SYNTAX_SUPPORT.md`，梳理词法与语法构造及测试范围。
4. 建立最小 Go 工程骨架、测试入口和开发日志。
5. 优先实现 Lexer，并同步补齐集中测试。
6. 推进 Parser，随后按 P2/P3 顺序建立对象模型和 VM。

如果当前阶段任务已完成，先更新本计划和开发日志，明确下一阶段目标、任务拆分与验收标准，再继续实现，不等待额外提醒。

## 9. 风险与待决策事项

| 风险/决策 | 应对方式 |
| --- | --- |
| PostScript 语义复杂，简单实现容易产生隐性不兼容 | 规范追踪、语义测试、差分测试 |
| Level 3 范围庞大 | 分维度报告覆盖率，按依赖和使用价值分批推进 |
| 字体和图形设备实现成本高 | 先定义语义接口，设备分阶段实现 |
| 外部依赖影响纯 Go 目标 | 依赖逐项评估，核心 VM 不依赖外部解释器 |
| 不可信文件带来资源与文件访问风险 | 默认限制能力，预算和沙箱贯穿设计 |
| 标准资料版权限制 | 记录章节引用和自编测试，不复制受版权保护的大段文本 |

尚待实现过程中确认的决策包括：Go 最低版本、具体目录边界、是否采用独立 AST、字体资源来源与许可、各输出设备的优先级。这些决策应在对应阶段开始前写入架构决策记录。

## 10. 计划维护规则

本文是滚动计划。每次开发会话应：

1. 检查 `main` 当前状态和最近提交，确认工作基线。
2. 阅读本计划、能力矩阵和开发日志。
3. 选择当前阶段尚未完成且依赖已满足的最小任务集。
4. 实现代码并将同模块测试集中维护。
5. 运行可执行的验证命令，准确记录通过/失败及环境限制。
6. 更新支持矩阵和开发日志。
7. 当前阶段完成时，先细化并写入下一阶段计划，再开始下一阶段。

**最终目标不是追求表面上的 100% 数字，而是让每一项声称支持的 PostScript 语法、操作符和语义都有规范依据、实现代码与可重复测试。**


## 增量计划 2026-12-18-01：Parser 覆盖率推进与执行通道隔离

> 基线：main `f1f8a300fc8488e9e7f54cb88a2fbfeafbc738e1`
> 本增量状态：计划归档完成；代码覆盖率任务未完成。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P1-01 | 核对 main、最新 Parser BOS 对象图测试增量及模块测试文件布局 | 已完成 | 确认最新提交、变更文件和测试仍集中于 `parser/parser_test.go` |
| P1-02 | 核验最新 Go CI Run 的 Job/steps 状态，区分 Runner 启动故障与代码失败 | 已完成 | 取得 Run、Job 记录；不把无 steps 的失败归因于 Go 测试 |
| P1-03 | 归档本轮计划、状态和日志，明确覆盖率未知状态 | 已完成 | 本文件及状态/日志有本轮记录 |
| P1-04 | 在可执行环境运行 `gofmt`、`go test ./...`，再生成 Lexer/Parser 独立 coverprofile | 未完成（环境阻塞） | 两包均有真实命令输出及非空 profile |
| P1-05 | 根据 `go tool cover -func` 的未覆盖语句，在现有模块测试文件内补齐测试 | 未开始 | 每个补测对应真实未覆盖语句；不拆散测试文件 |
| P1-06 | Lexer、Parser 分别达到 100.0% 语句覆盖率并复核语法清单 | 未完成 | 实际覆盖率报告均为 100.0%，适用语法项有正例/反例/边界断言 |
| P1-07 | 执行全量 Race、Fuzz、Vet 并归档结果 | 未开始 | 命令结果和环境限制可追溯 |

### 本轮审计事实

- 最新 HEAD：`f1f8a300fc8488e9e7f54cb88a2fbfeafbc738e1`，最新提交新增 Parser BOS 数组引用图端到端回归，变更文件为 `parser/parser_test.go`、`docs/DEVELOPMENT_LOG.md`、`docs/DEVELOPMENT_STATUS.md`。
- 最新 Go CI Run：`50244063487`（#1354）；Job `154963318004` 为 failure，Jobs API 返回 `steps=null`、`logs_url=null`。没有证据表明 Go 测试或覆盖率命令启动。
- Lexer 测试保持 `lexer/lexer_test.go`；Parser 测试保持 `parser/parser_test.go`。不按单个测试场景新增文件。
- 当前会话没有可用的 Go 源码执行环境；本轮没有运行 gofmt、go test、Race、Fuzz、Vet，也没有生成 coverprofile。Lexer/Parser 语句覆盖率继续标记为**未测量**，100% 目标未验收。

### 下一增量执行顺序

1. 先检查 GitHub Actions 运行通道是否恢复；若仍在 steps 前失败，登记 CI 环境问题，不反复重试同一个无 steps Job。
2. 不等待 CI，继续做 Parser 代码路径与现有测试的静态对照；只提交能由源码/规范明确证明必要的测试，不凭测试声明数推断覆盖率。
3. 一旦获得 Go 执行环境，优先跑全量测试和两个独立 coverprofile，按报告补测。
4. 每次增量继续更新本计划、状态和开发日志；测试仍集中在现有模块测试文件。

## 2026-12-18 词法/语法覆盖率专项增量

- P1-08：Parser cursor、深度恢复、错误回滚静态交叉审计，已完成。
- P1-09：Lexer 扫描入口、ASCII 词法、名称/字符串/数字/ASCII85/二进制 token 边界静态交叉审计，已完成；在 `lexer/lexer_test.go` 增加 nil receiver 调用 `advanceN` 的安全边界断言。
- P1-04：运行 `gofmt`、`go test ./...` 并生成 Lexer/Parser 独立 coverprofile，待可执行环境。
- P1-06：以真实 coverprofile 达到 Lexer、Parser 各 100.0% 语句覆盖率，未验收。
- P1-07：Race、Fuzz、Vet，待执行。

## 2026-12-18 二进制词法解析专项增量

- P1-10：对照 `lexer/binary.go` 与集中测试，审计二进制 primitive token、BOS 头部/对象记录/名称与字符串引用/数组引用及不透明 payload 位置推进；现有测试已覆盖主要错误分支，未发现能明确确认的新增语句覆盖缺口。
- P1-11：在 `lexer/lexer_test.go` 增加 `TestLexBinaryIntegerSignedBoundaries`，验证 int8/int16/int32 的最小值、最大值及 BE/LE 编码。
- P1-04/P1-06/P1-07 仍待可执行环境进行 gofmt、全量测试、独立 coverprofile、Race/Fuzz/Vet；未将静态审计或新增断言视为覆盖率验收。

## 2026-12-18 数字词法范围诊断增量

- P1-12：在现有 `lexer/lexer_test.go` 新增 `TestLexNumericValuesOutsideImplementationRange`，从 Next() 入口覆盖合法数字拼写但超出实现范围时的 LexError 分支，并验证格式相似但语法无效的输入仍作为 Name。
- 覆盖样例包括 radix uint64 溢出、decimal float64 溢出，以及 `1e+`、`1.2.3`、`16#GG`。未新增测试文件。
- 本轮用例已编写但尚未执行；独立 coverprofile 未取得，Lexer/Parser 100% 仍未验收。

- CI 复核：代码提交触发 Go CI Run #1358（`50245115475`），Job `154966782097` failure；Jobs API 返回 `steps=null`、`logs_url=null`，无可核验测试输出。该结果不作为源码测试失败或通过证据。

## 2026-12-18 字符串与编码词法专项静态复核

- P1-13：复核 `scanString`、`scanHexString`、`scanASCII85`、`decodeName` 与 `hexDecode`，并逐项对照现有集中测试中的转义、嵌套、CR/LF/CRLF、八进制转义、奇数 Hex 半字节、全部 PostScript 空白、ASCII85 z/部分组/非法数字/溢出组/尾随数据、名称 #xx 解码与错误位置用例。
- 审计未发现可确认的缺失语句分支；不重复增加已有用例。该结论仅为静态交叉检查，不代表覆盖率。
- Lexer/Parser 独立 coverprofile 与 100% 实测验收仍待执行环境恢复。

## 2026-12-18 Parser 对象分派与 BOS 物化静态复核

- P1-14：复核 parseObject 的 token-kind 分派、原子 payload 校验、Homogeneous Number Array 元素类型、BOS 类型/长度元数据/引用范围/循环路径/嵌套深度，以及 binaryObjectNode 的错误位置。
- 与现有 parser/parser_test.go 中 unknown/Illegal/EOF、全部 atom kind、损坏 payload、homogeneous array、BOS 各对象类型、共享/循环引用、负/越界引用、depth boundary 和 source position 用例逐项对照；未发现可确认的新独立语句缺口。
- 本项为静态审计，不等同于覆盖率测量；P1-04/P1-06/P1-07 仍待 Go 执行环境。

## 2026-12-18 Parser Token 快照与共享存储复核

- P1-15：复核 NewWithMaxDepth / cloneTokenValueWithSeen / prepareTokenSliceClones 对 []any、[]byte、BinaryObjectSequence 的快照隔离、容量保留、共享身份、重叠/相邻/不相交视图合并、循环图和对象表容量尾部遍历。
- 与 parser/parser_test.go 的 nil/zero-capacity、共享/互递归切片、反向重叠、同起点不同容量、传递重叠、相邻/分离区域、跨 Token 共享、BOS 容量尾部与输入隔离用例逐项核对；未发现可确认的新增独立语句缺口。
- 本轮仅静态审计，未运行 Go 测试、竞态检测或覆盖率测量；不能据此宣称 100%。

## 2026-12-18 Lexer → Parser 集成边界复核

- P1-16：静态复核 Token 的 Start/End Offset、Line/Column、原始 Text，Parser 复合节点保留 opener Token，以及 ASCII/二进制混合输入的源码跨度。
- 复核 advance / advanceOpaque / pendingCR 对 CR、LF、CRLF 的跨负载边界记账；BOS header/payload 与 primitive binary payload 均按原始字节推进，token End 由最终 lexer position 生成。
- 现有 lexer 与 parser 测试覆盖精确跨度、CRLF、二进制负载行记账、跨 Token CRLF、混合编码、词法错误不返回部分 Token、Parser 语法错误位置。未发现可确认的独立缺失分支，不新增重复测试。
- 本轮静态审计；未执行 Go 测试或生成 coverprofile。100% 仍未验收。


## 增量计划 2026-12-18-02：Lexer / Parser 覆盖率静态复核与实测准备

> 归档：`docs/plans/2026-12-18-parser-coverage-increment-02.md`
> 基线 HEAD：`24e04bce1d44340bd6d82c222ead9b6e2795a2a9`

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P2-01 | 核对 main HEAD、目录结构及上一轮计划 | 已完成 | 确认当前分支、提交及测试文件位置 |
| P2-02 | 复核 Parser 实现函数与集中测试声明 | 已完成（静态） | 核对 Token 克隆、BOS 物化、payload 校验、深度及错误回滚 |
| P2-03 | 复核模块测试组织 | 已完成 | 测试仍集中在 lexer/lexer_test.go 与 parser/parser_test.go |
| P2-04 | 核验 Go CI 实际执行状态 | 已完成 | 无 steps 的失败不归因为源码测试失败 |
| P2-05 | 归档增量计划并同步状态/日志 | 已完成 | 归档文件及滚动文档已更新 |
| P2-06 | gofmt 与 go test ./... | 未完成（执行环境不可用） | 取得真实命令输出 |
| P2-07 | Lexer / Parser 独立 coverprofile | 未完成（执行环境不可用） | 取得两份 profile 与逐函数覆盖率报告 |
| P2-08 | 按未覆盖语句定向补测 | 待 P2-07 | 测试落在既有模块测试文件 |
| P2-09 | Lexer / Parser 分别达到 100.0% | 未完成 | 以真实报告验收 |
| P2-10 | Race、Fuzz、Vet 与全量回归 | 未完成 | 记录实际执行结果 |

本轮没有发现可由静态证据确认的新增独立语句缺口，因此不堆叠重复测试、不猜测性修改生产解析器。覆盖率仍为**未测量**，不能宣称达到 100%。CI Runner 问题继续单独跟踪，不阻塞后续可开展的源码工作。


## 增量计划 2026-12-18-03：Runner 分配故障确认与 Lexer 边界复核

归档：`docs/plans/2026-12-18-parser-coverage-increment-03.md`

| 编号 | 工作项 | 状态 |
| --- | --- | --- |
| P3-01 | 核验 CI Job Runner 分配信息 | 已完成：runner_id=0、runner_name 为空、steps 为空 |
| P3-02 | 读取 CI Job 日志 | 已完成：日志端点 404 BlobNotFound |
| P3-03 | 静态复核 Kind.String、PLRM system-name table | 已完成：现有集中测试含有效/未知 Kind 与分配区间穷举 |
| P3-04 | 静态复核 opaque payload CR/LF/CRLF 位置推进 | 已完成：现有专项测试覆盖 pendingCR 边界 |
| P3-05 | 尝试本地 clone / Go 测试 | 已完成（环境受限）：DNS 无法解析 github.com |
| P3-06 | 归档并同步滚动文档 | 已完成 |
| P3-07 | 获取 Lexer / Parser 独立 coverprofile | 未完成 |
| P3-08 | 按未覆盖语句补测 | 等待 P3-07 |
| P3-09 | 两模块分别达到 100.0% | 未完成 |

本轮 CI 失败已能确认发生在 Runner 分配/启动阶段，而不是 Go 测试步骤；Job 没有执行任何 step。当前本地环境也无法访问 GitHub，故未运行 Go 命令。Lexer / Parser 覆盖率仍未测量。后续不等待 CI 才开展其他审计，但定向补测必须以真实覆盖率报告为依据。


## 增量计划 2026-12-18-04：Parser 结构解析与 BOS AST 物化静态审计

归档：`docs/plans/2026-12-18-parser-coverage-increment-04.md`

| 编号 | 工作项 | 状态 |
| --- | --- | --- |
| P4-01 | 顶层 token stream / EOF 分支复核 | 已完成（静态） |
| P4-02 | 数组、过程、字典入口、深度、回滚及结束符分支复核 | 已完成（静态） |
| P4-03 | BOS AST 对象类型、元数据、引用图、循环与深度分支复核 | 已完成（静态） |
| P4-04 | 原子 payload 类型校验复核 | 已完成（静态） |
| P4-05 | CI / 本地 Go 执行环境检查 | 已完成（不可用） |
| P4-06 | 按 coverprofile 缺口定向补测 | 未完成，等待实测报告 |
| P4-07 | gofmt / go test / Race / Fuzz / Vet | 未完成 |
| P4-08 | Lexer / Parser 分别达到 100.0% | 未完成，未验收 |
| P4-09 | 归档及同步滚动文档 | 已完成 |

静态审计与运行时覆盖率分开记录。当前 CI Runner 未启动，本地环境 DNS 无法解析 github.com；未运行 Go 命令，也未取得 coverprofile。下一步优先恢复实际执行路径，按报告补测，不以重复测试替代覆盖率证据。


## 增量计划 2026-12-18-05：让文档归档触发 Go CI

归档：`docs/plans/2026-12-18-parser-coverage-increment-05.md`

| 编号 | 工作项 | 状态 |
| --- | --- | --- |
| P5-01 | 审查 CI 触发路径与覆盖率步骤 | 已完成 |
| P5-02 | 将 docs/** 纳入 push / pull_request 触发范围 | 进行中 |
| P5-03 | 验证本轮提交触发 CI | 待验证 |
| P5-04 | 获取 Go 测试日志与 Lexer / Parser coverprofile | 待验证 |
| P5-05 | 根据真实未覆盖语句定向补测 | 等待 P5-04 |
| P5-06 | Runner 不可用时记录并继续其他审计 | 待验证 |
| P5-07 | 同步归档、状态、日志 | 进行中 |

现有 CI 已具备全量 Go 测试、双包 100.0% 覆盖率门禁、Race、Fuzz、Vet 和 artifact 上传，但此前 docs-only 归档不会触发它。本轮只增加 docs/** 路径触发，不改变质量门禁。


### P5 执行结果补充

- P5-02：已完成，`.github/workflows/ci.yml` 的 push / pull_request 增加 `docs/**`。
- P5-03：已完成，主 CI Run #1359（`50246778219`）被本轮提交触发。
- P5-04：未完成，Run #1359 无执行 steps、日志 404、无覆盖率 Artifact。
- 新增备用 `ubuntu-slim` Go 验证工作流，包含全量测试与双包 100.0% 覆盖率门禁；主 CI 与备用工作流均已触发。
- P5-06：已完成，主 Runner（`ubuntu-24.04`）和备用 Runner（`ubuntu-slim`）对应 Job 均无执行 steps，均未进入 Go 命令阶段。
- P5-05：等待实际 coverprofile；Lexer / Parser 100% 仍未验收。


## 增量计划 2026-12-18-06：Lexer 数字语法与名称回退

归档：`docs/plans/2026-12-18-parser-coverage-increment-06.md`

| 编号 | 工作项 | 状态 |
| --- | --- | --- |
| P6-01 | 核对 main HEAD 与 CI 最新运行 | 已完成 |
| P6-02 | 审计 parseNumber / numericSyntax / realSyntax | 已完成（静态） |
| P6-03 | 审计数字样式回退为 Name 的规则 | 已完成（静态） |
| P6-04 | 审计 Next / scanWord / scanName 词法分派边界 | 已完成（静态） |
| P6-05 | 核对 Lexer / Parser 集中测试布局 | 已完成 |
| P6-06 | 取得真实 Go 测试和 coverprofile | 未完成（Runner 未启动） |
| P6-07 | 根据真实未覆盖语句补测 | 等待 P6-06 |
| P6-08 | Lexer / Parser 分别达到 100.0% | 未完成、未验收 |
| P6-09 | 归档并同步滚动计划/状态/日志 | 已完成 |

静态交叉核对了数字语法、数值溢出、数字 lookalike 名称、名称转义和词法 delimiter/binary introducer 边界；未发现可确认的独立新缺口，因此未添加重复用例。静态审计不等于覆盖率。当前仍未取得 Go 测试输出和 coverprofile。


## 增量计划 2026-12-18-07：Parser Token → AST 边界

归档：`docs/plans/2026-12-18-parser-coverage-increment-07.md`

| 编号 | 工作项 | 状态 |
| --- | --- | --- |
| P7-01 | 核对 main HEAD 与 CI 最新运行 | 已完成 |
| P7-02 | 审计顶层 EOF / Token 流边界 | 已完成（静态） |
| P7-03 | 审计原子 Token → AST 映射 | 已完成（静态） |
| P7-04 | 审计复合结构 cursor / depth 语义 | 已完成（静态） |
| P7-05 | 审计 BOS / Homogeneous Array 特殊入口 | 已完成（静态） |
| P7-06 | 核对测试集中与重复用例风险 | 已完成 |
| P7-07 | 取得真实 Go 测试和 coverprofile | 未完成（Runner 未启动） |
| P7-08 | 根据真实未覆盖语句补测 | 等待 P7-07 |
| P7-09 | Parser / Lexer 分别达到 100.0% | 未完成、未验收 |
| P7-10 | 归档计划、状态和日志 | 已完成 |

静态交叉审查未发现可确认的独立新缺口。Parser 测试保持集中在 `parser/parser_test.go`。主 CI 和备用 Runner 未启动执行步骤，故无 Go 测试结果或 coverprofile；不得据静态审查宣称覆盖率达标。


## 增量计划 2026-12-18-08：Parser SyntaxError 诊断传播

归档：`docs/plans/2026-12-18-parser-coverage-increment-08.md`

| 编号 | 工作项 | 状态 |
| --- | --- | --- |
| P8-01 | 核对 main HEAD / Actions Job | 已完成 |
| P8-02 | 枚举全部 SyntaxError 构造点 | 已完成 |
| P8-03 | 核对顶层 EOF / nil parser 错误 | 已完成（静态） |
| P8-04 | 核对 Atom payload / Illegal / unknown Kind | 已完成（静态） |
| P8-05 | 核对 composite / dictionary 结构错误 | 已完成（静态） |
| P8-06 | 核对 BOS 错误位置传播 | 已完成（静态） |
| P8-07 | 核对嵌套错误传播与 cursor rollback | 已完成（静态） |
| P8-08 | 对照既有测试、避免重复测试 | 已完成 |
| P8-09 | 真实 Go 测试与 coverprofile | 未完成（Runner 未启动） |
| P8-10 | 根据 profile 补测并验收 Lexer / Parser 100% | 未完成 |
| P8-11 | 归档文档 | 已完成 |

本轮未发现可确认的独立测试缺口，未修改生产代码或堆叠重复测试。真实测试和 coverage profile 尚未取得，不能宣称覆盖率达标。


## 增量计划 2026-12-18-09：Lexer 错误恢复与输入边界

归档：`docs/plans/2026-12-18-parser-coverage-increment-09.md`

| 编号 | 工作项 | 状态 |
| --- | --- | --- |
| P9-01 | 核对 main HEAD / Actions 状态 | 已完成 |
| P9-02 | 审计 Next / All 错误返回 | 已完成（静态） |
| P9-03 | 审计 Word / Name / binary introducer 边界 | 已完成（静态） |
| P9-04 | 审计 String 转义与行结束符 | 已完成（静态） |
| P9-05 | 审计 Hex / ASCII85 终止与非法输入 | 已完成（静态） |
| P9-06 | 审计二进制 Token 类型和截断 | 已完成（静态） |
| P9-07 | 审计 BOS 长度 / 记录 / 引用边界 | 已完成（静态） |
| P9-08 | 对照集中测试并避免重复用例 | 已完成 |
| P9-09 | 重试 CI 验证 Runner | 已完成（Runner 仍失败） |
| P9-10 | 真实 Go 测试与 coverprofile | 未完成 |
| P9-11 | 按 profile 补测并验收 Lexer / Parser 100% | 未完成 |
| P9-12 | 归档计划、状态、日志 | 已完成 |

本轮静态审查未发现可确认的独立缺口；没有猜测性生产代码修改或重复测试。Go CI 与备用 Runner 的重试仍在步骤启动前失败，无 Go 测试输出或 coverage profile。


## 增量计划 2026-12-18-10：Parser Token 契约与混合嵌套边界

归档：`docs/plans/2026-12-18-parser-coverage-increment-10.md`

| 编号 | 工作项 | 状态 |
| --- | --- | --- |
| P10-01 | 核对 main HEAD / Actions | 已完成 |
| P10-02 | Token Kind / payload 类型契约 | 已完成（静态） |
| P10-03 | 普通复合对象与 BOS / Homogeneous Array 混合嵌套 | 已完成（静态） |
| P10-04 | cursor / depth 错误恢复 | 已完成（静态） |
| P10-05 | EOF / trailing Token 边界 | 已完成（静态） |
| P10-06 | 对照集中测试、避免重复用例 | 已完成 |
| P10-07 | 重试 Go CI / 备用 Runner | 已完成（重试仍在启动前失败） |
| P10-08 | 真实 Go 测试与 coverage profile | 未完成 |
| P10-09 | 按 profile 验收 Lexer / Parser 100% | 未完成 |
| P10-10 | 归档计划、状态、日志 | 已完成 |

本轮静态审查未发现可确认的独立语句缺口；没有猜测性生产代码修改或重复测试。Go CI 与备用 Runner 重试均无执行步骤，未产生测试输出或 coverage profile。


## 增量计划 2026-12-18-11：源码位置与字节推进交叉边界

归档：`docs/plans/2026-12-18-parser-coverage-increment-11.md`

| 编号 | 工作项 | 状态 |
| --- | --- | --- |
| P11-01 | 核对 main HEAD / Actions | 已完成 |
| P11-02 | advance / advanceN / advanceOpaque 状态转换 | 已完成（静态） |
| P11-03 | Token Text / Start / End 字节区间 | 已完成（静态） |
| P11-04 | Lexer Token span → Parser AST | 已完成（静态） |
| P11-05 | 对照交叉边界测试、避免重复 | 已完成 |
| P11-06 | 重试 Go CI / Runner Diagnostic | 已完成（Go CI 启动前失败；诊断 Runner 排队） |
| P11-07 | 真实 Go 测试与 coverage profile | 未完成 |
| P11-08 | 按 profile 验收 Lexer / Parser 100% | 未完成 |
| P11-09 | 归档计划、状态、日志 | 已完成 |

本轮交叉审查未发现可确认的独立语句缺口；没有猜测性生产代码修改或重复测试。Go CI 无执行步骤，备用诊断 Runner 查询时仍排队。


## 增量计划 2026-12-18-12：Parser Parse 生命周期与输入快照

归档：`docs/plans/2026-12-18-parser-coverage-increment-12.md`

- P12-01 至 P12-05：已完成（静态审计与现有测试对照）。
- P12-06：未完成，等待可执行 Go Runner；必须取得 gofmt、`go test ./...` 与 Race 的真实输出。
- P12-07：未完成；Lexer / Parser 独立 coverprofile 尚未生成。
- P12-08：未完成；按真实 profile 定向补测，两个模块分别达到 100.0% 才验收。
- P12-09：已完成；状态、日志与本增量计划同步归档。

本轮确认现有 Parser 集中测试已覆盖 Parse 成功/失败缓存、并发调用和输入快照隔离；没有可证实的新缺口，不堆叠重复测试。测试仍集中于 `lexer/lexer_test.go` 与 `parser/parser_test.go`。

- P12-10 | 清理 CI 文档路径触发，避免仅归档计划时反复创建无效 Job | 已完成 | push / pull_request 的 paths 不再包含 `docs/**`；Go 源码、模块和 workflow 变更仍触发 CI。


## 增量计划 2026-12-18-13：Lexer 二进制扫描与对象序列解码

归档：`docs/plans/2026-12-18-parser-coverage-increment-13.md`

- P13-01 至 P13-06：已完成（源码与集中测试静态交叉审查）。
- P13-07：未完成；容器 Go 1.23.2 可用，但 GitHub checkout 因 DNS 失败，当前环境无项目源码。
- P13-08：未完成；Lexer coverprofile 尚未生成，不能宣称 100%。
- P13-09：已完成。
- 本轮审查 standalone binary token、BOS header/record/string/name/array reference、系统名称 resolver 和 opaque CRLF 边界；现有 `lexer/lexer_test.go` 已覆盖对应矩阵，未发现可证实的独立缺口，不新增重复测试文件。


## 增量计划 2026-12-18-14：Lexer 文本语法、转义与 Token 边界

归档：`docs/plans/2026-12-18-parser-coverage-increment-14.md`

- P14-01 至 P14-08：已完成（源码与集中测试静态交叉审查）。
- P14-09：未完成；容器 Go 1.23.2 可用，但 GitHub DNS 无法解析，仓库 checkout 失败。
- P14-10：未完成；Lexer / Parser 独立 coverprofile 未生成，100% 未验收。
- P14-11：已完成。
- 本轮核对 Lexer delimiter/comment、Name 解码、String 转义、Hex、ASCII85、numeric grammar，并交叉核对 Parser atom payload / execution 属性测试。未发现可确认的独立缺口，不做重复测试或猜测性生产代码修改。


## 增量计划 2026-12-18-15：Parser BOS 编码名称属性测试夹具修复

归档：`docs/plans/2026-12-18-parser-coverage-increment-15.md`

- P15-01 至 P15-05：已完成（静态审查及测试夹具修复）。
- P15-06：未完成；Go CI #1401 和 Runner Diagnostic #682 均在 steps 启动前失败，steps/logs 均为空。
- P15-07：未完成；Parser / Lexer coverprofile 未生成，100% 未验收。
- P15-08：已完成。
- 修复 `parser/parser_test.go` 中三条 EncodedSystemName 测试夹具，补齐 BOS sentinel `Length: ^uint16(0)`。生产代码未修改；没有实际测试通过证据。


## 增量计划 2026-12-18-16：Parser AST 与 Token Stream 边界复核

归档：`docs/plans/2026-12-18-parser-coverage-increment-16.md`

- P16-01 至 P16-06、P16-08：已完成（静态审查及 CI 重试）。
- P16-07：未完成；Go CI 重试仍在步骤启动前失败，Diagnostic 重试尚未取得步骤结果。
- 本轮核对 AST 分类、执行属性、EOF / trailing tokens、复合节点回滚、深度恢复及 BOS / homogeneous array payload；未发现可证明的新缺口，未新增重复测试或生产代码变更。
- Lexer / Parser coverage 未测量，100% 未验收。


## 增量计划 2026-12-18-17：Parser 分支实现与错误恢复复核

归档：`docs/plans/2026-12-18-parser-coverage-increment-17.md`

- P17-01 至 P17-06、P17-08：已完成（源码/测试逐分支静态映射及归档）。
- P17-07：未完成；无可用 checkout / runner steps / logs，Parser 与 Lexer coverprofile 未生成。
- 本轮核对 Parse 主循环、Atom dispatch、Composite/Dictionary 入口与 defer 回滚、BOS 对象物化和 atom payload 验证；现有集中测试已有对应边界矩阵，未发现可证明的新缺口。
- 未改动生产代码或测试文件；100% coverage 未测量、未验收。


## 增量计划 2026-12-18-18：CI 独立质量检查与覆盖率诊断

归档：`docs/plans/2026-12-18-parser-coverage-increment-18.md`

- P18-01 至 P18-05、P18-07：已完成（CI 顺序审查、Fuzz target 名称核对、workflow 修改和回读）。
- P18-06：未完成；尚未取得可用 workflow run / job steps / coverage artifact。
- 修正 coverage gate 失败会默认跳过后续 Race / Fuzz / Vet 的问题：为 checkout、setup-go 增加 ID，五项独立质量检查使用 `always()`，并要求 checkout / setup-go 成功。
- 不降低 100% coverage gate；本轮未执行 Go 测试，Lexer / Parser coverprofile 未生成。
- Workflow 修改提交：`3825b4a78475c1dacc1d45e71022a54f5bb30a48`。


## 增量计划 2026-12-18-19：Lexer 主扫描路径与词法边界复核

归档：`docs/plans/2026-12-18-parser-coverage-increment-19.md`

- P19-01 至 P19-05、P19-07：已完成（Lexer 主扫描器与集中测试逐函数静态映射及归档）。
- P19-06：进行中；Go CI #1402 Job 重试后已排队，尚无 steps / logs / artifact。
- 核对 Next / All、Word / Name、String / Hex / ASCII85 与数字语法范围；现有 lexer/lexer_test.go 已有主要正反边界用例，未发现可证实的新漏测分支。
- 未新增重复测试或生产代码改动；Lexer / Parser coverage profile 未生成，100% 未验收。


## 增量计划 2026-12-18-20：二进制 Token 扫描器入口状态防护

归档：`docs/plans/2026-12-18-parser-coverage-increment-20.md`

- P20-01 至 P20-04、P20-06：已完成。
- P20-05：未完成；尚无可用 Go 测试 / CI coverage 证据。
- 修复 `scanBinary` 在读取 introducer 前未检查非法负偏移的问题；将负偏移与超出输入长度用例并入现有 `TestScanBinaryEntryGuards`，保持测试文件按模块集中。
- 本轮仅完成 GitHub 文件回读验证，未声称 Go 测试通过；Lexer / Parser 100% coverage 仍未验收。


## 增量计划 2026-12-18-21：BOS 对象记录与引用范围审计

归档：`docs/plans/2026-12-18-parser-coverage-increment-21.md`

- P21-01 至 P21-06、P21-08：已完成（静态逐分支映射；未发现新的独立漏测分支）。
- P21-07：未完成；CI #1405 job 没有 steps / logs，artifacts 为空。
- 已核对 header 长度、对象记录对齐与部分记录、name/string 偏移、共享数据、数组引用范围、对象字段约束及 system-name uint32 索引。
- 本轮未新增测试或生产代码；coverage profile 未生成，Lexer / Parser 100% 未验收。

## 增量计划 2026-12-18-22：Parser slice-clone fallback 路径

归档：`docs/plans/2026-12-18-parser-coverage-increment-22.md`

- P22-01 至 P22-03、P22-05：已完成。
- P22-04：未完成；必须由真实 Go Runner 执行 Parser / 全量测试并产出独立 coverprofile。
- 在 `parser/parser_test.go` 增加 `TestCloneTokenValueWithoutSliceRegionRegistry`，覆盖 `cloneTokenValueWithSeen` 在 nil slice-region registry 下的 `[]any`、嵌套 `[]byte` 和直接 `[]byte` 复制路径。
- 未修改生产解析逻辑；测试仍集中在原模块文件。Lexer / Parser 100% 仍未测量、未验收。

## 增量计划 2026-12-18-23：Parser slice-clone capacity-tail 覆盖

归档：`docs/plans/2026-12-18-parser-coverage-increment-23.md`

- P23-01 至 P23-04、P23-06：已完成。
- P23-05：未完成；Go Runner 尚不可用，Parser / 全量测试及独立 coverprofile 待执行。
- 扩展 `TestCloneTokenValueWithoutSliceRegionRegistry`，新增 `[]any` 与 `[]byte` 的 len 小于 cap 场景，验证隐藏 capacity tail 的内容保留和底层存储隔离。
- 不修改生产代码，不拆分测试文件。Lexer / Parser 100% 仍未测量、未验收。

## 增量计划 2026-12-18-24：Parser nil / empty slice-clone fallback

归档：`docs/plans/2026-12-18-parser-coverage-increment-24.md`

- P24-01 至 P24-04、P24-06：已完成。
- P24-05：未完成；等待真实 Go Runner 执行全量测试和独立 coverprofile。
- 扩展既有 `TestCloneTokenValueWithoutSliceRegionRegistry`，覆盖 typed-nil binary sequence / `[]any` / `[]byte`，以及非 nil、零容量的两类 slice。
- 不修改生产代码，不新增测试文件；Lexer / Parser 100% 仍未测量、未验收。

## 增量计划 2026-12-18-25：Parser binary-sequence fallback graph clone

归档：`docs/plans/2026-12-18-parser-coverage-increment-25.md`

- P25-01 至 P25-05、P25-07：已完成。
- P25-06：未完成；需真实 Go Runner 执行 Parser / 全量测试并生成 coverprofile。
- 在既有 `TestCloneTokenValueWithoutSliceRegionRegistry` 中增加 BinaryObjectSequence fallback 图克隆场景：覆盖共享 clone identity、Objects 容量尾部记录、嵌套 byte payload 隔离及递归回指。
- 不改生产代码、不新增测试文件。Lexer / Parser 100% 仍未测量、未验收。

## 增量计划 2026-12-18-26：Lexer token-span fuzz

归档：`docs/plans/2026-12-18-parser-coverage-increment-26.md`

- L26-01 至 L26-05、L26-07：已完成。
- L26-06：未完成；需要实际执行 Lexer / Parser 测试、fuzz campaign 并生成 coverprofile。
- 在现有 `lexer/lexer_test.go` 增加 fuzz target，验证任意输入下 token span 单调且在输入范围内、Token.Text 与原始字节完全一致、EOF 位置稳定，以及扫描器在有限步数内终止。
- 不新增测试文件、不修改生产代码。100% 覆盖率仍未测量、未验收。

## 增量计划 2026-12-18-27：Binary Object Sequence decoder fuzz

归档：`docs/plans/2026-12-18-parser-coverage-increment-27.md`

- B27-01 至 B27-05、B27-07：已完成。
- B27-06：未完成；需执行 Lexer / Parser 测试、decoder fuzz campaign 并生成 coverprofile。
- 在既有 `lexer/lexer_test.go` 中直接 fuzz `decodeBinaryObjectSequence`，检查输入元数据 / endian 组合以及成功结果中的对象数量和数组引用范围。
- 不新增测试文件、不修改生产代码。100% 语句覆盖率仍未测量、未验收。

## 增量计划 2026-12-18-28：Parser AST composite-depth fuzz invariant

归档：`docs/plans/2026-12-18-parser-coverage-increment-28.md`

- P28-01 至 P28-03、P28-05：已完成。
- P28-04：待执行 Parser tests / fuzz 与 Lexer、Parser coverprofile。
- 强化现有 `FuzzParserArbitraryTokenStreams`：成功解析后校验 AST composite nesting 不超过本次 fuzz 配置的 maxDepth；Atom 节点不增加 composite depth。
- 继续复用 `parser/parser_test.go`，不新增测试文件。100% 语句覆盖率仍未测量、未验收。

## 增量计划 2026-12-18-29：PostScript name escape decoder fuzz

归档：`docs/plans/2026-12-18-parser-coverage-increment-29.md`

- L29-01 至 L29-04、L29-06：已完成。
- L29-05：待执行 Lexer / Parser 测试、name decoder fuzz campaign 并生成 coverprofile。
- 在既有 `lexer/lexer_test.go` 中新增直接针对 `decodeName` 的 fuzz target，以独立参考实现核对普通字节与 `#xx` 转义；截断和非十六进制转义必须报错。
- 不新增测试文件、不修改生产代码。100% 语句覆盖率仍未测量、未验收。

## 增量计划 2026-12-18-30：PostScript numeric grammar classification fuzz

归档：`docs/plans/2026-12-18-parser-coverage-increment-30.md`

- L30-01 至 L30-05、L30-07：已完成。
- L30-06：待执行 Lexer / Parser 测试、numeric grammar fuzz campaign 并生成 coverprofile。
- 在既有 `lexer/lexer_test.go` 增加独立数字语法 oracle，核对 radix integer、signed decimal integer、decimal real 的词法分类与转换一致性。
- 不新增测试文件、不修改生产代码。100% 语句覆盖率仍未测量、未验收。

## 增量计划 2026-12-18-31：ASCII85 任意负载往返 Fuzz

归档：`docs/plans/2026-12-18-parser-coverage-increment-31.md`

- L31-01 至 L31-05、L31-07：已完成。
- L31-06：待执行 Lexer / Parser 测试、ASCII85 fuzz campaign 并生成 coverprofile。
- 在既有 `lexer/lexer_test.go` 增加任意二进制负载往返测试，并穿插 PostScript 全部空白字节，核对解码内容、Token.Text 和 EOF 边界。
- 不新增测试文件、不修改生产代码。100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-32：ASCII85 PostScript 空白字符纠正

归档：`docs/plans/2026-12-18-parser-coverage-increment-32.md`

- L32-01 至 L32-04、L32-06：已完成（规范交叉审计、测试修正、集中回归用例与滚动计划归档）。
- L32-05：未完成；需真实执行 Lexer tests、fuzz seeds 并生成 Lexer coverprofile。
- 修正增量 31 将 VT 误列为 PostScript whitespace 的问题。合法集合为 NUL、HT、LF、FF、CR、Space；生产 `isWhite` 已正确实现，不修改生产逻辑。
- 在 `lexer/lexer_test.go` 修正 ASCII85 fuzz whitespace 列表，并增加 VT 必须被拒绝的回归断言；不新增测试文件。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- L32-05 执行结果：Go CI #1418（Run `50253933619`）与 Runner Diagnostic #825（Run `50253933625`）均在分配 Runner 前失败，Jobs API 为 `runner_id=0`、`steps=[]`；没有 Go 命令执行证据。该失败不归因于源码，测试和 coverprofile 继续待执行。


## 增量计划 2026-12-18-33：Parser 复合对象深度预算矩阵

归档：`docs/plans/2026-12-18-parser-coverage-increment-33.md`

- P33-01 至 P33-05、P33-07：已完成（静态核对、数组/过程/字典三类父节点回归用例、测试集中和计划归档）。
- P33-06：待执行；需 Go Runner 执行 Parser tests 并生成独立 coverprofile。
- 扩展 `TestParseHomogeneousArrayHonorsEnclosingCompositeDepth`，统一验证 Homogeneous Number Array 嵌入数组、过程和字典时均消耗一层复合深度预算：maxDepth=1 拒绝，maxDepth=2 接受。
- 不修改生产代码、不新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- P33 测试字面量格式已规范化（提交 `dccd089d9a155a5ba62380fc8cf937b86b0a4ca9`）。Runner Diagnostic #837 在 Runner 分配前失败（`runner_id=0`、`steps=[]`）；Go CI #1420 最近一次查询仍排队中，尚无测试结果。


## 增量计划 2026-12-18-34：Parser BOS 元数据边界矩阵

归档：docs/plans/2026-12-18-parser-coverage-increment-34.md

- P34-01 至 P34-05、P34-07：已完成（静态审计、实数 scale=31 接受用例、保留对象类型 7/8 拒绝用例、测试集中和计划归档）。
- P34-06：待执行；需真实 Go Runner 执行 Parser tests 并生成 coverprofile。
- 在现有 parser/parser_test.go 中增加 Type 2 Length=31 的最大合法 scale 接受断言，并将 BOS 不支持对象类型的拒绝测试明确覆盖 Type 7、Type 8。
- 不修改生产代码、不新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- P34-06 验证结果：Go CI #1421（Run 50254562537）在 Runner 分配前失败，Jobs API 为 runner_id=0、steps=[]；没有执行 checkout、Go test 或 coverage。继续标记 Pending，不归因于源码。


## 增量计划 2026-12-18-35：BOS 空引用尾边界与 Fuzz 种子

归档：docs/plans/2026-12-18-parser-coverage-increment-35.md

- P35-01 至 P35-06、P35-08：已完成（引用区间静态审计、合法尾部空区间接受测试、普通子数组/自引用/尾部空区间 Fuzz 种子、测试集中和计划归档）。
- P35-07：待执行；需实际运行 Parser tests、Fuzz seeds 并生成 coverprofile。
- BOS 数组引用采用半开区间；Offset 等于对象数量且 Length 为 0 应被接受，Offset 大于对象数量仍应拒绝。
- 在既有 parser/parser_test.go 新增直接接受测试，并为 FuzzParserArbitraryTokenStreams 增加 selector 161、172、62 三个可达种子；不新增测试文件、不修改生产代码。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- P35-07 验证结果：Go CI #1422（Run 50254909268）在 Runner 分配前失败，Jobs API 为 runner_id=0、steps=[]；未执行 checkout、Go tests、Fuzz seeds 或 coverage。保持 Pending，不归因于源码。


## 增量计划 2026-12-18-36：Atom payload helper 非原子 Token 矩阵

归档：docs/plans/2026-12-18-parser-coverage-increment-36.md

- P36-01 至 P36-04、P36-06：已完成（确认 helper 职责、覆盖 EOF/Illegal/各复合分隔符/BOS/Homogeneous Number Array/未知 kind、测试集中和计划归档）。
- P36-05：待执行；需真实运行 Parser tests 并生成 coverprofile。
- validateAtomPayload 只校验原子 Token payload；结构及未知 kind 由 parseObject 分发/拒绝。本轮不修改生产代码、不新增测试文件。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-37：原子 payload 错误游标不前进矩阵

归档：docs/plans/2026-12-18-parser-coverage-increment-37.md

- P37-01 至 P37-05、P37-07：已完成（审计 parseObject 校验顺序、十类原子 Token 畸形 payload、错误位置与游标不前进断言、测试集中和计划归档）。
- P37-06：待执行；需实际运行 Parser tests 并生成 coverprofile。
- 新增 TestParseObjectPreservesCursorOnInvalidAtomicPayloads，覆盖 Integer/Real/Name/LiteralName/ImmediatelyEvaluatedName/String/Boolean/EncodedName/Null/Mark；逐项检查 SyntaxError.Position 和 Parser.pos。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-38：BOS UTF-8 字节长度语义

归档：docs/plans/2026-12-18-parser-coverage-increment-38.md

- P38-01 至 P38-05、P38-07：已完成（审计 Type 3/5/6 长度校验、增加多字节 UTF-8 正反向矩阵、断言 AST 保留原始字符串、测试集中与计划归档）。
- P38-06：待执行；需实际运行 Parser tests 并生成 coverprofile。
- 新增 TestBinaryObjectNodeUsesByteLengthForUTF8PayloadMetadata，覆盖 Name、ImmediatelyEvaluatedName、String；正确 UTF-8 字节长度接受，错误的字符数长度拒绝。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-39：BOS 对象记录按可达性校验

归档：docs/plans/2026-12-18-parser-coverage-increment-39.md

- P39-01 至 P39-05、P39-07：已完成（审计 TopLevelCount 与引用物化路径、增加未引用/已引用非法尾记录配对测试、验证顶层 AST 边界、测试集中和计划归档）。
- P39-06：待执行；需实际运行 Parser tests 并生成 coverprofile。
- 新增 TestParseBinaryObjectSequenceValidatesOnlyMaterializedRecords：未引用的 Type 7 尾记录不应污染顶层解析；通过数组引用到达的 Type 7 记录必须报错，且不返回部分 Program。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-40：BOS 空名称载荷边界

归档：docs/plans/2026-12-18-parser-coverage-increment-40.md

- P40-01 至 P40-05、P40-07：已完成（审计 Type 3/6 长度覆盖、增加空普通名称/已解析系统名称/未解析编码系统名称矩阵、测试集中、计划归档）。
- P40-06：待执行；需实际运行 Parser tests 并生成 coverprofile。
- 新增 TestBinaryObjectNodeAcceptsEmptyNamePayloadBoundaries，覆盖 Type 3、Type 6 的零字节名称以及 0xffff 系统名称长度哨兵路径。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-41：Lexer 超大 Radix Base 边界

归档：docs/plans/2026-12-18-lexer-coverage-increment-41.md

- P41-01 至 P41-05、P41-07：已完成（审计 radix grammar 既有边界，覆盖 base 前缀超出 host int 的 Atoi 错误分支、parseNumber 拒绝、Next 回退 Name，测试集中并归档计划）。
- P41-06：待执行；需实际运行 Lexer tests 并生成 coverprofile。
- 扩展 lexer/lexer_test.go 中 TestNumericSyntaxHelpers、TestParseNumberRadixAndDecimalConversionBoundaries、TestLexNumericValuesOutsideImplementationRange 的 fallback 用例；无新增测试文件、无生产代码改动。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-42：BOS 递归物化源位置不变量

归档：docs/plans/2026-12-18-parser-coverage-increment-42.md

- P42-01 至 P42-04、P42-06：已完成（审计 binaryObjectNode 递归传递 source span 的路径；新增嵌套 BOS array / atom 的源位置回归；分别验证外层 executable 与内层 literal 属性；复用 parser/parser_test.go 并归档）。
- P42-05：待执行；需实际运行 Parser tests 并生成 coverprofile。
- 新增 TestParseBinaryObjectSequencePreservesSourceSpanAcrossMaterializedGraph：检查递归物化的外层数组、内层数组和叶子整数都保留根 BOS Token 的 Start / End；同时断言数组执行属性不串扰。
- 仅修改 parser/parser_test.go 和开发文档，无新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-43：BOS 物化失败时 Parser 游标不前进

归档：docs/plans/2026-12-18-parser-coverage-increment-43.md

- P43-01 至 P43-06、P43-08：已完成（审计 parseObject 的 BOS 游标提交点；覆盖后续顶层对象错误、嵌套引用对象错误、后续顶层数组引用错误；断言 SyntaxError 类型与 BOS 起始位置；测试集中并归档）。
- P43-07：待执行；需实际运行 Parser tests 并生成 coverprofile。
- 新增 TestParseBinaryObjectSequencePreservesCursorOnMaterializationFailure：三组用例验证 BOS 任一物化阶段失败都不会消费当前 token。
- 仅修改 parser/parser_test.go 和开发文档，无新增测试文件、无生产代码改动。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-44：嵌套复合对象解析失败时游标回滚

归档：docs/plans/2026-12-18-parser-coverage-increment-44.md

- P44-01 至 P44-07、P44-09：已完成（审计 parseComposite / parseDictionary 的错误回滚；成功时断言游标消费全部输入；直接及嵌套子节点错误时断言回滚至起始位置；保留 depth 恢复断言；测试集中并归档）。
- P44-08：待执行；需实际运行 Parser tests 并生成 coverprofile。
- 扩展 TestCompositeDepthIsRestoredAfterEveryExit，增加嵌套数组与嵌套字典子节点失败用例，并对成功/失败路径统一断言游标位置。
- 仅修改 parser/parser_test.go 与开发文档，无新增测试文件、无生产代码改动。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-45：Parser EOF 后禁止尾随 Token

归档：docs/plans/2026-12-18-parser-coverage-increment-45.md

- P45-01 至 P45-05、P45-07：已完成（审计 parse() EOF 处理；确认缺失 EOF 已有测试；新增 EOF 后尾随 Token 回归；断言错误消息、EOF 源位置与 nil Program；测试集中并归档）。
- P45-06：待执行；需实际运行 Parser tests 并生成 coverprofile。
- 新增 TestParseRejectsTokensAfterEOFAtEOFPosition：输入包含有效整数、EOF、额外整数，要求解析失败，错误定位 EOF token，而非尾随 token。
- 仅修改 parser/parser_test.go 与开发文档，无新增测试文件、无生产代码改动。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-46：EOF 后游标与缓存错误不变量

归档：docs/plans/2026-12-18-parser-coverage-increment-46.md

- P46-01 至 P46-06、P46-08：已完成。强化 TestParseRejectsTokensAfterEOFAtEOFPosition：EOF 与尾随 Token 使用不同源位置；断言错误定位 EOF、游标停在 EOF 之后（index 2）；再次调用 Parse 返回同一个缓存错误对象，且游标不再变化。
- P46-07：待执行；需要实际运行 Parser tests 并生成 coverprofile。
- 仅扩展 parser/parser_test.go，无新增测试文件、无生产代码改动。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-47：成功 Parse 缓存游标不变量

归档：docs/plans/2026-12-18-parser-coverage-increment-47.md

- P47-01 至 P47-05、P47-07：已完成。强化 TestParseConcurrentCallsShareCachedResult：并发成功解析后断言游标到达 Token 流末尾；再次顺序调用 Parse，断言返回同一个 Program 指针且游标保持不变。
- P47-06：待执行；需要实际运行 Parser tests 并生成 coverprofile。
- 仅扩展 parser/parser_test.go，无新增测试文件、无生产代码改动。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-48：Parser Token 快照隔离

归档：docs/plans/2026-12-18-parser-coverage-increment-48.md

- P48-01 至 P48-05、P48-07：已完成。新增 TestNewDetachesTokenSliceAndTokenMetadata，在 New 后修改调用方原始 Token 切片中的 Kind、Text、Value、Start、End，并替换 EOF 条目；验证 Parse 仍基于构造时快照生成原始整数 AST 节点及准确源位置。
- P48-06：待执行；需要实际运行 Parser tests 并生成 coverprofile。
- 仅扩展 parser/parser_test.go，无新增测试文件、无生产代码改动。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-49：Parser 前置条件失败状态不变性

归档：docs/plans/2026-12-18-parser-coverage-increment-49.md

- P49-01 至 P49-04、P49-06：已完成。扩展 TestParseCompositePreconditionErrors 与 TestParseDictionaryPreconditionErrors，对所有非 nil Parser 的前置条件失败统一断言游标保持 0、嵌套深度保持调用前值；覆盖空 token 流、错误节点/分隔符、错误起始 token 和深度限制。
- P49-05：待执行；需要实际运行 Parser tests 并采集覆盖率。
- 仅扩展 parser/parser_test.go，无新增测试文件、无生产代码改动。覆盖率仍未测量。


## 增量计划 2026-12-18-50：Parser 游标与结束位置辅助函数边界

归档：docs/plans/2026-12-18-parser-coverage-increment-50.md

- P50-01 至 P50-05、P50-07：已完成。新增 TestParserCurrentAndEndPositionBoundaries，覆盖 current() 的 nil receiver、负游标、有效 Token、EOF、末尾和越界游标；覆盖 endPosition() 取当前 Token 起点、回退到最后 Token 终点、空流返回零位置；并验证辅助函数不修改游标。
- P50-06：待执行；需要实际运行 Parser tests 并采集覆盖率。
- 仅扩展 parser/parser_test.go，无新增测试文件、无生产代码改动。覆盖率仍未测量。


## 增量计划 2026-12-18-51：Lexer 纯空白/注释输入 EOF 位置

归档：docs/plans/2026-12-18-lexer-coverage-increment-51.md

- L51-01 至 L51-05、L51-07：已完成。新增 TestLexAllTriviaReturnsSingleEOFAtFinalPosition，覆盖空输入、仅空白、注释直到 EOF、CRLF 注释结束、Form Feed 注释结束；逐项验证 All() 仅返回一个 EOF，且 Start / End 均精确等于最终位置。
- L51-06：待执行；需要实际运行 Lexer tests 并采集覆盖率。
- 仅扩展 lexer/lexer_test.go，无新增测试文件、无生产代码改动。覆盖率仍未测量。


## 增量计划 2026-12-18-52：Lexer opaque CR 后非 LF 延续状态

归档：docs/plans/2026-12-18-lexer-coverage-increment-52.md

- L52-01 至 L52-05、L52-07：已完成；审计 advanceOpaque / advance 的 pendingCR 状态，增加非 LF 延续路径回归，覆盖普通 advance 与 opaque advance，并验证随后 LF 正常开始下一行；测试集中在 lexer/lexer_test.go。
- L52-06：待执行；需要真实运行 Lexer tests 并采集 coverprofile。
- 本轮仅修改 Lexer 测试与开发文档，无生产代码改动、无新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-53：Parser payload graph discovery guards

归档：docs/plans/2026-12-18-parser-coverage-increment-53.md

- P53-01 至 P53-06、P53-08：已完成；覆盖 prepareTokenSliceClones 对 nil / 零容量切片、nil BOS、nil Objects、BOS 自引用及空根输入的发现保护；测试集中在 parser/parser_test.go。
- P53-07：待执行；需要真实运行 Parser tests 并采集 coverprofile。
- 本轮仅增加 Parser 测试与计划文档，无生产代码改动、无新增测试文件。100% 语句覆盖率仍未测量、未验收。


## 增量计划 2026-12-18-54：Parser empty BOS object-table semantics

归档：docs/plans/2026-12-18-parser-coverage-increment-54.md

- P54-01 至 P54-03、P54-05：已完成；明确区分 nil `BinaryObjectSequence.Objects` 与已分配但为空的对象表，验证克隆后保持非 nil 且 len/cap 为 0；测试集中在 parser/parser_test.go。
- P54-04：待执行；需要真实运行 Parser tests 并采集 coverprofile。
- 本轮仅增加测试与计划文档，无生产代码改动、无新增测试文件。100% 语句覆盖率仍未验收。


## 增量计划 2026-12-18-55：Parser zero-length BOS capacity-tail cloning

归档：docs/plans/2026-12-18-parser-coverage-increment-55.md

- P55-01 至 P55-05、P55-07：已完成；覆盖 Objects len=0/cap=1 时隐藏容量尾部对象记录及其可变 byte payload 的深拷贝隔离；测试集中在 parser/parser_test.go。
- P55-06：待执行；需要真实运行 Parser tests 并采集 coverprofile。
- 本轮仅增加测试与计划文档，无生产代码改动、无新增测试文件。100% 语句覆盖率仍未验收。


## 增量计划 2026-12-18-56：Parser empty byte payload in zero-length BOS tail

归档：docs/plans/2026-12-18-parser-coverage-increment-56.md

- P56-01 至 P56-06、P56-08：已完成；补充 BOS Objects len=0/cap=1 的隐藏对象记录中，非 nil、len=0、cap>0 的 []byte payload 克隆语义，验证容量保留、底层存储隔离及双向修改隔离；测试集中在 parser/parser_test.go。
- P56-07：待执行；需要真实运行 Parser tests 并采集 coverprofile。
- 本轮仅增加测试与计划文档，无生产代码改动、无新增测试文件。100% 语句覆盖率仍未验收。


## 增量计划 2026-12-18-57：Parser interior empty slice views

归档：docs/plans/2026-12-18-parser-coverage-increment-57.md

- P57-01 至 P57-06、P57-08：已完成；补充发现顺序为 interior empty view 在前、wider view 在后的 []any / []byte 重叠切片场景，验证 len=0、cap>0 的偏移、共享克隆底层存储和源数据隔离；测试集中在 parser/parser_test.go。
- P57-07：待执行；需要真实运行 Parser tests 并采集 coverprofile。
- 本轮仅增加测试与计划文档，无生产代码改动、无新增测试文件。100% 语句覆盖率仍未验收。


## 增量计划 2026-12-18-58：Parser 传递重叠切片视图合并

归档：`docs/plans/2026-12-18-parser-coverage-increment-58.md`

- P58-01：已完成；审计 `prepareTokenSliceClones` 对排序后重叠视图的区域扩展与复制逻辑。
- P58-02：已完成；强化既有 `parser/parser_test.go` 中 `TestCloneTokenValueMergesTransitiveOverlappingSliceRegions`，覆盖 []any / []byte 三段视图传递重叠及连续扩展 region。
- P58-03：已完成；断言克隆容量、跨视图偏移别名关系、克隆内部写入可见性及源数据隔离。
- P58-04：待执行；需要运行 Parser 测试并生成真实 coverprofile。
- P58-05：待执行；取得实际覆盖率后更新未覆盖语句清单；100% 目标未验收。
- 不修改生产代码，不新增测试文件；同模块测试继续集中在 `parser/parser_test.go`。


## 增量计划 2026-12-18-59：Parser []any 跨 BOS 对象图共享身份

归档：`docs/plans/2026-12-18-parser-coverage-increment-59.md`

- P59-01 至 P59-03：已完成；对照已有 []byte 跨 BinaryObjectSequence 共享测试，补齐 []any 对应路径，验证顶层 Token payload 与 BOS Objects 嵌套 payload 克隆后仍共享同一 backing，且容量尾部别名和源数据隔离成立。
- P59-04：待执行；需要实际运行 Parser tests 并生成 coverprofile。
- P59-05：待执行；依据真实覆盖率报告更新未覆盖语句清单。
- 测试集中在 `parser/parser_test.go`；无生产代码改动、无新增测试文件。100% 目标未验收。


## 增量计划 2026-12-18-60：Parser 跨 Token 的 []any / BOS 共享身份

归档：`docs/plans/2026-12-18-parser-coverage-increment-60.md`

- P60-01 至 P60-03：已完成；审计 NewWithMaxDepth 的全 Token 图预扫描与共享克隆上下文，新增跨两个 Token 的 []any 顶层 payload / BOS 嵌套 payload 共享身份测试，验证 len/cap、底层别名、容量尾部和源数据隔离。
- P60-04：待执行；需要实际运行 Parser tests 并生成 coverprofile。
- P60-05：待执行；依据真实覆盖率报告更新未覆盖语句清单。
- 测试集中在 `parser/parser_test.go`；无生产代码改动、无新增测试文件。100% 目标未验收。

## 增量计划 2026-12-18-61：Parser 默认最大嵌套深度

归档：`docs/plans/2026-12-18-parser-coverage-increment-61.md`

- P61-01 至 P61-03：已完成；覆盖 NewWithMaxDepth 对 0、负数输入回退到 256，以及 New 默认使用 256。
- P61-04：待实际运行 Parser tests 并生成 coverprofile。
- P61-05：待依据真实覆盖率报告更新未覆盖语句清单。
- 测试集中在 `parser/parser_test.go`；无生产代码改动、无新增测试文件。100%目标未验收。

## 增量计划 2026-12-18-62：合并默认深度重复覆盖

归档：`docs/plans/2026-12-18-parser-coverage-increment-62.md`

- P62-01 至 P62-03：已完成；审计 Increment 61 与既有测试的重复，扩展既有行为边界矩阵覆盖 -256，并删除重复构造器断言。
- P62-04：待实际运行 Parser tests 并生成 coverprofile。
- P62-05：待依据真实覆盖率报告更新未覆盖语句清单。
- 测试仍集中于 `parser/parser_test.go`；无生产代码改动、无新增测试文件。100%目标未验收。

## 增量计划 2026-12-18-63：BOS 对象长度元数据校验

归档：`docs/plans/2026-12-18-parser-coverage-increment-63.md`

- P63-01 至 P63-03：已完成；审计 binaryObjectNode 元数据校验，新增 null/mark、integer、real scale、name、encoded-name sentinel、boolean、string 等非法长度元数据用例。
- P63-04：待实际运行 Parser tests 并生成 coverprofile。
- P63-05：待依据真实覆盖率报告更新未覆盖语句清单。
- 测试集中在 `parser/parser_test.go`；无生产代码改动、无新增测试文件。100%目标未验收。

## 增量计划 2026-12-18-64：合并重复的 BOS 元数据测试

归档：`docs/plans/2026-12-18-parser-coverage-increment-64.md`

- P64-01 至 P64-03：已完成；审计发现 Increment 63 的新测试与既有 TestBinaryObjectNodeRejectsInvalidLengthMetadata 重复，已删除重复函数，并在原测试矩阵中加入九类精确错误消息断言。
- P64-04：待实际运行 Parser tests 并生成 coverprofile。
- 本轮属于测试质量修正，不宣称覆盖率提升；无生产代码改动、无新增测试文件。

## 增量计划 2026-12-18-65：Parser 分支静态审计

归档：`docs/plans/2026-12-18-parser-coverage-increment-65.md`

- P65-01 至 P65-03：已完成；复核 token 分派、复合结构错误回滚与深度、BOS 对象/引用/循环、payload 图克隆和 Parse 缓存并发路径，对照集中测试文件确认已有对应测试。
- P65-04：待可用 Go runner 执行全量测试。
- P65-05：待生成 parser.cover，按真实未覆盖语句补测并验收 100.0%。
- 本轮不新增重复测试，不修改生产代码；静态对应不等同于语句覆盖率。

## 增量计划 2026-12-18-66：减少文档变更触发 Runner 诊断

归档：`docs/plans/2026-12-18-parser-coverage-increment-66.md`

- P66-01 至 P66-03：已完成；移除 `.github/workflows/runner-diagnostic.yml` 的 `docs/**` push / pull_request 触发条件，保留 Go 源码、模块文件、workflow 变更和手动触发。
- P66-04：待后续代码变更验证 Runner 能否启动并返回步骤。
- P66-05：待真实 go test 与 Lexer/Parser coverprofile。
- 本轮为 CI 触发噪声治理，不表示 Runner 分配问题已解决。


## 增量计划 2026-12-18-67：Lexer / Parser 覆盖率证据优先审计

归档：`docs/plans/2026-12-18-parser-coverage-increment-67.md`

- P67-01 至 P67-04：已完成；核对 main HEAD、模块测试文件布局，并对照 Parser / Lexer 实现与现有测试清单审计已有覆盖主题；避免重复堆积测试或无执行证据的生产逻辑改动。
- P67-05：待下一次代码变更确认 hosted Runner 是否实际分配并返回 steps；Runner 故障不阻塞源码推进。
- P67-06：待执行全量 Go tests、race、vet、fuzz 与 Lexer / Parser coverprofile。
- P67-07：待依据真实 coverprofile 补齐未覆盖语句，直至两个包均达到 100.0%。
- 本增量仅完成状态与测试清单审计，不宣称测试通过或覆盖率提升；测试仍集中在 `lexer/lexer_test.go`、`parser/parser_test.go`。


## 增量计划 2026-12-18-68：CI Runner 故障隔离

归档：`docs/plans/2026-12-18-parser-coverage-increment-68.md`

- P68-01 至 P68-05：已完成；检查 main 与 CI 配置，读取最新 Go CI / ubuntu-slim 诊断任务。两者均失败且 GitHub 返回 `steps: null`，说明失败发生在步骤执行前；不能归类为 Go 测试失败。复核测试仍集中于两个模块文件，不凭静态清单猜测覆盖率缺口。
- P68-06：待后续源码变更触发重试；Runner 故障不阻塞开发。
- P68-07：待 Runner 实际执行后跑全量测试、race、vet、fuzz 与覆盖率。
- P68-08：待基于真实 coverprofile 补齐 Lexer / Parser 未覆盖语句，分别达到 100.0%。
- 本轮不改 Go 源码、不新增测试文件；不宣称测试通过或覆盖率提升。


## 增量计划 2026-12-18-69：CI Runner 重试与执行证据

归档：`docs/plans/2026-12-18-parser-coverage-increment-69.md`

- P69-01 至 P69-05：已完成；对 Go CI run `50265443279` 与 ubuntu-slim 诊断 run `50265443372` 重试失败任务。第二次尝试仍均失败，job summary 的 `steps: null`，没有任何 shell / checkout / Go / test 步骤执行。保留现有 Lexer / Parser 集中测试布局，不凭空补测试。
- P69-06：待后续源码增量继续推进并再次触发验证；CI 故障不阻塞开发。
- P69-07：待 Runner 实际执行后收集全量测试、race、vet、fuzz 和覆盖率。
- P69-08：待依据真实未覆盖语句分别完成 Lexer / Parser 100.0% 覆盖验收。
- 本轮没有 Go 测试结果或 coverprofile；不宣称测试通过或覆盖率达标。


## 增量计划 2026-12-18-70：PostScript 源码端到端解析入口

归档：`docs/plans/2026-12-18-parser-coverage-increment-70.md`

- P70-01 至 P70-06：已完成；新增 `parser.ParseSource([]byte) (*Program, error)`，串联 Lexer 与结构化 Parser；在现有 `parser/parser_test.go` 增加端到端测试，覆盖有效嵌套源码、nil/空输入、词法错误原样返回、语法错误类型；README 中英文文档补充 API 用法与“仅解析、不执行”边界。没有新增测试文件或外部依赖。
- P70-07：待执行；本地 git clone 因无法解析 github.com 失败；Go CI run `50266600998` 与 Runner Diagnostic `50266601011` 均失败且没有 job steps，故 gofmt / tests / race / vet / fuzz 均未执行。
- P70-08：待真实 coverprofile；Lexer / Parser 100.0% 语句覆盖率未验收。
- API、测试与文档已提交；不得把 CI Runner 失败说成代码测试失败，也不得宣称测试通过。


## 增量计划 2026-12-18-71：支持系统名称解析器的源码入口

归档：`docs/plans/2026-12-18-parser-coverage-increment-71.md`

- P71-01 至 P71-06：已完成。新增 `parser.ParseSourceWithSystemNameResolver(source, resolver)`，让二进制 PostScript 的编码系统名称解析也可通过统一源码 API 完成；原 `ParseSource` 委托新 API 并使用 nil resolver，保持未解析名称的既有表示。将既有 `TestParseResolvedBOSSystemNamesEndToEnd` 改为调用公开 API，验证 Type 3 可执行名称与 Type 6 立即求值名称；README 中英文同步更新。无新增测试文件、无外部依赖。
- P71-07：待执行；Go CI `50266905188` 与 Runner Diagnostic `50266904926` 均失败且 job 无 steps，Go 测试、gofmt、race、vet、fuzz 未运行。
- P71-08：待真实 coverprofile；Lexer / Parser 100.0% 语句覆盖率未验收。


## 增量计划 2026-12-18-72：PostScript 对象模型转换层

归档：`docs/plans/2026-12-18-parser-coverage-increment-72.md`

- P72-01 至 P72-06：已完成。新增独立 `object` 包，提供 Kind / Object / Program 与 `object.Convert(*parser.Program)`。转换保留标量类型、名称字面量/可执行属性、复合对象层级、字典原始操作数顺序、源码位置和编码系统名称；校验 token payload / composite token，并限制递归深度，避免异常 AST 图导致无限递归。测试集中于新模块 `object/object_test.go`，覆盖标量和复合类型、属性、源码位置、编码名称、空程序、错误 payload、错误 composite token、null/mark 和循环 AST 防护。README 中英文说明对象模型及不执行语义。
- P72-07：待执行。Go CI `50267259545` 与 Runner Diagnostic `50267259472` 失败且 job 无 steps；本地 Go 测试、race、vet、fuzz、gofmt 及覆盖率未执行。
- P72-08：待真实 coverprofile；Lexer / Parser 100.0% 语句覆盖率未验收。
- 对象模型只建立结构转换边界；字典键值配对、名称查找、过程执行与 VM 语义仍待开发。


## 增量计划 2026-12-18-73：运行时有序字典容器

归档：`docs/plans/2026-12-18-parser-coverage-increment-73.md`

- P73-01 至 P73-06：已完成。在 `object/dictionary.go` 新增 Dictionary / Entry，支持固定容量、Get / Put / Delete、Len / Capacity 和有序 Entries 快照；覆盖已有键不改变插入顺序。对标量键执行类型与 payload 校验；当前拒绝复合对象键，因为对象模型尚未定义引用身份语义。测试集中追加到 `object/object_test.go`，覆盖容量、替换、查找、删除、快照隔离、nil receiver、非法键和名称类型区分。README 中英文同步更新。
- P73-07：待执行。Go CI `50267673292` 与 Runner Diagnostic `50267673343` 均失败且 steps 为 null，未执行 gofmt / go test / race / vet / fuzz。
- P73-08：待真实 coverprofile；Lexer / Parser 100.0% 语句覆盖率未验收。
- 当前字典仅提供数据结构与有限标量键相等规则，不代表完整 PLRM 字典操作符、访问控制或复合键引用身份语义。


## 增量计划 2026-12-18-74：运行时数组与字符串容器

归档：`docs/plans/2026-12-18-parser-coverage-increment-74.md`

- P74-01 至 P74-07：已完成。新增 `object/composite.go`，提供 Array、String 与 Access；实现索引读写、边界检查、长度、快照、区间视图和执行权限查询。访问属性包括 ReadWrite / ReadOnly / ExecuteOnly / NoAccess，权限只能收紧，不能重新开放。数组和字符串区间视图共享底层存储并继承源对象权限；Values / Bytes 返回独立快照。测试集中追加到 `object/object_test.go`，覆盖区间别名、快照、权限、字节长度、边界、空值和 nil receiver。README 已说明语义边界。
- P74-08：待执行。Go CI `50268305120` 与 Runner Diagnostic `50268305187` 均失败且 steps 为 null，未执行 gofmt / go test / race / vet / fuzz。
- P74-09：待真实 coverprofile；Lexer / Parser 100.0% 语句覆盖率未验收。
- 运行时容器尚未接入 PostScript 运算符分派或 VM 操作数栈；完整 PLRM 访问属性及运算符符合性仍待实现。


## 增量计划 2026-12-18-75：VM 栈与执行上下文基础设施

归档：`docs/plans/2026-12-18-parser-coverage-increment-75.md`

- P75-01 至 P75-06：已完成。新增独立 `vm` 包，提供有界 OperandStack（Push / Pop / Peek / At / Clear）、DictionaryStack（Push / Pop / Current / Lookup，按栈顶向下查找并支持内层遮蔽）和 ExecutionContext（独立栈状态、工作预算与 Tick）。新增栈上下溢、空字典栈、预算耗尽错误。测试集中在 `vm/vm_test.go`，README 中英文同步说明当前边界。
- P75-07：待执行。Go CI `50268679458`、Runner Diagnostic `50268679350` 已触发，归档时仍在排队；需继续检查 job steps 和最终结果。
- P75-08：待真实 coverprofile；Lexer / Parser 100.0% 语句覆盖率未验收。
- 尚未实现运算符分派、过程执行、名称求值、标准系统/用户字典初始化，以及解释循环中的预算记账接入。


## 增量计划 2026-12-18-76：核心运算符注册表

归档：`docs/plans/2026-12-18-parser-coverage-increment-76.md`

- P76-01 至 P76-07：已完成。新增 `vm/operator.go`，提供 OperatorFunc / OperatorRegistry、注册校验、重复注册保护和执行入口；标准注册表实现 dup / exch / pop / clear / add / sub / mul / div。已知运算符执行前扣减一次执行预算；整数加减乘使用精确大整数中间值，超出 int64 才提升为 Real；除法返回 Real。错误输入在验证完成前不修改操作数栈。测试追加到既有 `vm/vm_test.go`，README 已同步。
- P76-08：待执行。Go CI `50269113932` 与 Runner Diagnostic `50269113824` 均失败且 job `steps: null`；本地 clone 因无法解析 github.com 失败，尚无 gofmt / go test / race / vet / fuzz 结果。
- P76-09：待真实 coverprofile；Lexer / Parser 100.0% 语句覆盖率未验收。
- 可执行名称求值、过程执行、字典运算符及完整 PostScript 数值语义尚未实现。


## 增量计划 2026-12-18-77：VM 初步执行循环

归档：`docs/plans/2026-12-18-vm-execution-increment-77.md`

- P77-01 至 P77-06：已完成。新增有界 `ExecutionStack` 与 `Interpreter`；支持对象程序顺序执行、过程展开、可执行名称运算符分派、字典名称查找、字面名称保留及未定义名称错误。测试集中追加到 `vm/vm_test.go`，未创建新的 VM 测试文件。
- P77-07：待执行 gofmt、`go test ./...`、race、vet 与 fuzz；当前 GitHub 集成环境无法执行本地 Go 命令，不宣称测试通过。
- P77-08：待检查代码提交触发的 Go CI / Runner Diagnostic；CI 基础设施故障不阻塞后续开发。
- P77-09：待真实 Lexer / Parser coverprofile，分别达到 100.0% 语句覆盖率后验收。
- 控制流运算符、字典修改运算符、系统字典初始化、文件与图形执行仍未实现。


## 增量计划 2026-12-18-78：VM 字典运算符

归档：`docs/plans/2026-12-18-vm-dictionary-increment-78.md`

- P78-01 至 P78-06：已完成。标准运算符新增 `dict` / `def` / `begin` / `end` / `currentdict` / `load`；支持字典创建、当前字典定义、字典栈作用域、当前字典读取和字典名称加载。测试追加到 `vm/vm_test.go`。
- P78-07：待执行 gofmt、`go test ./...`、race、vet 与 fuzz；当前环境未提供实际 Go 命令执行结果。
- P78-08：待检查 Go CI / Runner Diagnostic；Runner 基础设施失败不阻塞开发。
- P78-09：待真实 Lexer / Parser coverprofile，目标均为 100.0% 语句覆盖率。
- 自动初始化 systemdict / userdict、store / where、访问权限检查和完整 PLRM 字典语义仍待实现。


## 增量计划 2026-12-18-79：VM 字典查找与修改

归档：`docs/plans/2026-12-18-vm-dictionary-increment-79.md`

- P79-01 至 P79-06：已完成。可执行名称先查字典栈再回退内置运算符；新增最近定义查询 `DictionaryStack.Find`、`store`、`where`；测试覆盖外层字典更新、缺失键写入当前字典、最近字典返回及用户定义遮蔽内置运算符。
- P79-07：待执行 gofmt、`go test ./...`、race、vet 与 fuzz；当前 GitHub 集成无法执行本地 Go 命令。
- P79-08：待检查 CI / Runner Diagnostic；基础设施故障不阻塞开发。
- P79-09：待真实 Lexer / Parser coverprofile，目标分别为 100.0% 语句覆盖率。
- systemdict / userdict 自动初始化、bind、访问权限检查和完整 PLRM 语义仍待实现。


## 增量计划 2026-12-18-80：VM 标准字典初始化

归档：`docs/plans/2026-12-18-vm-standard-dictionaries-increment-80.md`

- P80-01 至 P80-07：已完成。新增 `OperatorKind`、稳定运算符名称枚举、systemdict / userdict 初始化、系统字典运算符对象、解释器自动初始化及两个字典访问操作符；测试追加到 `vm/vm_test.go`。
- P80-08：待执行 gofmt、`go test ./...`、race、vet 与 fuzz；当前没有可用 Go 命令执行结果。
- P80-09：待检查 Go CI / Runner Diagnostic；Runner 基础设施故障不阻塞开发。
- P80-10：待生成 Lexer / Parser 独立 coverprofile，分别达到 100.0% 语句覆盖率后才能验收。
- userdict 当前容量固定为 1024；访问属性、save/restore 与 systemdict 栈保护仍待实现。`exec` / `bind` 已在 Increment 81 实现基础语义。


## 增量计划 2026-12-18-81：VM exec 与 bind

归档：`docs/plans/2026-12-18-vm-exec-bind-increment-81.md`

- P81-01 至 P81-06：已完成。过程字面量改为压入操作数栈；新增有界过程/可执行数组调度、`exec` 和递归 `bind`；测试覆盖显式执行、字典名称调用、嵌套绑定、数组执行及失败时栈保持。
- P81-07：待执行 gofmt、`go test ./...`、race、vet 与 fuzz；当前无本地 Go 命令执行结果。
- P81-08：待检查 CI / Runner Diagnostic；基础设施故障不阻塞开发。
- P81-09：待真实 Lexer / Parser coverprofile，目标分别为 100.0% 语句覆盖率。

- P81-08：已检查 Go CI / Runner Diagnostic（`50271127223` / `50271127206`），均为 Runner 启动前失败；已记录基础设施原因，不阻塞后续开发。


## 增量计划 2026-12-18-82：VM 控制流

归档：`docs/plans/2026-12-18-vm-control-flow-increment-82.md`

- P82-01 至 P82-06：已完成。新增 if / ifelse / repeat / loop / exit / stop / stopped，内部控制标记由有界执行栈调度；测试覆盖分支、重复次数、循环退出、嵌套退出、stopped、无效操作数、空循环预算和栈容量不足。
- P82-07：待执行 gofmt、`go test ./...`、race、vet 与 fuzz；尚无本地 Go 测试证据。
- P82-08：待检查最新 Go CI / Runner Diagnostic。
- P82-09：待生成 Lexer / Parser 独立 coverprofile，目标分别达到 100.0% 语句覆盖率。
- P82-08：已检查 Go CI `50271819426` 与 Runner Diagnostic `50271819453`，均为 Runner 启动前失败；不阻塞后续开发。P82-07 与 P82-09 继续待真实执行和覆盖率证据。


## 增量计划 2026-12-18-83：数组与操作数栈

归档：`docs/plans/2026-12-18-vm-arrays-stack-increment-83.md`

- P83-01 至 P83-06：实现已完成。新增 array / length / get / put / aload / astore / copy / index / roll / mark / cleartomark / counttomark；修正新数组的 null 初始化；覆盖引用式数组、解析 Children 数组和字符串字节访问。
- P83-07：待执行 gofmt、`go test ./...`、race、vet、fuzz 和 Lexer/Parser coverprofile；当前无本地实测结果。
- P83-08：待检查最新 Go CI / Runner Diagnostic。
- P83-08：已检查 Go CI `50272637624` 与 Runner Diagnostic `50272637485`，均为 Runner 启动前失败；不阻塞后续开发。P83-07 仍待真实测试和覆盖率证据。
- P83-08 最新检查：Go CI `50272774113` / Runner Diagnostic `50272774106` 均在 Runner 启动前失败（`runner_id=0`、`steps=0`）；开发继续，测试待可执行环境验证。


## 增量计划 2026-12-18-84：字符串、区间、搜索与相等比较

归档：`docs/plans/2026-12-18-vm-strings-increment-84.md`

- P84-01 至 P84-06：实现已完成。新增 string / getinterval / putinterval / search / anchorsearch / eq / ne；支持数组与字符串共享区间、搜索结果顺序和引用身份比较；运行时字符串字面量规范化；测试集中于 vm/vm_test.go。
- P84-07：待执行 gofmt、`go test ./...`、race、vet、fuzz 和 Lexer/Parser coverprofile；当前无本地实测结果。
- P84-08：待检查最新 Go CI / Runner Diagnostic。
- P84-08：已检查 Go CI `50273493390` 与 Runner Diagnostic `50273493583`，均为 Runner 启动前失败；P84-07 仍待真实测试和 Lexer/Parser 覆盖率验收。
- P84-08 最新检查：Go CI `50273708523` / Runner Diagnostic `50273708536` 均在 Runner 启动前失败（`runner_id=0`、`steps=0`）；P84-07 继续待真实执行。


## 增量计划 2026-12-18-85：对象类型、访问权限与转换

归档：`docs/plans/2026-12-18-vm-object-conversions-increment-85.md`

- P85-01 至 P85-06：实现已完成。新增 type、readonly、executeonly、noaccess、cvx、cvlit、cvi、cvr、cvn；字典/数组/字符串访问权限单向收紧；执行只读数组能力已保留；测试集中于 vm/vm_test.go。
- P85-07：待执行 gofmt、`go test ./...`、race、vet、fuzz 和 Lexer/Parser coverprofile。
- P85-08：待检查最新 Go CI / Runner Diagnostic。
- 延期：cvs / cvrs，待明确目标字符串缓冲区及返回区间语义。
- P85-08：已检查 Go CI `50274324296` / Runner Diagnostic `50274324400`，均未启动 Runner；P85-07 待网络恢复后执行 gofmt、go test、race、vet、fuzz 与覆盖率。
- P85 补充：覆盖 `cvlit` 将过程转换为 literal array；最新 CI `50274615341` / `50274615382` 仍未启动 Runner。


## 增量计划 2026-12-18-86：字符串格式化与可执行源字符串

归档：`docs/plans/2026-12-18-vm-string-format-exec-increment-86.md`

- P86-01 至 P86-05：实现已完成。新增 String.ExecutableBytes、exec 字符串解析执行、cvs、cvrs；测试集中于 vm/vm_test.go。
- P86-06：待执行 gofmt、`go test ./...`、race、vet、fuzz 和 Lexer/Parser coverprofile。
- P86-07：待检查最新 Go CI / Runner Diagnostic。
- 限制：cvrs 当前明确支持整数；cvs 暂支持标量及字符串，不伪造复合对象打印格式。
- P86-07：已检查 Go CI `50275065948` / Runner Diagnostic `50275066077`，均未启动 Runner；P86-06 待网络恢复后执行完整 Go 验证和 Lexer/Parser 覆盖率。


## 2026-12-18 增量执行计划 — Increment 87（VM 比较与布尔/位运算）

目标：补齐 P3/P4 依赖的基础关系与逻辑操作符，同时保持 P1 解析覆盖率验收为独立质量门槛。

| 编号 | 工作项 | 验收标准 | 状态 |
|---|---|---|---|
| P3-87-01 | 注册并实现 `lt`、`le`、`gt`、`ge` | 整数/实数比较正确；混合数值比较不因 int64 转 float64 丢失精度 | 已实现，待执行测试 |
| P3-87-02 | 注册并实现 `and`、`or`、`xor`、`not` | Boolean 逻辑与 Integer 按位运算；混合类型和错误 payload 拒绝且不消费操作数 | 已实现，待执行测试 |
| P3-87-03 | 集中补充 VM 回归测试 | 正常、混合类型、精度边界、NaN、栈效果和失败保留均覆盖；统一追加 `vm/vm_test.go` | 已编写，待执行 |
| P3-87-04 | 更新能力矩阵、状态、日志和增量计划 | 文档明确区分代码已写与测试已通过 | 进行中 |
| P3-87-05 | 验证 Go 测试、gofmt、race、vet 与覆盖率 | 有真实命令输出；Runner 启动前失败单独归因 | 未完成 |

### 风险与边界
- 本增量只实现数字关系比较；字符串关系比较留待按 PLRM 语义核对后单独实施。
- 混合 Integer/Real 使用精确有理数比较，避免先把 int64 转 float64 导致精度丢失。
- CI 无 runner steps 不代表源码测试失败，也不代表测试通过；不得据此修改覆盖率状态。


## 增量计划 2026-12-18-88：VM bitshift 运算符

归档：`docs/plans/2026-12-18-vm-bitshift-increment-88.md`

- P88-01：已完成代码编写。注册并实现 `bitshift`；正数位移左移，负数位移算术右移；位移量越界时返回零或符号扩展值，并安全处理 MinInt64 位移量。
- P88-02：已完成测试编写。测试集中追加至 `vm/vm_test.go`，覆盖左右移、负数算术右移、64 位边界、MinInt64 位移量、零位移、类型错误和错误时操作数保留。
- P88-03：待执行 gofmt 与 `go test ./...`；当前工具环境未提供实际本地 Go 命令执行能力，不标记通过。
- P88-04：待执行 race / vet / fuzz / coverprofile；Lexer 与 Parser 100% 语句覆盖率仍须真实 profile 验收。
- P88-05：待检查最新 CI。Runner 启动前失败不阻塞开发，也不作为测试通过证据。

语义边界：当前 VM 整数模型为 signed int64，本增量的 bitshift 按 64 位二进制补码实现；未来若对象模型引入 PLRM 整数宽度配置，再单独处理兼容模式。


## 2026-12-18 — Increment 89: VM unary numeric operators

- [x] 归档增量计划 `docs/plans/2026-12-18-vm-unary-numeric-increment-89.md`。
- [x] 在标准 OperatorRegistry 注册并实现 `neg` / `abs` / `ceiling` / `floor` / `round` / `truncate` / `sqrt` / `ln` / `log` / `sin` / `cos`。
- [x] 将正常值、MinInt64 溢出、舍入边界、数学定义域、非有限值和失败栈保留测试追加到 `vm/vm_test.go`。
- [ ] gofmt 与 `go test ./...` 实际执行并通过。
- [ ] race / vet / fuzz 验证。
- [ ] 独立 Lexer / Parser coverprofile 均达到 100.0% 语句覆盖率；仍为未验收。
- [ ] CI / Runner Diagnostic 对本轮提交完成检查。


## 2026-12-18 — Increment 90: VM integer division and remainder

- [x] 归档增量计划 `docs/plans/2026-12-18-vm-integer-division-increment-90.md`。
- [x] 注册并实现整数运算符 `idiv` / `mod`，商向零截断，余数保留被除数符号。
- [x] 覆盖除零、MinInt64 / -1 溢出、非整数和错误 payload；失败时保留两个操作数。
- [x] 测试集中追加到 `vm/vm_test.go`，未创建新测试文件。
- [ ] gofmt 与 `go test ./...` 实际执行并通过。
- [ ] race / vet / fuzz 验证。
- [ ] CI / Runner Diagnostic 检查。
- [ ] Lexer / Parser 独立 coverprofile 均达到 100.0% 语句覆盖率。


## 2026-12-18 — Increment 92: Parser shared BOS token AST independence

- [x] Preserve shared BinaryObjectSequence identity in the parser's detached token snapshot.
- [x] Parse two tokens referencing that shared sequence and assert both AST subtrees.
- [x] Prove AST materialization independence by mutating one leaf and checking the sibling root.
- [x] Keep the regression in the existing parser test function and file.
- [x] Archive the incremental plan, development log, status, and coverage note.
- [ ] Execute gofmt, focused Parser tests, and the full Go suite when a runner is available.
- [ ] Generate independent Lexer and Parser coverprofiles; 100.0% statement coverage is not yet measured or accepted.


## 2026-12-18 — Increment 93: Parser BOS sibling-cycle expansion

- [x] Review existing shared-reference and cycle tests.
- [x] Add a combined fixture: one parent references the same self-cyclic array from two sibling positions.
- [x] Assert both siblings independently materialize and terminate at a finite cycle-closing leaf.
- [x] Keep the regression in the existing Parser test function and file.
- [x] Archive incremental plan, development log, status and coverage note.
- [ ] Execute gofmt, focused Parser test and full Go suite when a runner is available.
- [ ] Generate independent Lexer and Parser coverprofiles; 100.0% statement coverage is not yet measured or accepted.
