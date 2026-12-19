# Increment 699 — Homogeneous-number-array bounded payload fuzzing

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Add property-style coverage for the parser's HomogeneousNumberArray branch. Keep the fuzz target in the existing Parser test file and bound generated input size so fuzz cases remain deterministic and cheap.

## Planned work
- [x] Archived this plan before implementation.
- [x] Added bounded `FuzzParseHomogeneousNumberArrayPayloadKinds` to `parser/parser_test.go`; fuzz input is capped at 16 bytes and maps to int64, float64, string, nil, and bool payloads.
- [x] Asserted accepted arrays produce one literal ArrayNode with ordered AtomNode values, kinds, and source positions.
- [x] Asserted rejected arrays return a positioned SyntaxError and no partial Program; repeated Parse calls return the identical cached error.
- [x] Reused the existing focused depth-boundary tests rather than duplicating them in the fuzz target.
- [x] Kept the fuzz target property-focused and removed the redundant Increment 698 test block after discovering equivalent table-driven and depth coverage already existed.
- [x] Updated plan, status, and development log; implementation and validation are tracked separately.
- [ ] Run gofmt and Go tests/fuzz/race/vet/coverage only where an executable Go environment is available; do not claim unexecuted checks passed.

## Test organization
Keep all Parser tests in `parser/parser_test.go`; no new test file and no production change unless a reproducible defect is found.

## Implementation record
- Test commit: `798fbbd8cc10a1b3254a62c6ede530eaa3710337`.
- Cleanup commit removing duplicate Increment 698 test block: `40561cf5e1d2b054ea5d183f438d821614943415`.
- No production code changes and no additional test file.
- [ ] gofmt, focused/full tests, fuzz execution, race, vet, and coverage remain unexecuted; no pass is claimed.

## CI observation
- Go CI run `50448970552` (#2516) and Runner Diagnostic run `50448970503` (#2130) completed with `failure`. Both Jobs API records expose empty `steps` arrays; no Go command output is available. Failure cause is unconfirmed; no test pass is claimed and CI failure does not block continued development.
