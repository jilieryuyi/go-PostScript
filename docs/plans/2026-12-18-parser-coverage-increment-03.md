# Parser / Lexer 覆盖率增量计划 2026-12-18-03

> 分支：`main`
> 本轮开始时 HEAD：`b9ded722575b0a22312281d294b3d2b21efdd10e`
> 本轮状态：CI 故障归因得到更强证据；源码静态复核完成；覆盖率仍未实测。

## 本轮工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P3-01 | 获取 CI Job 完整元数据，核验 Runner 是否分配 | 已完成 | 检查 runner_id、runner_name、steps |
| P3-02 | 尝试读取失败 Job 日志 | 已完成（日志不存在） | 记录日志端点返回状态 |
| P3-03 | 复核 Lexer Kind.String 与系统名称表覆盖 | 已完成（静态） | 确认有效 Kind、未知 Kind、系统名称分配区间均有集中测试 |
| P3-04 | 复核 opaque binary payload 的 CR/LF/CRLF 位置推进 | 已完成（静态） | 对照 advanceOpaque 及边界测试 |
| P3-05 | 尝试本地获取仓库并运行 Go 测试 | 已完成（环境受限） | 记录 clone 网络错误，不伪造测试结果 |
| P3-06 | 归档增量计划并同步开发计划、状态、日志 | 待提交 | 三份滚动文档与本计划一致 |
| P3-07 | 取得 Lexer / Parser 独立 coverprofile | 未完成 | 真实 Go 执行环境输出 |
| P3-08 | 根据未覆盖语句定向补测 | 等待 P3-07 | 测试继续集中在模块现有测试文件 |
| P3-09 | Lexer / Parser 分别达到 100.0% | 未完成 | 两份报告均显示 100.0% |

## 本轮证据

- CI Run #1358：`50245115475`；Job：`154966782097`。
- Job 元数据显示 `runner_id=0`、`runner_name=""`、`steps=[]`，且创建后约一秒即失败。由此可确认该次任务没有进入任何步骤，属于 Runner 未成功分配/启动，不能归因于 Go 源码或测试。
- Job 日志下载端点返回 404 BlobNotFound，当前没有可读取的运行日志。
- 本地尝试 `git clone --depth 1 --branch main https://github.com/jilieryuyi/go-PostScript.git`，执行环境 DNS 无法解析 github.com（Could not resolve host），因此无法在本地运行 Go 工具链。
- Lexer 静态复核：`Kind.String` 的有效与未知值已有穷举测试；PLRM system-name table 对已分配区间与保留空洞有穷举测试；opaque payload CR/LF/CRLF 与 pendingCR 边界有既有专项测试。
- 未发现有充分证据支持新增生产代码修改或重复测试。本轮不为了提交代码而猜测覆盖缺口。
- Lexer / Parser 覆盖率仍为**未测量**，不代表 0%，也不能宣称 100%。

## 下一轮

1. 继续跟踪 GitHub Hosted Runner；当有可启动的执行环境时，优先运行现有 `.github/workflows/ci.yml` 中的完整测试和覆盖率步骤。
2. 优先从 workflow artifact 获取 `lexer.cover`、`parser.cover`，再逐函数定向补测。
3. 继续将测试留在 `lexer/lexer_test.go`、`parser/parser_test.go`，避免碎片化。
4. Runner 未恢复时，继续做尚未复核的 Lexer binary decoder 与 Parser 边界审计；所有静态结论与运行时覆盖率严格分开。
