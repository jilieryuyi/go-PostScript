# 架构设计

> 状态：初始设计基线 v1；随实现和测试演进。  
> 目标：明确语言语义、执行引擎、图形模型和设备后端的职责边界。

## 1. 分层结构

```text
Source
  |
  v
Lexer -> Parser -> Program/Object
                    |
                    v
                 Runtime
                    |
                    v
                    VM <----> Object System
                    |           |
                    v           v
                Operators <-> Dictionaries
                    |
          +---------+----------+
          |                    |
          v                    v
     Graphics Model       File/Stream Model
          |
          v
    Device Interface
          |
     Raster / Vector outputs
```

## 2. 包职责

| Package | 职责 | 不应承担 |
| --- | --- | --- |
| document | PS/EPS 输入分类、DOS EPS 容器边界校验、DSC 页面元数据 | 执行 PostScript、渲染、编码输出 |\n| lexer | 将源字节流切分为带源位置的词法单元 | 名称查找、执行操作符 |
| parser | 将 token 组织为程序结构，报告语法错误 | 执行程序、修改 VM |
| object | PostScript 对象类型、属性和基本操作 | 解释器生命周期、设备输出 |
| vm | 三大栈、执行调度、字典查找、错误传播 | 图片编码、文件格式转换 |
| operators | 标准操作符实现与注册 | Lexer/Parser 内部细节 |
| graphics | 图形状态、CTM、路径和成像语义 | PNG/JPEG 编码 |
| devices | 将图形输出到具体设备 | 改写 PostScript 语言语义 |
| runtime | 配置、初始化、执行入口、资源策略 | 承担所有底层实现 |
| cmd/gops | CLI 参数与进程入口 | 复制 VM 逻辑 |

## 3. 依赖方向

- `lexer` 不依赖其他项目内部包。
- `parser` 依赖 `lexer`，产出语法对象；不依赖 VM。
- `object` 尽量保持低层，不依赖 graphics、devices。
- `vm` 依赖 object；操作符通过明确的 VM 上下文接口访问栈和运行环境。
- `operators` 依赖 vm/object 的稳定接口，不反向依赖 parser。
- `graphics` 独立表达 PostScript 图形语义。
- `devices` 消费 graphics 输出或绘制指令，不决定语言层操作符行为。
- `runtime` 负责组合各层并提供宿主 API。

## 4. Lexer / Parser 约定

Lexer 输出 token 类型、原始词面值、解码值和起止源位置。Lexer 应保留足够信息以区分 literal name 与 executable name。字符串内容在 Lexer 阶段解码；语法层不应重复解释转义。

Parser 负责复合结构的嵌套与语法诊断。程序执行语义（例如 executable name 查找和 procedure 执行）留给 VM。

## 5. VM 语义约束

- Operand、Execution、Dictionary 三大栈分别建模。
- executable name 在执行时按当前 dictionary stack 查找。
- procedure 的执行应进入 execution stack，而非解析时展开执行。
- 操作符必须集中验证参数、栈效果、错误和副作用。
- 执行步数、递归深度、内存及宿主能力由 Runtime policy 控制。

## 6. 图形与设备边界

Graphics State、CTM、路径、裁剪、颜色和文本属于 PostScript 图形语义。设备只负责将这些语义转换为目标输出。语言支持和设备支持需分别报告。

## 7. 关键设计决策记录

| ID | 决策 | 原因 / 后续验证 |
| --- | --- | --- |
| ADR-001 | 采用独立 Lexer 与 Parser | 便于测试词法边界和语法结构 |
| ADR-002 | literal/executable name 在 token/object 中显式区分 | 避免 VM 名称执行语义丢失 |
| ADR-003 | 先实现字节切片 Lexer API，再扩展流式输入 | 初期便于确定性测试，后续可增加 Reader |
| ADR-004 | 语言语义与输出设备解耦 | 避免操作符直接耦合图片编码器 |

## 8. 未决事项

- 是否需要独立 AST，或直接构造 object 表示。
- PackedArray 与字符串内部存储策略。
- VM 操作符接口及错误类型的最终形态。
- 字体资源来源、许可与设备优先级。
