# Increment 1126 — negative BOS array-reference range validation precedence

- **Branch:** `main`
- **Status:** planned; implementation and CI verification pending.
- **Context:** `binaryObjectNodeWithResolverBudgetDepthImpl` deliberately rejects negative array-reference offset/length before comparing the optional uint16 length metadata, before cycle closure, and before depth shortcuts. Existing tests cover negative components only when metadata is unspecified (zero); they do not lock the precedence when metadata is non-zero and disagrees with the malformed negative range.
- [ ] Extend the existing `TestBinaryObjectNodeRejectsNegativeRangesBeforeCycleAndDepthShortcuts` table in `parser/parser_test.go` with negative offset and negative length cases whose non-zero BOS length metadata would otherwise mismatch.
- [ ] Assert the negative-range diagnostic wins over the metadata-mismatch diagnostic, at the original source position.
- [ ] Retain assertions that traversal-path marks are unchanged; no new test file.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable test access is available; do not mark unexecuted tests as passed.
- [ ] Recheck Increment 1125 Go CI and Runner Diagnostic status; classify queued/pending runner states separately from source failures.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
