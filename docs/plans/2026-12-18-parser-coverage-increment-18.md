# CI 独立质量检查与覆盖率诊断增量计划 2026-12-18-18

> 目标分支：`main`
> 范围：GitHub Actions CI 执行顺序与质量检查独立性
> 目的：覆盖率未达标或基线测试失败时，仍运行可执行的 Race / Fuzz / Vet 检查，避免单一失败遮蔽其他诊断。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P18-01 | 核对 CI workflow 的测试、coverage、Race、Fuzz、Vet 顺序 | 已完成 | 确认 coverage gate 位于独立质量检查之前 |
| P18-02 | 核对 Fuzz target 名称与源码声明 | 已完成 | Lexer / Parser 的 workflow target 与测试函数匹配 |
| P18-03 | 为 checkout / setup-go 步骤增加稳定 ID | 已完成 | 后续步骤能判断执行环境是否准备成功 |
| P18-04 | 使 Race / Fuzz / Vet 不受先前测试或 coverage 失败的默认跳过影响 | 已完成 | 使用 always() 并要求 checkout 与 setup-go 均成功 |
| P18-05 | 读取回验修改后的 workflow | 已完成 | main 上文件内容包含五个独立质量步骤条件 |
| P18-06 | 取得新的实际 CI / coverage 结果 | 未完成 | workflow run 尚未返回可用 job / steps / artifact |
| P18-07 | 归档计划并更新滚动文档 | 已完成 | 本计划和三份滚动文档同步 |

## 发现与修改

原 workflow 在 coverage enforcement 步骤之后才运行 Race、Fuzz 和 Vet。coverage enforcement 使用 `if: always()`，一旦其返回失败，后续没有条件表达式的步骤会被 Actions 默认跳过。这样会使覆盖率失败遮蔽 Race / Fuzz / Vet 的独立结果。

本轮修改 `.github/workflows/ci.yml`：
- checkout 步骤增加 `id: checkout_source`。
- setup-go 步骤增加 `id: setup_go`。
- Race detector、三个 Fuzz target 和 Vet 均增加条件：只有 checkout 与 setup-go 成功时运行，但使用 `always()` 忽略此前测试/coverage 步骤的失败状态。
- 不改变 coverage 100% gate，也不降低验收要求。
- 不改变 Go 测试文件布局，不新增测试文件。

修改提交：`3825b4a78475c1dacc1d45e71022a54f5bb30a48`。

## 验证边界

- 已通过 GitHub 文件读取回验 workflow 文本和步骤条件。
- workflow commit 查询尚未返回可用的 push run；之前的 runner 重试仍未提供可用 steps / logs。
- 当前环境无法 checkout 仓库，因此本轮未运行 Go tests、Race、Fuzz、Vet，也未生成 coverprofile。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。

## 后续

取得可用 runner 后，确认即使基线测试或 coverage gate 失败，Race / Fuzz / Vet 是否仍独立运行；再收集实际 coverage profile，按未覆盖语句补测。
