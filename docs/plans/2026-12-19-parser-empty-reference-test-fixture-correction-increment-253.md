# Increment 253 — correct empty BOS reference boundary test fixture

## Goal
Correct the Increment 252 regression fixture so its test indices correspond to actual object-table entries while still exercising the exact end offset.

## Findings
- The committed Increment 252 test creates three objects but iterates object indices 0, 1, and 3.
- The third test iteration therefore indexes outside the slice before the intended end-offset assertion can run.
- This is a test-fixture defect, not evidence of a production Parser defect.

## Scope
- Keep all coverage in the existing `parser/parser_test.go`.
- Use four records: zero-length array refs at indices 0, 1, and 3; a scalar at index 2.
- Assert reference offsets 0, 1, and exactly `len(Objects)` (4).
- Keep invalid negative/past-end offset checks and traversal-path preservation assertions.
- No production change and no additional test file.

## Checklist
- [x] Inspect Increment 252 committed test and identify index/length mismatch.
- [x] Correct fixture to four records and explicitly map object indices 0, 1, 3 to offsets 0, 1, and `len(Objects)`.
- [x] Preserve invalid negative/past-end offset and traversal-path checks.
- [x] Update Increment 252 plan status and cumulative development records.
- [x] Inspect resulting source commit and CI state.

## Validation
- Runtime Go tests are not available in the current workflow; do not claim local execution.
- CI remains diagnostic and non-blocking.

## Status
Fixture correction committed. The regression test structure was inspected after the change; runtime Go validation remains pending.
