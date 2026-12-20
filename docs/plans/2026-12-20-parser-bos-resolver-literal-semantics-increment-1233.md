# Increment 1233 — Preserve BOS encoded-name literal semantics

Date: 2026-12-20
Branch: `main`

## CI evidence
Go CI #3335 parser logs show that when a BOS Type 3 object contains an `EncodedSystemName{Literal:true}` and the resolver returns a name, the AST is emitted as executable `Name`. Existing tests `TestParseSharedBOSRootsRepeatedIndexMissThenHit` and `TestParseSharedCyclicBOSRootsRepeatedIndexMissThenHit` expect a resolved `LiteralName`, matching the encoded literal bit. The implementation currently replaces the encoded payload with a string before deriving kind/executability, losing that bit.

## Tasks
- [x] Preserve the encoded Type 3 literal bit across successful resolver lookup before replacing the payload.
- [x] Ensure resolved literal names become `LiteralName` and non-executable; resolved executable names remain `Name` and executable.
- [x] Add table-driven literal/executable resolver regression cases in existing `parser/parser_test.go`; no new test file.
- [ ] Keep resolver miss behavior and Type 6 immediately-evaluated semantics unchanged.
- [ ] Verify parser tests and exact Parser 100.0% statement coverage, then full CI/race/fuzz/vet.
- [ ] Update plan/status with measured CI results.

## Status
Implementation and regression test committed. Runtime validation remains pending; latest main CI is being reconciled.
