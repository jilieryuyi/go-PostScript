# Increment 326 — Cross-type integer/real dictionary key equality

## Goal
Align dictionary numeric-key identity with PostScript numeric equality: an integer and a real representing the same mathematical value identify one key.

## Evidence and audit
- Adobe PostScript Language Reference, third edition, `eq` operator: integers and reals compare freely and are equal when they represent the same mathematical value.
- Current `equalDictionaryKey` rejects all different `Kind` values before numeric comparison, so integer `1` and real `1.0` are distinct dictionary keys.
- Existing tests cover same-kind real equality, NaN rejection, signed zero, infinities, and adjacent real values, but not integer/real aliases.

## Scope
- Extend existing `object/object_test.go`; no new test file.
- Add exact integer/real equality cases, including signed zero, negative values, exactly representable large integers, and int64 boundary values.
- Add non-equality cases for fractional reals, adjacent large integers that collapse to the same float64, and out-of-range float64 values.
- Verify Put replacement, Get through either numeric representation, Delete through the opposite representation, and CopyFrom replacement without duplicate entries.
- Update `object/dictionary.go` with exact cross-type comparison; do not convert an arbitrary int64 to float64 and compare, because that can collapse distinct integers above 2^53.
- Keep integer/integer and real/real behavior unchanged; NaN remains rejected by key validation.

## Checklist
- [x] Audit numeric key equality and consult the PostScript language reference.
- [x] Add `TestDictionaryIntegerAndRealKeysShareExactNumericIdentity` and `TestDictionaryCopyFromMergesIntegerAndRealNumericAliases` to existing `object/object_test.go`; no new test file.
- [x] Implement exact integer/real key equality in `object/dictionary.go`, with finite/integral/range checks before conversion.
- [ ] Run gofmt, focused object tests, and `go test ./...`; not executed. A local clone attempt was blocked by unavailable DNS/network, and CI exposed no test steps; runtime validation remains unverified.
- [x] Archive implementation outcome and CI diagnosis in development status and log.
- [x] CI runner startup failure and missing execution evidence recorded; development continues.

## Validation
Integer `i` and real `f` compare equal only when `f` is finite, integral, within the int64 range, and converting `f` to int64 yields exactly `i`. In particular, do not let float64 rounding merge distinct int64 values.
