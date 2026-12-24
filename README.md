# go-PostScript

**A PostScript interpreter and runtime written in Go.**

go-PostScript aims to provide a modular, embeddable PostScript language interpreter and graphics runtime implemented primarily in Go. The long-term compatibility target is **PostScript LanguageLevel 3**, including parsing, execution, graphics, fonts, image processing, and output devices.

> **Project status:** Early implementation; not production-ready and not LanguageLevel-conformant. Validation is tracked through reproducible local commands and user-reported results; hosted CI status is not used as an acceptance signal. `coverage.sh` defines independent 100.0% Go statement-coverage gates for Lexer and Parser, but actual current-main package percentages must be established by running that script locally. `fuzz-tier1.sh` runs six sequential 30-second mutation campaigns; those campaigns remain pending until their output is recorded against one exact revision. The parser corpus includes public-domain real-world PostScript and EPS documents, plus a separately attributed native mixed ASCII/binary-token sample; no real external BOS file is currently claimed. Test and corpus evidence are not proof of complete PostScript syntax or semantic conformance. Feature support is promoted only after reproducible tests and specification checks.

[English](#english) | [中文](#中文)

---

## English

### Vision

Build a reusable PostScript runtime rather than only a one-off PS/EPS converter. The runtime should be usable both as a command-line tool and as a Go library embedded into other applications.

The implementation should be **Go-first and self-contained**: implement the language VM and PostScript semantics in this repository, avoid requiring Ghostscript or another external PostScript interpreter at runtime, and keep optional third-party dependencies behind narrow interfaces. Pure-Go implementation is the preferred direction; any dependency exception should be justified and documented.

### Goals

1. Parse PostScript source and report useful lexical and syntax errors.
2. Implement the PostScript object model and language execution semantics.
3. Provide a virtual machine with the standard PostScript stacks and dictionary/name lookup behavior.
4. Implement language operators in a modular, testable way.
5. Implement the graphics state and imaging model independently of output encoders.
6. Support paths, clipping, painting, text, fonts, colors, and images.
7. Expose a stable, context-aware Go API and a practical CLI.
8. Render to multiple output formats through pluggable devices.
9. Provide resource limits and isolation controls for untrusted documents.
10. Measure compatibility against the language reference, conformance tests, real-world files, and differential tests.

### Compatibility target

The long-term target is **PostScript LanguageLevel 3**. Compatibility is multidimensional and will not be represented by a single operator-count percentage.

We will track at least these separate dimensions:

- **Syntax coverage:** lexical forms, procedures, literal/composite objects, and source constructs.
- **Operator coverage:** operators defined by each language level and their implementation status.
- **Semantic conformance:** operand types, stack effects, errors, side effects, access attributes, execution behavior, and edge cases.
- **Graphics conformance:** coordinate transforms, paths, painting, clipping, color, images, and text.
- **Document compatibility:** behavior on representative PS/EPS documents and real-world workloads.

An operator is not considered supported merely because its name is registered. It must have correct behavior, operand validation, error behavior, and tests. Unsupported features and implementation-specific limitations must be explicit.

### Architecture

| Layer | Responsibility |
| --- | --- |
| Lexer / Parser | Tokenization, parsing, source positions, syntax diagnostics |
| Object system | Numbers, names, strings, arrays, dictionaries, procedures, files, save objects, and access attributes |
| Virtual machine | Operand stack, execution stack, dictionary stack, name lookup, execution control, memory model |
| Operator packages | Arithmetic, stack, dictionary, array, string, control, file, graphics, font, color, and filter operators |
| Graphics model | Graphics state, CTM, paths, clipping, painting, text, and image semantics |
| Rendering backends | Rasterization and device-specific output |
| Runtime / API | Configuration, execution lifecycle, resource limits, error reporting, and embedding API |
| CLI | File execution, rendering, diagnostics, and inspection commands |

Key design principles:

- Keep language semantics independent from rasterization and file encoders.
- Make operators small, grouped by domain, and independently testable.
- Model PostScript execution semantics explicitly; do not treat the language as a simple list of drawing commands.
- Keep device-specific behavior behind interfaces.
- Make resource consumption and host capabilities explicit runtime policy.

### Planned package layout

The exact layout may evolve as implementation work reveals better boundaries.

~~~text
go-PostScript/
├── cmd/gops/             # CLI
├── lexer/                # Lexical analysis
├── parser/               # Parsing and source diagnostics
├── ast/                  # Syntax representation (if needed by parser design)
├── object/               # PostScript object model
├── vm/                   # Interpreter and VM stacks
├── operators/
│   ├── arithmetic/
│   ├── stack/
│   ├── dictionary/
│   ├── array/
│   ├── string/
│   ├── control/
│   ├── file/
│   ├── graphics/
│   ├── font/
│   ├── color/
│   └── filter/
├── graphics/             # Graphics state, paths, imaging model
├── fonts/                # Font loading and glyph mapping
├── devices/              # Output device interfaces and backends
├── runtime/              # Public embedding API and configuration
├── errors/               # Structured errors
├── tests/                # Conformance and integration tests
├── examples/
└── docs/
~~~

### Development roadmap

The roadmap is ordered by dependency. Each phase should have design notes, implementation, focused tests, integration tests, and an updated support matrix before it is considered complete.

| Phase | Scope | Exit criteria |
| --- | --- | --- |
| 0. Project foundation | Reference documents, architecture decisions, coding conventions, test harness, support matrix | Reproducible test workflow and documented design decisions |
| 1. Language front end | Lexer, parser, names, numbers, strings, arrays, procedures, comments, syntax diagnostics | Parser tests cover valid and invalid lexical/syntactic cases |
| 2. Object model and VM | Object attributes, operand/execution/dictionary stacks, lookup, procedure execution, control flow, memory/save model | VM semantic tests cover stack effects, lookup, errors, and execution behavior |
| 3. Core language operators | Arithmetic, comparison, stack, dictionary, array, string, relational, and control operators | Per-operator behavior and error tests; level-based operator matrix |
| 4. File and resource model | File objects, streams, access policy, resource operators, error handling | File/stream tests and sandbox policy tests |
| 5. Level 1 graphics foundation | Graphics state, CTM, path construction, fill/stroke, clipping, line styles, basic raster output | Geometry and rendering golden tests |
| 6. Level 2 capabilities | Advanced graphics, color spaces, patterns, forms, image support, filters, resource handling, composite-font foundations | Feature-specific conformance tests and documented limitations |
| 7. Level 3 capabilities | Level 3 operators and advanced color/imaging capabilities, including relevant DeviceN/Separation behavior | Level 3 support matrix backed by tests |
| 8. Fonts and output devices | Type 1 / Type 3 / CID font work as scoped, text layout, PNG/JPEG/TIFF and vector/PDF device exploration | Font and device test corpus; backend capability documentation |
| 9. Compatibility and hardening | Real-world PS/EPS corpus, differential testing, fuzzing, performance, resource isolation, API stability | Published compatibility report, security limits, and release criteria |

The roadmap is a target plan, not a promise that every feature is equally feasible or required by every device. Each phase must record specification references and any deliberate deviations.

### Testing and quality strategy

- Unit tests for lexer, parser, objects, VM primitives, and individual operators.
- Table-driven operator tests grouped by operator domain; related cases should live together rather than being scattered across redundant files.
- Semantic tests for operand types, stack effects, error names, access attributes, and edge cases.
- Graphics tests using deterministic geometry and image golden files with documented tolerances.
- Integration tests using small hand-written PS/EPS programs.
- A curated real-world PS/EPS corpus, with licensing and provenance recorded.
- Differential tests against a mature implementation such as Ghostscript as a **test oracle only**, where behavior is comparable; Ghostscript is not a runtime dependency.
- Fuzzing for lexer/parser robustness and safe failure.
- Benchmarks for parsing, execution, path operations, and rendering.

Coverage reports should distinguish code coverage from language/operator coverage and semantic conformance. A 100% operator-name registration rate is not equivalent to 100% PostScript compatibility.

### Runtime safety

PostScript programs can perform file operations, consume substantial CPU or memory, and construct dynamically executed procedures. The runtime must therefore provide configurable controls, including:

- Context cancellation and execution-step/instruction budgets.
- Memory and operand/container size limits.
- Time limits where enforceable.
- Restricted file access through an explicit file-system abstraction or sandbox.
- Configurable operator/device capabilities.
- Bounded image dimensions and decoded resource sizes.
- Clear distinction between trusted and untrusted execution modes.

No untrusted PostScript input should receive unrestricted host filesystem or process access by default.

### Intended Go API

The following is an illustrative target API; it is not a statement that these methods are implemented yet.

~~~go
rt := runtime.New(
    runtime.WithLanguageLevel(3),
    runtime.WithMemoryLimit(128 << 20),
)

result, err := rt.Execute(ctx, input)
if err != nil {
    return err
}

return result.SavePNG("output.png")
~~~

The public API should eventually support reader/byte/string/file inputs, runtime configuration, structured execution errors, and output-device selection. Exact signatures will be finalized alongside the implementation.

### References

The primary normative reference is **Adobe, _PostScript Language Reference, Third Edition_**. Implementation and compatibility research may also consult Ghostscript documentation/source and other independently maintained PostScript implementations. References inform behavior; they do not replace conformance tests.

---

## 中文

### 项目愿景

go-PostScript 旨在成为一套使用 Go 编写、可嵌入应用的 PostScript 语言解释器与 Runtime，而不只是一个 PS/EPS 文件转换工具。

最终希望同时提供可执行 PS/EPS 文件的命令行工具、可被其他 Go 项目直接调用的 Runtime Library，以及可扩展的图形渲染和文档处理基础设施。

技术方向以 **Go 为核心、自主实现语言虚拟机和 PostScript 语义** 为原则。优先采用纯 Go 实现，不要求运行时依赖 Ghostscript 或其他外部 PostScript 解释器。第三方库如确有必要，应通过清晰接口隔离，并说明依赖理由。

### 核心目标

1. 实现 PostScript 词法分析和语法解析能力。
2. 建立准确的 PostScript 对象模型。
3. 实现操作数栈、执行栈、字典栈及名称查找机制。
4. 按标准和功能域分组实现内置操作符。
5. 实现独立于输出编码器的图形状态和图像模型。
6. 支持路径、裁剪、填充、描边、文本、字体、颜色和图像。
7. 提供稳定、支持 context 取消的 Go API。
8. 提供命令行工具和可插拔输出设备。
9. 对不可信 PS 文件提供资源限制和安全隔离。
10. 通过标准测试、真实文件测试和差分测试持续衡量兼容性。

### 标准兼容性目标

长期目标为 **PostScript LanguageLevel 3**。兼容性不能只用操作符数量衡量，至少需要分别统计语法覆盖率、各 LanguageLevel 的操作符覆盖率、操作符语义正确性、图形和图像模型符合程度，以及真实 PS/EPS 文件兼容性。

操作符仅完成注册不代表实现完成。必须验证参数类型、栈行为、副作用、错误语义、访问属性和边界情况，并提供相应测试。

### 架构原则

- Lexer / Parser：语言前端。
- Object System：PostScript 对象及访问属性。
- VM：执行语义、栈和名称查找。
- Operators：按功能域独立组织。
- Graphics Model：图形语义，不直接依赖某一种图片格式。
- Rendering Backends：具体光栅化和输出。
- Runtime：生命周期、配置、安全策略和对外 API。

解释器和图形引擎必须解耦。fill、stroke、moveto、lineto 等操作符应调用统一的图形接口，而不是直接调用 PNG/JPEG 编码器。

### 开发阶段

1. **项目基础设施**：标准资料、架构决策、测试框架、覆盖清单。
2. **语言前端**：Lexer、Parser、对象语法和诊断信息。
3. **对象模型与虚拟机**：三大栈、名称查找、Procedure 执行、控制流和内存语义。
4. **核心语言操作符**：算术、比较、栈、字典、数组、字符串和控制操作符。
5. **文件和资源模型**：文件对象、流、过滤器基础、安全访问策略。
6. **Level 1 图形能力**：Graphics State、CTM、Path、Fill、Stroke、Clipping 和基础光栅化。
7. **Level 2 能力**：高级图形、颜色空间、Pattern、Form、Image、Filter 和复合字体基础。
8. **Level 3 能力**：Level 3 操作符、高级颜色和图像能力，包括适用的 DeviceN / Separation 语义。
9. **字体与输出设备**：Type 1、Type 3、CID 字体，以及 PNG/JPEG/TIFF 和矢量/PDF 输出能力。
10. **兼容性与生产化**：真实文件语料、差分测试、Fuzzing、性能优化、安全隔离和 API 稳定性。

每个阶段都必须先明确设计，再实现功能和测试，最后更新覆盖矩阵及文档，不能仅以代码编译通过作为阶段完成标准。

### 测试与质量要求

- Lexer、Parser、对象模型和 VM 基础能力使用单元测试。
- 操作符测试按功能模块组织，同一模块的相关用例集中放置。
- 验证操作数类型、栈变化、错误名称、访问属性和边界行为。
- 图形功能使用确定性几何用例和图像 Golden Test。
- 建立小型手写 PS/EPS 集成测试和真实文件测试语料。
- 可使用 Ghostscript 作为差分测试参照，但不作为 Runtime 运行依赖。
- 对 Lexer、Parser 和运行时输入实施 Fuzzing。
- 分别统计代码覆盖率、操作符覆盖率和语义符合程度。

### 安全要求

Runtime 必须支持 context 取消、指令执行预算、内存限制、文件访问隔离、图像尺寸限制和可配置操作符权限。默认不得允许不可信 PostScript 程序无限制访问宿主机文件系统或进程能力。

### 参考标准

以 Adobe **《PostScript Language Reference, Third Edition》** 作为主要规范依据。Ghostscript 文档、源码及其他实现可作为辅助研究和差分测试参考，但不能替代标准语义测试。

---

## Initial implementation priorities

The first implementation milestone should establish the lexer/parser test harness, the PostScript object model, and the VM semantic design before broad operator expansion. Maintain a traceable checklist mapping each supported language feature and operator to its specification section, implementation package, and tests.

## Implemented Go front-end API

The current front-end exposes a source-to-structure convenience function:

```go
program, err := parser.ParseSource([]byte("10 /value [1 2] { add }"))
if err != nil {
    return err
}
_ = program
```

`ParseSource` runs the Lexer and structural Parser in sequence. It returns lexical errors unchanged and reports malformed composite syntax as `*parser.SyntaxError`. For binary PostScript sources that use encoded system-name references, call `parser.ParseSourceWithSystemNameResolver(source, resolver)` to supply a `lexer.SystemNameResolver`. It does not execute the program; VM/runtime execution is a later roadmap phase.

## 已实现的 Go 语言前端 API

当前可直接将 PostScript 源码解析为结构化 Program：

```go
program, err := parser.ParseSource([]byte("10 /value [1 2] { add }"))
if err != nil {
    return err
}
_ = program
```

`ParseSource` 内部依次执行 Lexer 和结构化 Parser。词法错误原样返回，复合结构语法错误返回 `*parser.SyntaxError`。对于包含编码系统名称引用的二进制 PostScript 源码，可使用 `parser.ParseSourceWithSystemNameResolver(source, resolver)` 传入 `lexer.SystemNameResolver`。该 API 只负责解析，不执行 PostScript 程序；VM / Runtime 执行能力仍属于后续开发阶段。

## PostScript object model

The `object` package provides a structural object model for interpreter and VM layers. Convert a parsed program with:

```go
parsed, err := parser.ParseSource(source)
if err != nil {
    return err
}
objects, err := object.Convert(parsed)
if err != nil {
    return err
}
_ = objects
```

Conversion preserves scalar types, literal/executable name distinctions, composite object nesting, source spans, and unresolved encoded system names. Dictionary contents remain an ordered sequence until execution semantics validate and construct key/value pairs. Conversion does not execute PostScript code.

## PostScript 对象模型

`object` 包为后续解释器和虚拟机提供独立的结构化对象模型：

```go
parsed, err := parser.ParseSource(source)
if err != nil {
    return err
}
objects, err := object.Convert(parsed)
if err != nil {
    return err
}
_ = objects
```

转换过程保留标量类型、名称的字面量/可执行属性、复合对象嵌套关系、源码位置和未解析的编码系统名称。字典内容在执行语义校验并构造键值对之前，仍按原始顺序保存。转换过程不会执行 PostScript 代码。

## Runtime dictionary container

The `object.Dictionary` container provides insertion-ordered scalar-key storage with a fixed maximum entry count. Its API includes `NewDictionary`, `Get`, `Put`, `Delete`, `Len`, `Capacity`, and `Entries`. Updating an existing key preserves its insertion position; `Entries` returns a detached slice snapshot.

Composite array, procedure, and dictionary keys are currently rejected because the object model does not yet define reference-identity semantics for them. This container is a data structure, not a PostScript operator implementation.

## 运行时字典容器

`object.Dictionary` 提供按插入顺序保存条目的标量键字典，容量为创建时指定的最大条目数。支持 `NewDictionary`、`Get`、`Put`、`Delete`、`Len`、`Capacity` 和 `Entries`。覆盖已有键不会改变其插入位置；`Entries` 返回独立的切片快照。

由于对象模型尚未定义复合对象的引用身份语义，当前拒绝数组、过程和字典作为键。该容器是基础数据结构，并不等同于 PostScript 运算符实现。

## Runtime arrays and strings

The `object` package also provides reference-backed mutable `Array` and byte-oriented `String` containers. Arrays support indexed reads/writes, bounded slicing, and detached snapshots. Strings support byte-indexed reads/writes and byte snapshots; their length is measured in bytes, matching PostScript string storage rather than Unicode rune count.

Both containers expose monotonic access restrictions: `ReadWrite`, `ReadOnly`, `ExecuteOnly`, and `NoAccess`. Permissions can be restricted but never re-enabled. `CanExecute` reports execute permission; read and write operations enforce the corresponding access mode. These are runtime data containers, not implementations of the PostScript `get`, `put`, `getinterval`, `putinterval`, `readonly`, or `executeonly` operators.

## 运行时数组与字符串

`object` 包还提供引用型可变 `Array` 和按字节寻址的 `String` 容器。数组支持索引读写、边界检查切片和独立快照；字符串支持按字节读写和字节快照，长度按字节计算，而不是按 Unicode 字符数计算。

两种容器均支持单向收紧的访问属性：`ReadWrite`、`ReadOnly`、`ExecuteOnly` 和 `NoAccess`。权限只能收紧，不能重新开放。`CanExecute` 用于查询执行权限，读写方法会检查相应权限。这些是运行时基础容器，并非 PostScript `get`、`put`、`getinterval`、`putinterval`、`readonly` 或 `executeonly` 运算符的实现。


Array and string interval views share their source backing storage, so writes through a writable interval are visible through the original composite object. Interval views inherit the source object's access permissions; they cannot be used to regain write access. Snapshot methods (`Values` and `Bytes`) remain detached copies.

数组和字符串的区间视图与源对象共享底层存储，因此通过可写区间进行的修改会反映到原对象。区间视图继承源对象的访问权限，不能借此重新获得写权限。`Values` 和 `Bytes` 快照方法仍返回独立副本。

## VM foundation: stacks and execution context

The `vm` package now provides bounded `OperandStack` and `DictionaryStack` types plus an `ExecutionContext` that owns independent stack state and an instruction-work budget. Operand stack indexing is explicit: `Peek(0)` reads the top item, while `At(0)` reads the bottom item. Dictionary lookup searches from the topmost dictionary downward, so inner dictionaries shadow outer entries.

`ExecutionContext.Tick` accounts for one unit of interpreter work and returns `ErrExecutionLimit` after the configured budget is exhausted. The VM now also includes an initial execution loop for sequential objects, procedures, executable-name lookup, and registered operators. Control-flow operators and standard system/user dictionary initialization remain future work.

## VM 基础设施：栈与执行上下文

`vm` 包现提供有界的 `OperandStack`、`DictionaryStack`，以及负责持有独立栈状态和执行预算的 `ExecutionContext`。操作数栈索引语义明确：`Peek(0)` 读取栈顶，`At(0)` 从栈底开始索引。字典查找从栈顶向下进行，内层字典会遮蔽外层同名条目。

`ExecutionContext.Tick` 用于记账一次解释器工作量，预算耗尽后返回 `ErrExecutionLimit`。这些基础设施建立了 VM 状态管理能力，但尚未实现运算符分派、过程执行、名称求值，以及标准系统/用户字典初始化。

## Core operator registry

The `vm` package now includes an extensible `OperatorRegistry`. The standard registry provides stack and numeric operators (`dup`, `exch`, `pop`, `clear`, `add`, `sub`, `mul`, `div`) plus dictionary operators (`dict`, `def`, `begin`, `end`, `currentdict`, `load`, `store`, and `where`). Executable names are resolved through the dictionary stack before falling back to built-ins, allowing user definitions to shadow built-in operators. Each registered operator consumes one unit from the execution context budget before it runs. Integer addition, subtraction, and multiplication preserve exact int64 results and promote out-of-range results to real values; division returns a real value. Invalid operand types and division by zero leave the operand stack unchanged.

This is the first operator-dispatch layer, not yet a complete PostScript evaluator. Control-flow operators, full operand type conformance, and complete PostScript numeric semantics remain future work.

## 核心运算符注册表

`vm` 包现包含可扩展的 `OperatorRegistry`。标准注册表目前提供 `dup`、`exch`、`pop`、`clear`、`add`、`sub`、`mul` 和 `div`。每次执行已注册运算符前，都会从执行上下文预算中扣除一个单位。整数加、减、乘在结果仍处于 int64 范围时保持整数精度，超出范围则提升为实数；除法返回实数。操作数类型错误或除零不会改变操作数栈。

这是第一层运算符分派机制，还不是完整的 PostScript 求值器。当前已支持初步的可执行名称查找与过程执行；控制流、完整操作数类型约束及 PostScript 数值语义仍待实现。

## License

License: to be determined.

## VM execution loop

The initial `Interpreter` executes converted object programs in source order. Procedure objects are expanded onto a bounded execution stack; executable names first dispatch registered operators and otherwise resolve through the dictionary stack. Literal names remain literal operands, and unresolved executable names return `ErrUndefinedName`. The execution context budget accounts for object execution, name resolution, and operator calls. This is an initial sequential evaluator, not yet a complete PostScript interpreter: control operators, dictionary mutation operators, system dictionary bootstrap, files, and graphics are not included.

## VM 执行循环

初步的 `Interpreter` 已能够按源码顺序执行转换后的对象程序。过程对象会展开到有界执行栈；可执行名称优先分派已注册运算符，否则通过字典栈查找。字面名称保持为字面操作数，未定义的可执行名称返回 `ErrUndefinedName`。执行上下文预算覆盖对象执行、名称查找和运算符调用。这只是初步的顺序求值器，尚不包含控制流、字典修改运算符、系统字典初始化、文件及图形能力。

## Dictionary operators

The standard registry now includes initial implementations of `dict`, `def`, `begin`, `end`, `currentdict`, and `load`. `dict` creates a bounded dictionary; `def` writes a literal-name key into the current dictionary; `begin` and `end` manage dictionary-stack scope; `currentdict` returns the active dictionary; and `load` resolves a literal name through the dictionary stack. `systemdict` and `userdict` are now bootstrapped for interpreter contexts with an empty dictionary stack and capacity for both dictionaries. `bind`, access checks, and complete PLRM semantics are not implemented yet.

## 字典运算符

标准注册表现已初步支持 `dict`、`def`、`begin`、`end`、`currentdict` 和 `load`。`dict` 创建有容量上限的字典；`def` 将字面名称键写入当前字典；`begin` / `end` 管理字典栈作用域；`currentdict` 返回当前字典；`load` 沿字典栈查找字面名称。新增支持 `store`（更新最近的已有定义，否则写入当前字典）和 `where`（返回最近匹配字典及布尔值）。可执行名称先沿字典栈查找，再回退到内置运算符，因此用户定义可以遮蔽内置运算符。解释器在字典栈为空且容量至少为 2 时自动初始化 `systemdict` / `userdict`，系统字典保存可执行内置运算符对象；`bind`、访问权限检查及完整 PLRM 语义尚未实现。

## Standard dictionaries

The VM now bootstraps `systemdict` and `userdict` when an interpreter is created with an empty dictionary stack that can hold both. `systemdict` stores executable operator objects; `userdict` is placed above it so user definitions shadow built-ins. The `systemdict` and `userdict` operators push the corresponding dictionary objects. Caller-provided non-empty dictionary stacks are preserved.

## 标准字典初始化

创建解释器时，如果字典栈为空且容量足以容纳两个标准字典，VM 会自动初始化 `systemdict` 和 `userdict`。`systemdict` 保存可执行运算符对象，`userdict` 位于其上方，因此用户定义优先于内置运算符。`systemdict` / `userdict` 运算符可将对应字典压入操作数栈。调用方预先建立的非空字典栈不会被替换。

## Procedure execution and binding

Procedure syntax creates an executable procedure object but does not invoke it when encountered in source. The VM now keeps procedure literals on the operand stack, supports `exec` for procedures and executable arrays, and invokes procedures resolved through executable names. The `bind` operator recursively replaces executable names in nested procedures when dictionary lookup resolves them to built-in operator objects. Literal names and unresolved/non-operator names remain unchanged. Execution scheduling is bounded by the configured execution-stack limit.

## 过程执行与名称绑定

过程语法会构造可执行过程对象，但源代码读取到过程字面量时不会立即执行，而是将过程压入操作数栈。VM 新增 `exec`，支持执行过程和可执行数组；可执行名称解析到过程对象时也会调度其内容。`bind` 递归处理嵌套过程，将当前字典查找可解析为内置运算符对象的可执行名称替换为运算符对象，字面名称及未解析/非运算符名称保持不变。过程调度受执行栈容量限制。

## Control flow operators

The VM supports `if`, `ifelse`, `repeat`, `loop`, `exit`, `stop`, and `stopped`. Conditional branches and loop bodies are scheduled on the bounded execution stack. Private execution markers delimit repeat/loop/stopped scopes; each marker consumes execution budget, including empty loop bodies, so unproductive loops cannot bypass the execution budget. `exit` targets the nearest repeat/loop scope; `stop` unwinds to the nearest `stopped` scope, which reports a boolean result.

## 控制流运算符

VM 新增 `if`、`ifelse`、`repeat`、`loop`、`exit`、`stop` 和 `stopped`。分支与循环过程通过有界执行栈调度；内部控制标记用于界定 repeat / loop / stopped 作用域。每次处理控制标记都会消耗执行预算，因此空循环也无法绕过预算限制。`exit` 退出最近的 repeat / loop；`stop` 展开到最近的 `stopped` 作用域，由 `stopped` 返回布尔结果。

## Array and operand-stack operators

The VM now registers the initial array and operand-stack operator set: `array`, `length`, `get`, `put`, `aload`, `astore`, `copy`, `index`, `roll`, `mark`, `cleartomark`, and `counttomark`. Arrays use the reference-backed `object.Array` representation when created at runtime; parser-converted child arrays remain supported. New arrays are initialized with PostScript null objects. Array/string access and bounds are delegated to the object APIs where applicable.

## 数组与操作数栈运算符

VM 新增 `array`、`length`、`get`、`put`、`aload`、`astore`、`copy`、`index`、`roll`、`mark`、`cleartomark` 和 `counttomark`。运行时创建的数组使用引用式 `object.Array`；解析转换得到的 Children 数组也保留兼容。新数组元素初始化为 PostScript null。数组/字符串访问权限和边界由对象 API 执行检查。

## String intervals, search, and equality

The VM registers `string`, `getinterval`, `putinterval`, `search`, `anchorsearch`, `eq`, and `ne`. Strings are byte-oriented; interval objects share their source backing storage. `search` returns `post match pre true`, while a failed search returns the original source string and `false`. `anchorsearch` restricts matching to the beginning. Runtime execution normalizes parsed string literals into mutable reference-backed string objects. Numeric equality supports integer/real comparison; arrays and dictionaries use reference identity, while strings compare byte content.

## 字符串区间、搜索与比较

VM 新增 `string`、`getinterval`、`putinterval`、`search`、`anchorsearch`、`eq` 和 `ne`。字符串按字节处理，区间对象与源对象共享底层存储。`search` 成功时按 `post match pre true` 返回，失败时返回原字符串和 `false`；`anchorsearch` 仅匹配字符串开头。解释执行时会将解析得到的字符串字面量规范化为可变的引用式字符串对象。数值比较支持整数/实数混合比较，数组和字典按引用身份比较，字符串按字节内容比较。

## Object types, access, and conversions

The VM registers `type`, `readonly`, `executeonly`, `noaccess`, `cvx`, `cvlit`, `cvi`, `cvr`, and `cvn`. Type returns PostScript type names. Composite arrays, strings, and dictionaries support monotonic access restriction. Runtime literal arrays are materialized as shared array references so aliases observe the same access changes. Execute-only arrays remain executable while their contents cannot be read through ordinary array access. Conversion operators support numeric truncation/parsing and string/name conversion.

## 对象类型、访问权限与转换

VM 新增 `type`、`readonly`、`executeonly`、`noaccess`、`cvx`、`cvlit`、`cvi`、`cvr` 和 `cvn`。`type` 返回 PostScript 类型名；数组、字符串和字典支持单向收紧访问权限。运行时字面量数组会物化为共享引用，别名可观察到相同权限变化。execute-only 数组仍可执行，但不能通过普通数组读取接口读取内容。转换操作支持数值截断/解析以及字符串与名称转换。

## String formatting and executable source strings

The VM registers `cvs` and `cvrs` for bounded writes into writable string buffers. Both return a shared view of the written prefix; `cvrs` supports integer radices 2 through 36. `exec` now accepts executable strings, parses them through the project's lexer/parser and object conversion pipeline, and schedules the resulting objects. Execute-only strings can be executed without exposing their contents through ordinary read APIs.

## 字符串格式化与可执行源字符串

VM 新增 `cvs` 和 `cvrs`，将格式化结果写入可写字符串缓冲区，并返回与缓冲区共享存储的有效前缀视图；`cvrs` 支持 2 到 36 进制整数。`exec` 现在支持可执行字符串，复用项目 Lexer、Parser 和对象转换流程解析并调度执行。execute-only 字符串可以执行，但普通读取接口仍不能读取其内容。
