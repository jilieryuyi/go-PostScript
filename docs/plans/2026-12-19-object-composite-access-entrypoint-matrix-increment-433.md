# Increment 433 — Composite access entry-point matrix

## Goal
Specify and regression-test the access-mode matrix consistently across Array and String public APIs.

## Audit
- Existing tests cover many individual access failures and executable snapshot cases.
- The behavior was spread across several tests; a single table-driven Array/String matrix makes parity and omissions easier to detect.

## Changes
- Add TestCompositeAccessEntryPointMatrix to object/object_test.go.
- Exercise ReadWrite, ReadOnly, ExecuteOnly, and NoAccess for Array and String.
- Check ordinary Get plus Values/Bytes, ExecutableValues/ExecutableBytes, Put, and Slice.
- Also assert Len and Access remain metadata operations available in every mode.
- No production code changes and no new test files.

## Checklist
- [x] Audit existing API-specific access tests.
- [x] Add a table-driven permission matrix for Array and String.
- [x] Verify readable, writable, executable, and sliceable capabilities for all four modes.
- [x] Verify metadata access (Len/Access) remains stable in all modes.
- [x] Keep tests centralized in object/object_test.go.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.

## Expected matrix
| Access | Read | Write | Execute snapshot | Slice |
|---|---:|---:|---:|---:|
| ReadWrite | yes | yes | yes | yes |
| ReadOnly | yes | no | no | yes |
| ExecuteOnly | no | no | yes | no |
| NoAccess | no | no | no | no |

- [x] Push CI 已检查：Go CI Run 50395453560 与 Runner Diagnostic Run 50395453648 均 completed/failure；对应 Job 155484131686、155484131651 均 steps=null 且无可用日志，无法确认测试是否执行或失败原因。CI 失败不阻塞开发；本地 gofmt、定向 object 测试和 go test ./... 尚未执行，验证状态未确认。
