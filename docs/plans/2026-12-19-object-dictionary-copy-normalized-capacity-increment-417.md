# Increment 417 — Dictionary Copy normalized capacity boundaries

## Goal
Verify CopyFrom capacity decisions are based on the normalized merge result, not raw legacy destination entry count, and preserve atomicity when the normalized result still exceeds capacity.

## Audit
- Increment 416 made CopyFrom normalize both source and destination snapshots before merging.
- Capacity is checked after destination/source alias deduplication and merge.
- Existing tests cover ordinary capacity overflow and destination normalization separately, but did not combine legacy duplicate destination entries with exact-fit and post-normalization overflow/retry boundaries.

## Changes
- Extend object/object_test.go with two subtests in TestDictionaryCopyFromNormalizedCapacityBoundariesAndRetry.
- Exact-fit case: three raw destination entries include two equivalent aliases; after normalization and source merge, exactly three logical entries fit capacity 3.
- Overflow case: normalized destination plus two source-only keys requires four entries for capacity 3; assert source and destination snapshots remain unchanged.
- Delete a destination-only entry after the failed attempt and retry the same copy; assert exact-capacity success and stable insertion order.
- No production code changes and no new test files.

## Checklist
- [x] Audit normalized candidate capacity behavior and existing tests.
- [x] Cover normalized merge exactly filling destination capacity.
- [x] Cover overflow after normalization and verify source/destination atomicity.
- [x] Cover deletion freeing a slot and successful retry.
- [x] Keep tests centralized in object/object_test.go.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [x] Push CI 已检查：Go CI Run 50391790287 与 Runner Diagnostic Run 50391790319 均 completed/failure；Go CI Job 155471406459、Runner Job 155471406058 均 steps=null，combined status 无 checks。未获得 Go 测试日志，不能据此认定代码测试失败或通过；gofmt/测试执行仍未验证。CI 故障不阻塞后续开发。

## Validation targets
- Raw duplicate destination aliases are counted once for capacity.
- A normalized result of exactly capacity succeeds.
- A normalized result above capacity fails without mutation.
- Deleting a destination-only entry permits retry with the same source and yields the expected ordered result.
