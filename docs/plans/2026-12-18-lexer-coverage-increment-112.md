# Nil system-name resolver function behavior — increment 112 — 2026-12-18

Branch: main
Baseline: 4cfe096ce3e99c836f0e782baa3d9ee89fd4e9e0
Scope: Close a small, explicit Lexer API edge case in SystemNameResolverFunc; keep the test in lexer/lexer_test.go.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L112-01 | Inspect resolver adapter and existing Lexer resolver tests | Completed | Confirm nil function adapter has a dedicated defensive branch |
| L112-02 | Add nil-adapter test to existing Lexer test file | Completed | Calling ResolveSystemName on a nil SystemNameResolverFunc returns empty name and false |
| L112-03 | Keep test organization module-local | Completed | No new test file; test remains in lexer/lexer_test.go |
| L112-04 | Run gofmt, focused Lexer test and full Go suite | Pending | Mark complete only with actual Go command output |
| L112-05 | Measure independent Lexer/Parser statement coverage | Pending | Record actual percentages; 100.0% remains unaccepted until measured |

## Rationale

The adapter method explicitly checks a nil function receiver before invoking it. This is a public defensive behavior and deserves a direct regression test. The test is intentionally small and stays with the existing Lexer tests rather than creating another file.

## Verification boundary

Implementation is committed. The Go CI and Runner Diagnostic jobs both failed before exposing any steps or logs; this is an infrastructure/observability failure, not evidence that the test passed or failed. Do not claim formatting, tests, or coverage passed without command output. CI Runner failures must not block the next planned increment.



### Increment 112 — CI 查询结果

- 测试提交：`5d52ff8f9a3daac6e6708162ce3b61150cae7236`。
- Go CI Run `50292773097`（#1639）与 Runner Diagnostic Run `50292772996`（#1253）均 completed / failure；Jobs API 均返回 `steps=null`、`logs_url=null`。
- 两个 Job 的日志下载均返回 BlobNotFound；没有 Go 命令步骤或测试输出。该 CI failure 不能归因为测试失败，也不能证明测试通过。
- gofmt、focused Lexer test、`go test ./...` 和独立 coverprofile 仍未获得真实执行结果；CI Runner 故障不阻塞下一增量。

