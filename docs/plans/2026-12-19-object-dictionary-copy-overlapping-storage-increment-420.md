# Increment 420 — Dictionary CopyFrom overlapping-storage isolation

## Goal
Cover the case where distinct Dictionary values have Entry slices that overlap the same backing array, and verify CopyFrom safely snapshots both sides before committing.

## Audit
- Increment 419 verifies that successful CopyFrom detaches the destination from separate source and destination backing arrays.
- The repository tests did not directly cover two distinct Dictionary instances whose entries slices overlap one shared array.
- CopyFrom reads detached Entries snapshots before normalization and candidate construction; this should make the operation safe even when package-internal construction creates overlapping slices.

## Changes
- Add TestDictionaryCopyFromOverlappingEntryStorageIsolated in object/object_test.go.
- Construct destination.entries and source.entries as overlapping regions of one shared backing array.
- Verify CopyFrom produces the expected ordered merged result and does not retain the shared backing array.
- Mutate all original shared-array regions and verify destination Entries and Get results remain unchanged.
- No production code changes and no new test files.

## Checklist
- [x] Audit separate-array isolation coverage and identify overlapping-slice gap.
- [x] Add overlapping source/destination backing-array regression test.
- [x] Verify committed result remains independent after direct mutation of shared input storage.
- [x] Keep test centralized in object/object_test.go; no new test file.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [ ] Inspect push CI; CI failures do not block subsequent development.

## Validation targets
- CopyFrom reads correct source and destination snapshots when their slices overlap.
- Destination result contains destination-only entries followed by source-only entries in insertion order.
- Mutating the shared input backing array cannot alter the committed destination.
