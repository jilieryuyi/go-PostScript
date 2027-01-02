# Increment 421 — Dictionary CopyFrom true partial-overlap regression

## Goal
Tighten the Increment 420 regression so source and destination Entry slices overlap in their live element ranges, not merely share one backing array.

## Audit
- Re-read TestDictionaryCopyFromOverlappingEntryStorageIsolated from Increment 420.
- Its destination slice was sharedBacking[:1] and source slice was sharedBacking[1:3]: the views shared a backing allocation but their live index ranges were adjacent, not overlapping.
- This did not fully exercise the scenario claimed by the test name and plan.
- CopyFrom takes detached Entries snapshots before normalization and merging, so a true overlap at a live Entry index must remain safe.

## Changes
- Change destination.entries to sharedBacking[:2] and source.entries to sharedBacking[1:3].
- Both dictionaries now include the exact same live Entry at shared index 1.
- Preserve assertions for merged order, independent committed storage, and immunity to direct mutation of the original shared array.
- No production code changes and no new test files.

## Checklist
- [x] Audit Increment 420 slice bounds and identify that live ranges were adjacent, not overlapping.
- [x] Correct test setup to use genuinely overlapping live ranges.
- [x] Verify expected merged entries include destination-only, shared, and source-only keys in order.
- [x] Retain direct mutation checks against the original shared backing array.
- [x] Keep test in object/object_test.go; no new test file.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [x] Push CI 已检查：Runner Diagnostic Run 50392783237 与 Go CI Run 50392782882 均 completed/failure；Runner Job 155474860902、Go CI Job 155474859264 均 steps=null，未取得 Go 测试日志。无法判断测试是否执行或失败原因；gofmt/本地测试仍未验证。CI 故障不阻塞后续开发。

## Validation targets
- Destination and source live Entry ranges overlap at one shared index.
- CopyFrom returns the expected merged ordered snapshot.
- The committed destination does not retain the original shared backing array.
- Mutating the original backing array cannot change destination Entries or Get results.
