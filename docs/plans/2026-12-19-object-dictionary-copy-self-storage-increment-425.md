# Increment 425 — Dictionary CopyFrom self-copy storage stability

## Goal
Strengthen the self-copy no-op contract by checking the Entry slice's backing storage and dimensions, not only its logical contents.

## Audit
- Existing self-copy coverage verifies success and unchanged entries.
- The implementation returns early when source and destination are the same dictionary, before snapshot normalization or candidate construction.
- No existing assertion directly protects the original entries backing-array identity and spare capacity.

## Changes
- Add TestDictionaryCopyFromSelfCopyPreservesEntryStorage to object/object_test.go.
- Seed a dictionary with two entries and spare Entry slice capacity.
- Capture the entries snapshot, length, capacity, and first-element address.
- Verify self-CopyFrom preserves all four properties.
- No production code changes and no new test files.

## Checklist
- [x] Audit existing self-copy tests and implementation fast path.
- [x] Add backing-storage stability regression test.
- [x] Assert logical entries remain unchanged.
- [x] Assert slice length and capacity remain unchanged.
- [x] Assert the original backing-array identity is retained.
- [x] Keep related dictionary tests centralized in object/object_test.go.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [x] Push CI 已检查：Go CI Run 50393835584 与 Runner Diagnostic Run 50393835961 均 completed/failure；Go CI Job 155478536347、Runner Job 155478536737 均 steps=null 且无可下载日志，无法判断测试是否执行或失败原因。CI 失败不阻塞开发；gofmt、定向 object 测试和 go test ./... 仍未在本地执行，验证状态未确认。

## Validation targets
- Self-CopyFrom succeeds for a writable dictionary.
- Entry values/order remain unchanged.
- The operation does not replace or resize the original entries slice.
- Runtime test execution remains explicitly unverified until a runner provides usable logs.
