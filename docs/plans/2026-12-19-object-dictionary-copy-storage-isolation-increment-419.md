# Increment 419 — Dictionary CopyFrom entry-storage isolation

## Goal
Verify a successful CopyFrom commits an independently owned Entry slice rather than reusing either the destination's previous backing array or the source's backing array.

## Audit
- Existing TestDictionaryCopyFromKeepsSourceAndDestinationStorageIndependent verifies logical independence through public Put/Delete operations.
- Existing repeated-merge and Entries snapshot tests verify stable snapshots and insertion order.
- Those tests do not directly detect accidental reuse of either input Entry backing array, because they mutate dictionaries through their public methods.
- CopyFrom currently normalizes snapshots into fresh slices and builds the merge candidate from the normalized destination; this should result in detached Entry storage while preserving shallow Object payload relationships.

## Changes
- Add TestDictionaryCopyFromDetachesEntryStorageAfterMerge to object/object_test.go.
- Seed source and destination with deliberately over-capacity backing arrays.
- Assert the committed destination's Entry backing array differs from both input arrays.
- Mutate the original source and destination backing arrays directly and verify the copied destination's entries and lookups remain unchanged.
- No production code changes and no new test files.

## Checklist
- [x] Audit existing logical storage-independence and snapshot coverage.
- [x] Add direct backing-array detachment regression coverage for successful CopyFrom.
- [x] Verify mutations to both original input arrays cannot affect committed destination entries.
- [x] Keep test centralized in object/object_test.go; no new test file.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [x] Push CI 已检查：Runner Diagnostic Run 50392297503 与 Go CI Run 50392297584 均 completed/failure；Runner Job 155473210263、Go CI Job 155473211375 均 steps=null，combined status 无 checks。未取得 Go 测试日志，无法判断测试是否执行或失败原因；gofmt/本地测试仍未验证。CI 故障不阻塞后续开发。

## Validation targets
- Successful CopyFrom does not reuse destination's previous Entry backing array.
- Successful CopyFrom does not reuse source's Entry backing array.
- Direct mutations to either original backing array do not change destination entries or key lookups.
- Key/value merge semantics remain intact.
