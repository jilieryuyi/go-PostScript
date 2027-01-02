# Increment 1948 — cvi/cvr conversion boundary audit

## Scope
Review `cvi` and `cvr` conversion paths for runtime payload validation, numeric boundaries, finite-value requirements, string access, parse failures, and operand-stack atomicity.

## Findings
- `cvi` accepts integer, real, and numeric string operands. Real values are truncated toward zero and rejected when NaN, infinite, or outside int64 range.
- Decimal string conversion truncates toward zero without routing through float64, preserving exact int64 boundary behavior. Existing cases cover int64 min/max, fractional boundary values, exponents, and malformed/overflowing text.
- `cvr` accepts integer, real, and numeric string operands, and rejects NaN/infinite results.
- Both operators validate string read access through the shared string operand/parser path and only replace the operand after successful conversion.
- Added cases to the existing `TestConversionsAndAccessFailuresPreserveOperands` table for malformed integer/real runtime payloads, inaccessible strings, and NaN/positive/negative infinity on `cvr`.
- Strengthened that shared failure test to compare the complete operand stack before and after failure, rather than checking depth alone.
- Tests remain grouped in `vm/vm_test.go`; no new test file and no production-code change.

## CI and validation
- Test commit: `87216cd61ff02def1035992e07cce9b414a64cb8`.
- Commit-specific workflow lookup has not yet returned a run.
- Earlier conversion audit runs #5350, #5351, and #5352 were still queued at the last check; their jobs had not started.
- No local Go execution is claimed. gofmt, focused/full tests, Race, configured Fuzz, Vet, and hosted CI remain pending.

## Status
Boundary audit and regression-test additions complete; validation pending.
