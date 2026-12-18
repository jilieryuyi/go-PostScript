# Parser slice-clone capacity-tail coverage increment 23 — 2026-12-18

> Target branch: `main`
> Scope: verify full-capacity cloning in the nil slice-region registry fallback paths.
> Test organization: extend the existing `parser/parser_test.go`; do not create another test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P23-01 | Review capacity-vs-length behavior in both fallback branches | Completed (static) | Confirm clone copies through `cap(slice)`, not only `len(slice)` |
| P23-02 | Add `[]any` capacity-tail regression test | Completed (code added) | Hidden capacity-tail interface element and nested byte slice are detached |
| P23-03 | Add `[]byte` capacity-tail regression test | Completed (code added) | Capacity tail is retained and detached |
| P23-04 | Keep parser tests consolidated | Completed | All cases remain in `parser/parser_test.go` |
| P23-05 | Run parser/full tests and collect coverprofiles | Not completed | Requires a working Go runner |
| P23-06 | Archive plan and rolling status documents | Completed | This increment is referenced by project records |

## Findings and change

- Both fallback branches allocate with the original length and capacity, then copy/clone the full capacity range.
- The previous increment exercised only slices whose length equaled capacity. Added two subtests to `TestCloneTokenValueWithoutSliceRegionRegistry`:
  - `interface slice capacity tail`: verifies len/cap preservation, recursively cloned nested bytes stored beyond the visible length, and detachment of a hidden interface element.
  - `byte slice capacity tail`: verifies the hidden byte tail remains present and does not alias caller storage.
- No production code was changed and no test file was added.

## Verification boundary

- The test update is committed to `main`; this is source-control evidence only.
- Go execution, race, fuzz, vet, and coverprofiles remain unverified. Do not mark the 100% Lexer / Parser coverage goal complete without actual reports.

### 增量 23 执行通道复核

- 代码提交触发 Go CI #1408（Run `50251256174`）与 Runner Diagnostic #729（Run `50251256211`）；两个 Job 均 completed/failure，但 Jobs API 返回 `steps=null`、`logs_url=null`。
- 没有 checkout、setup-go、测试命令或 coverage artifact 证据；该失败属于 Runner 启动前故障，不能归类为源码测试失败或通过。
- 本轮不重复重试相同的无步骤 Job；P23-05 保持未完成，等待可执行 Runner / 本地网络恢复。
