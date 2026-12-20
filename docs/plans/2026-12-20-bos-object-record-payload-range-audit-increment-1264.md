# Increment 1264 — BOS object-record and payload-range audit

Date: 2026-12-20
Branch: `main`
Status: source audit complete; execution validation pending.

## Objective
Continue the parser-coverage work by auditing binary object sequence record boundaries, string/name payload ranges, subsidiary records, and array references across all four BOS encodings. Identify concrete malformed-input acceptance or rejection inconsistencies before changing runtime behavior.

## Checklist
- [x] Review standard (4-byte) and extended (8-byte) header parsing, declared-size checks, truncation handling, and cursor advancement; existing `TestLexBinaryObjectSequenceHeaderLengthAndCursorBoundaries` covers both header forms across all four token variants.
- [x] Trace string/name payload offset+length arithmetic; replaced uint32-narrowing check with overflow-safe uint64 range validation. Shared/overlapping payload-region audit completed.
- [x] Verify subsidiary records are parsed/validated and array references are aligned and bounded to the object-record region; existing module tests cover unreachable invalid records, shared/cyclic references, exact-end bounds, and character-data targets.
- [x] Confirm the BOS record-boundary, shared/overlapping character-data, and array-reference regression matrices exercise token types 128–131 (BE, LE, BE-native-real, LE-native-real).
- [x] Added focused wide-payload-length regression cases to existing `lexer/lexer_test.go`; no new test file.
- [x] Fixed the demonstrated BOS payload range narrowing defect in `lexer/binary.go`.
- [ ] Run gofmt, focused tests, `go test ./...`, 100% lexer/parser statement coverage, race, fuzz, and vet when an execution runner is available.
- [x] Rechecked CI #3396 (run `50565121521`) for test commit `d2407bf`; its sole `test` job remains queued with no steps/logs. Preserve it; no further Go-source push until it starts/completes.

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
- [x] Completed standard/extended header arithmetic, record-region alignment/overlap, subsidiary-record validation, array-reference bounds, and all four encoding variants.
- [ ] Tests and CI validation pending; no local Go execution runner is available in this session.


## Progress update — follow-up audit
- [x] Reviewed `scanBinaryObjectSequence` standard and extended header parsing, declared total-size checks, payload truncation checks, and cursor advancement.
- [x] Reviewed `decodeBinaryObjectSequence` record-region discovery, including the earliest non-empty name/string offset and 8-byte alignment.
- [x] Confirmed existing grouped Lexer tests cover shared/contained/partially overlapping character-data ranges, record/data overlap rejection, subsidiary records (including unreachable invalid records), shared/cyclic array references, and array targets crossing into character data.
- [x] Confirmed these boundary matrices cover BOS token types 128–131, including BE/LE and native-real variants.
- [ ] Execution validation remains pending: CI #3396 run `50565121521` is queued; job `156024275217` has no steps/logs. No test pass is claimed.
- [x] Follow-up PLRM object-attribute/unused-field conformance audit completed under Increment 1265; no further production defect established.
