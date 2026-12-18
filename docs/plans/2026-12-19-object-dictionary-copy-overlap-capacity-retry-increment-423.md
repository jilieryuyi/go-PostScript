# Increment 423 — Dictionary CopyFrom overlapping-storage capacity retry

## Goal
Cover capacity-failure atomicity and retry when source and destination Entry slices genuinely overlap.

## Audit
- Increment 421 covers successful CopyFrom with partially overlapping live Entry ranges.
- Increment 422 covers malformed-source failure atomicity for overlapping ranges.
- Existing capacity failure/retry tests use ordinary dictionary storage; they do not combine capacity rejection with overlapping source/destination backing storage.

## Changes
- Add TestDictionaryCopyFromOverlappingStorageCapacityFailureIsAtomicAndRetryable to object/object_test.go.
- Build source and destination views over one shared backing array with a shared live Entry.
- Start with destination capacity below the merged unique-entry count and assert CopyFrom fails without mutating either snapshot or the shared array.
- Increase the destination capacity and retry; assert ordered merge success and detached committed storage.
- No production code changes and no new test files.

## Checklist
- [x] Audit overlap success and malformed-key failure coverage.
- [x] Identify missing capacity-failure/retry combination for overlapping slices.
- [x] Add overlapping-storage capacity failure and retry test.
- [x] Assert source, destination, and shared backing storage are unchanged after failure.
- [x] Assert retry succeeds after increasing capacity and result is detached from original storage.
- [x] Keep test centralized in object/object_test.go; no new test file.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [x] Push CI 已检查：Go CI Run 50393294547 与 Runner Diagnostic Run 50393294551 均 completed/failure；Go CI Job 155476626683、Runner Job 155476626039 均 steps=null，未取得 Go 测试日志。无法判断测试是否执行或失败原因；gofmt/本地测试仍未验证。CI 故障不阻塞后续开发。

## Validation targets
- CopyFrom reports the required merged unique-entry count when capacity is insufficient.
- Failed capacity check preserves source/destination snapshots and shared backing array.
- Retry after capacity becomes sufficient succeeds with deterministic insertion order.
- Successful retry commits a detached Entry slice.
