# Increment 394 — 字典 copy 权限矩阵与元数据读取

## Goal
Complete permission-boundary coverage for dictionary `copy`, `length`, and `maxlength`.

## Scope
- Add tests to existing `vm/vm_test.go`; no new test file.
- Exercise all 16 source/destination access-mode combinations for dictionary copy.
- Copy succeeds only when the source is readable (ReadWrite/ReadOnly) and destination is writable (ReadWrite); all other combinations must fail atomically.
- Verify successful copy returns the destination and copies entries; failures preserve operands and destination entries.
- Verify `length` and `maxlength` remain readable for all four access modes and do not mutate the dictionary.
- No production changes.

## Checklist
- [x] Fetch latest main and inspect copy/length/maxlength implementations and existing coverage.
- [x] Add 16-case copy permission matrix to existing VM tests.
- [x] Assert successful copy result and destination contents.
- [x] Assert denied copy preserves operands and destination entries.
- [x] Assert length/maxlength metadata reads across all four access modes.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Run gofmt, focused VM tests, and go test ./...; execution unavailable through GitHub editing workflow.
- [ ] Inspect push CI; CI/Runner issues remain non-blocking.

## Validation targets
- 16 source/destination access combinations explicitly exercised.
- Only readable-source + ReadWrite-destination combinations succeed.
- Every rejected copy is atomic.
- length and maxlength succeed without mutation for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess.
