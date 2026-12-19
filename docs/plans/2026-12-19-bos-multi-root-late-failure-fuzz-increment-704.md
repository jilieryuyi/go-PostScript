# Increment 704 — BOS multi-root late-failure atomicity fuzz

Date: 2026-12-19
Branch: main
Status: Implementation complete; validation pending

## Objective
Strengthen coverage of BOS materialization when a declared root list contains a variable-length valid prefix followed by a malformed root. Existing table tests cover a single valid root followed by one malformed integer; this increment broadens the prefix length and malformed record classes while checking that no partial Program escapes.

## Planned work
- [x] Archived this plan before implementation.
- [x] Added bounded `FuzzParserBOSMultiRootLateFailureAtomicity` to existing `parser/parser_test.go`; no new test file.
- [x] Varies one to six valid declared roots and their integer values before the malformed root.
- [x] Covers malformed integer payload, string length mismatch, invalid array-reference payload, and unsupported object type with exact error messages and token position.
- [x] Verifies nil Program, unchanged BOS cursor, depth restoration, and identical cached error on repeated Parse.
- [x] Verifies caller-owned object records remain unchanged and no partial Program is observable.
- [x] Updated plan, development plan, status, and log; implementation and validation are tracked separately.
- [ ] Do not claim formatting, Go tests, fuzz, race, vet, or coverage passed unless actually run.

## Scope
No production changes unless this test exposes a reproducible defect. Existing parser test module remains consolidated in `parser/parser_test.go`.


## Implementation record
- Fuzz test commit: `08d90dcffc6cea49c92e9ff61ef4a3b99582ac25`.
- No production code changes and no additional test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
