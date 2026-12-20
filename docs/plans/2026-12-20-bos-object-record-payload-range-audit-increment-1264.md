# Increment 1264 — BOS object-record and payload-range audit

Date: 2026-12-20
Branch: `main`
Status: planned; audit not yet completed.

## Objective
Continue the parser-coverage work by auditing binary object sequence record boundaries, string/name payload ranges, subsidiary records, and array references across all four BOS encodings. Identify concrete malformed-input acceptance or rejection inconsistencies before changing runtime behavior.

## Checklist
- [ ] Trace BOS header parsing and total-size arithmetic for standard and extended headers.
- [x] Trace string/name payload offset+length arithmetic; replaced uint32-narrowing check with overflow-safe uint64 range validation. Shared/overlapping payload-region audit remains pending.
- [ ] Verify every subsidiary record and array reference is constrained to the object-record region.
- [ ] Compare big/little-endian and native/non-native real variants.
- [x] Added focused wide-payload-length regression cases to existing `lexer/lexer_test.go`; no new test file.
- [x] Fixed the demonstrated BOS payload range narrowing defect in `lexer/binary.go`.
- [ ] Run gofmt, focused tests, `go test ./...`, 100% lexer/parser statement coverage, race, fuzz, and vet when an execution runner is available.
- [ ] Recheck CI #3394 before any Go-source push; do not claim queued/cancelled runs as validation.

## Constraints
- Keep development on `main`.
- Preserve the pending CI run while it is queued; documentation-only plan/status updates do not match the Go CI path filters.
- CI failures or infrastructure blockage do not cancel independent code review and planning, but test success must remain evidence-based.
- Keep tests grouped by module.

## Current blocker
Go CI #3394 (run ID `50564722983`) targets source commit `f302b9712d9eef11cc63e65024674db38563b045`; its only `test` job (ID `156023010160`) is queued with no steps or logs. No local clone/test execution is available in this session. This plan does not claim any test result.


## Progress update — 2026-12-20
- [x] Audited BOS string/name offset and length checks; found `uint32(len(payload))` narrowed host lengths above 4 GiB.
- [x] Added `binaryPayloadRangeFits` using uint64 subtraction-based bounds checks, avoiding both narrowing and offset+length overflow.
- [x] Applied the helper to both BOS name and string payload references.
- [x] Added regression cases to the existing `lexer/lexer_test.go`, including payload lengths above `math.MaxUint32`.
- [ ] Remaining: standard/extended header arithmetic, record-region alignment/overlap, subsidiary records, array reference bounds, and all encoding variants.
- [ ] Tests and CI validation pending; no local Go execution runner is available in this session.
