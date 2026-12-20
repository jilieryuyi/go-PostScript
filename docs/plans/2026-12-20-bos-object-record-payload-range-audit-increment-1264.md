# Increment 1264 — BOS object-record and payload-range audit

Date: 2026-12-20
Branch: `main`
Status: planned; audit not yet completed.

## Objective
Continue the parser-coverage work by auditing binary object sequence record boundaries, string/name payload ranges, subsidiary records, and array references across all four BOS encodings. Identify concrete malformed-input acceptance or rejection inconsistencies before changing runtime behavior.

## Checklist
- [ ] Trace BOS header parsing and total-size arithmetic for standard and extended headers.
- [ ] Trace object-record region discovery when strings/names share, alias, or partially overlap payload ranges.
- [ ] Verify every subsidiary record and array reference is constrained to the object-record region.
- [ ] Compare big/little-endian and native/non-native real variants.
- [ ] Add only demonstrated missing regressions to existing `lexer/lexer_test.go` or `parser/parser_test.go`; do not create per-case test files.
- [ ] Apply production fixes only for a demonstrated semantic defect.
- [ ] Run gofmt, focused tests, `go test ./...`, 100% lexer/parser statement coverage, race, fuzz, and vet when an execution runner is available.
- [ ] Recheck CI #3394 before any Go-source push; do not claim queued/cancelled runs as validation.

## Constraints
- Keep development on `main`.
- Preserve the pending CI run while it is queued; documentation-only plan/status updates do not match the Go CI path filters.
- CI failures or infrastructure blockage do not cancel independent code review and planning, but test success must remain evidence-based.
- Keep tests grouped by module.

## Current blocker
Go CI #3394 (run ID `50564722983`) targets source commit `f302b9712d9eef11cc63e65024674db38563b045`; its only `test` job (ID `156023010160`) is queued with no steps or logs. No local clone/test execution is available in this session. This plan does not claim any test result.
