# Increment 422 — Dictionary CopyFrom overlapping-storage atomic failure

## Goal
Verify CopyFrom remains atomic when distinct source and destination dictionaries have genuinely overlapping Entry slices and the source-only region contains a malformed key.

## Audit
- Increment 421 covers successful CopyFrom with partially overlapping live Entry ranges.
- Existing malformed-key atomicity tests cover ordinary independent storage, not the combination of overlap and late source validation failure.
- CopyFrom must reject the malformed source without mutating either dictionary or the shared backing array.

## Changes
- Add TestDictionaryCopyFromOverlappingStorageMalformedSourceIsAtomic to object/object_test.go.
- Construct destination.entries = sharedBacking[:2] and source.entries = sharedBacking[1:3].
- Keep the shared overlapping entry valid; put a malformed key in the source-only region.
- Assert the error leaves both snapshots, the entire shared backing array, and both slice headers/storage identities unchanged.
- No production code changes and no new test files.

## Checklist
- [x] Audit successful overlap coverage and existing malformed-key atomicity coverage.
- [x] Add malformed source-only key case with genuine partial overlap.
- [x] Assert destination and source snapshots remain unchanged.
- [x] Assert original shared backing array remains byte-for-byte equivalent at Entry value level.
- [x] Assert failed operation preserves both original slice headers/storage references.
- [x] Keep test centralized in object/object_test.go; no new test file.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [x] Push CI 已检查：Go CI Run 50393035355 与 Runner Diagnostic Run 50393035371 均 completed/failure；Go CI Job 155475727278、Runner Job 155475726586 均 steps=null，未取得 Go 测试日志。无法判断测试是否执行或失败原因；gofmt/本地测试仍未验证。CI 故障不阻塞后续开发。

## Validation targets
- Malformed source-only key is rejected.
- Failed CopyFrom does not partially normalize or replace destination entries.
- Neither source nor destination backing storage is modified by the failed operation.
