# Increment 1501 — BOS fixed-point all-scale ParseSource integration matrix

## Goal
Complete public ParseSource integration coverage for nonzero-scale BOS Type 2 fixed-point real values across the full PLRM scale range, building on Increment 1500's endpoint and signed-boundary matrix.

## Audit
- Increment 1500 covers scales 1 and 31, signed int32 minimum/maximum, BOS token types 128–131, and top-level/array/procedure/dictionary-value contexts.
- Existing lower-level Parser tests exercise fixed-point scales 1–31, but those tests do not replace public ParseSource coverage.
- The existing consolidated test `TestParseSourceBOSFixedPointRealAtomsAcrossCompositeContexts` can be expanded in place; no new test function or test file is needed.
- Nonzero-scale Type 2 mantissas use the sequence byte order for all four BOS token types. Native-endian selection applies only to zero-scale IEEE-754 payloads.

## Planned work
- [x] Archive this detailed plan before implementation.
- [ ] Expand ParseSource fixed-point scale coverage from endpoints {1,31} to every legal nonzero scale 1–31.
- [ ] Retain signed int32 minimum and maximum for every scale and all BOS token types 128–131.
- [ ] Retain top-level, ASCII array, procedure, and dictionary-value contexts.
- [ ] Assert exact IEEE-754 bit patterns, literal Real metadata, AST ordering, and BOS source byte spans.
- [ ] Keep tests consolidated in `parser/parser_test.go`; do not add a test file.
- [ ] Run focused Parser tests and the complete hosted CI workflow on the final source SHA.
- [ ] Require gofmt, full tests, both 100% Lexer/Parser statement-coverage gates, Race, all three Fuzz targets, and Vet before completion.

## Acceptance criteria
All signed int32 boundary mantissas at every scale 1–31 decode to the exact expected float64 bit pattern through ParseSource for each BOS token type and each selected context. Existing tests remain consolidated and the full hosted CI workflow succeeds.

## Constraints
- Branch: `main` only.
- No production changes unless a reproducible decoder defect is found.
- No new test files or redundant test functions.
- Preserve byte offsets; binary payload bytes may affect line coordinates.

## Baseline
- Increment 1500 source fix commit `9a691f9635dbc80495acc473daceb13e0987b77f`.
- Hosted Go CI #3764 (run `50667736383`) completed successfully on that exact source SHA. All 20 executed workflow steps passed: formatting, tests, Lexer/Parser coverage collection and 100% gates, race detector, three fuzz targets, vet, diagnostics upload, and cleanup.
- Latest `main` HEAD at planning time: `cf32abe28fafc12cd8a8c8921aefa25ab85f45ad` (documentation-only follow-up commits after the validated source SHA).
