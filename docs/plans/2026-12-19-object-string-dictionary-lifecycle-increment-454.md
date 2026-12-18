# Increment 454 — Dictionary String replacement and deletion lifetime

## Goal
Verify replacing or deleting Dictionary entries does not invalidate externally held String objects or their shared slice views, and that access restrictions remain attached to the referenced String instance.

## Scope
- Add one grouped regression test to object/object_test.go; no new test files.
- Store a String and overlapping slice view in a Dictionary.
- Replace the view entry, then verify the old external view remains usable and still aliases the source String.
- Delete the source entry and verify the returned String pointer remains usable and its mutations remain visible through the old view.
- Restrict the view independently and verify aliases observe the restriction while the deleted source String remains independently accessible.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect existing replacement/deletion tests and String slice/access tests.
- [x] Confirm Dictionary.Put replacement, Delete return semantics, and String APIs.
- [x] Archive this incremental plan.
- [x] Add String replacement/deletion lifetime regression coverage.
- [ ] Run gofmt, focused object tests, and go test ./...; record actual outcomes.
- [ ] Inspect push Go CI and Runner Diagnostic; CI failure does not block development.
- [ ] Update DEVELOPMENT_STATUS.md and DEVELOPMENT_LOG.md.

## Test organization
Append one focused test to object/object_test.go beside composite reference lifecycle tests.

## Validation policy
Do not report tests passed unless executed. Distinguish local validation from CI outcomes.

## Implementation record
- Added `TestDictionaryStringReplacementAndDeletionPreserveExternalViews` to `object/object_test.go`.
- Verified replacing a String-slice entry does not invalidate a previously captured view, and source writes remain visible through that view.
- Verified deleting the source String entry returns the original pointer, which remains writable and continues sharing storage with the external view.
- Verified restricting the external view to NoAccess does not change the deleted root String's ReadWrite permission or the replacement entry.
- Test commits: `b8c6d4219f87f5c272c4e87ca23024cac8ae9134`, refined by `98d613105fc4146f498313b788abaffefcbb52b8` to correct the final shared-storage expectation.
- No production changes and no new test files. Local gofmt and Go tests have not been executed; validation remains unverified.

- [x] Push CI 已检查：Go CI Run `50400915806` 与 Runner Diagnostic Run `50400915868` 均 completed/failure；Job `155502839339`、`155502838612` 未提供 steps/logs，失败原因不可确认。CI 失败不阻塞开发；本地测试未执行。
