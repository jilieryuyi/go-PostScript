# Increment 700 — BOS declared-root and referenced-tail isolation fuzzing

Date: 2026-12-19
Branch: main
Status: Implementation complete; validation pending

## Objective
Add a focused property test for the interaction between the BinaryObjectSequence declared top-level root count, array references into the object-table tail, and malformed records that are present but unreachable. Existing table-driven tests cover these behaviors independently; this increment checks their composition.

## Planned work
- [x] Archived this plan before implementation.
- [x] Added bounded `FuzzParseBOSDeclaredRootReferencedTailIsolation` to the existing `parser/parser_test.go`; input is capped at 12 bytes and generated payload at 8 objects.
- [x] Generates a single declared array root whose valid reference range extends into the object-table tail beyond the declared root prefix.
- [x] Places an unsupported reserved object after the referenced range and asserts it remains ignored.
- [x] Asserts materialized children preserve order, integer values, and shared BOS source span.
- [x] Generates out-of-range offsets, overlong ranges, negative offsets, and negative lengths; asserts exact positioned SyntaxError, zero Node, and unchanged parser cursor.
- [x] Kept the fuzz target in the existing Parser test file; no new test file or production changes.
- [x] Updated plan, status, and development log; implementation and validation remain separate.
- [ ] Run gofmt, Go tests, fuzz, race, vet, and coverage only in a runnable Go environment; do not claim unexecuted checks passed.

## Scope
This increment is specifically the interaction of declared roots and referenced object-table tails. Do not duplicate existing cycle, depth, generic invalid-payload, or simple top-level-count tests.

## Implementation record
- Fuzz test commit: `863dc8f00420375aed1951843bafb8b1a6eb3c13`.
- Boundary correction commit: `8a801faf23b759188f0796e2e1f4a6314e57aba2`.
- Error-result assertion hardening commit: `40f267cc83ac082e0dc43c83a32c1c8faa7c41f5`.
- No production code changes and no additional test file.
- [ ] gofmt, focused/full tests, fuzz execution, race, vet, and coverage remain unexecuted; no pass is claimed.

## CI observation
- Go CI run `50449149783` (#2517) and Runner Diagnostic run `50449149826` (#2131) failed; both Jobs API records expose empty `steps` arrays, so the failure cause is unknown. No Go test result is inferred.
