# Increment 424 — Dictionary CopyFrom overlapping-storage name-alias normalization

## Goal
Verify name/string key canonicalization and deduplication remain deterministic when source and destination Entry slices genuinely overlap.

## Audit
- Existing tests cover string/name alias normalization and overlapping-storage success, malformed-key failure, and capacity retry independently.
- No existing test combines partially overlapping storage with duplicate name aliases at the exact post-normalization capacity boundary.

## Changes
- Add TestDictionaryCopyFromOverlappingStorageNormalizesNameAliasesAtCapacity to object/object_test.go.
- Construct destination.entries = sharedBacking[:2] and source.entries = sharedBacking[1:3].
- The source view contains string/name aliases for the same key; normalization must retain the first key position and the last value.
- Verify the merge succeeds at destination capacity 2, preserves deterministic destination order, does not mutate shared input storage, and commits detached storage.
- No production code changes and no new test files.

## Checklist
- [x] Audit alias normalization and overlap tests to identify the missing combined boundary.
- [x] Add partially overlapping source/destination alias normalization test.
- [x] Assert exact-capacity merge succeeds after canonical deduplication.
- [x] Assert first canonical key position and last source value are retained.
- [x] Assert shared input backing storage is unchanged and committed storage is detached.
- [x] Keep test centralized in object/object_test.go; no new test file.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [x] Push CI 已检查：Go CI Run 50393550782 与 Runner Diagnostic Run 50393550810 均 completed/failure；Go CI Job 155477524106、Runner Job 155477522699 均 steps=null，未取得 Go 测试日志。无法判断测试是否执行或失败原因；gofmt/本地测试仍未验证。CI 故障不阻塞后续开发。

## Validation targets
- Equivalent StringKind/NameKind/LiteralNameKind keys collapse to one dictionary identity.
- CopyFrom succeeds when normalized unique entries exactly fit capacity.
- Source/destination insertion semantics and shared storage remain stable.
