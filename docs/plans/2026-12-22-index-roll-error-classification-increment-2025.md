# Increment 2025 — Index and roll error classification

## Scope
Align index and roll operand-range failures with the PostScript `rangecheck` classification while preserving the VM's typed stack-underflow error. Verify failure atomicity for every classification.

## Implementation
- `operatorIndex` emits an explicit `rangecheck` classification for negative and out-of-range indices.
- `operatorRoll` emits an explicit `rangecheck` classification for negative and excessive roll counts.
- Operand underflow continues to return `ErrStackUnderflow`.
- No change to malformed operand type/payload handling in this increment.

## Tests
- Added `TestIndexAndRollErrorClassificationAndAtomicity` to vm/vm_test.go.
- Covers index/roll underflow, negative range, excessive range, and exact stack preservation on all failures.

## Validation
- [ ] Local gofmt, focused/full tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Hosted CI terminal result.
- Local Go execution is unavailable in this workflow; hosted CI is pending.
