# Lexer Coverage Tracking

Branch: `main`
Goal: 100.0% statement coverage for the `lexer` package, independently measured with `go tool cover`.

## Current evidence

- Coverage gate: root `coverage.sh` runs the full Go suite and then independently measures Lexer and Parser package coverage.
- Increment 174 added a 620-case BOS fixed-point scale matrix in `lexer/lexer_test.go`.
- Increment 182 extends the existing binary-token error recovery matrix with a Type 149 homogeneous-array reserved-representation case and verifies deterministic cursor recovery.
- Tests remain consolidated in `lexer/lexer_test.go`; no additional Lexer test file was created.

## Acceptance state

- [ ] Run `go test ./lexer`.
- [ ] Generate the Lexer coverprofile and inspect `go tool cover -func` output.
- [ ] Reach and record 100.0% Lexer statement coverage.
- [ ] Run `go test ./...`, Race, Fuzz, and Vet.

**Status:** 100.0% coverage is not measured or accepted. Increment 182 is source-written but execution-unverified. CI Runner failures without Go command logs are not treated as test failures or passes.


## Increment 219 — Unexpected closing delimiter recovery

- [x] 新增 `TestLexUnexpectedClosingDelimiterRecovery`，覆盖独立 `>` 与 `)` 报错后恢复扫描、字节位置及稳定 EOF。
- [x] 修复 `Lexer.Next`：单独的 `>` 和 `)` 产生错误前消费当前字节，避免连续调用 `Next` 永久停留在同一错误字符。
- [x] `>>` 字典结束符保持原有优先识别与行为。
- [ ] 本地 gofmt、`go test ./lexer`、全量测试及 Lexer 覆盖率：尚未执行，未验证。
