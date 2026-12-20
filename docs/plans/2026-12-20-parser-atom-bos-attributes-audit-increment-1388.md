# Increment 1388 — Parser atom and BOS attribute consistency audit

Date: 2026-12-20
Branch: `main`
Scope: atomic token payload contracts, Name/LiteralName/ImmediatelyEvaluatedName attributes, scalar atom kinds, and BOS type-to-AST conversion.

## Goals
- Verify atomic token Kind/Value contracts and AST execution attributes.
- Verify ordinary and literal BOS names preserve their execution bit.
- Verify BOS type-6 Immediately Evaluated Name objects do not inherit the BOS executable flag.
- Keep all regression coverage in `parser/parser_test.go`.

## Incremental checklist
- [x] 1388.1 Inventory atom payload validation and existing grouped atom/BOS tests.
- [x] 1388.2 Audit Integer, Real, Boolean, String, Null, Mark, Name, LiteralName, and ImmediatelyEvaluatedName payload contracts.
- [x] 1388.3 Audit ordinary BOS Name and String execution flags and encoded-name literal metadata.
- [x] 1388.4 Identify missing explicit coverage for BOS type-6 objects with both Executable flag values.
- [x] 1388.5 Add a regression case to the existing `TestParseBinaryObjectSequencePreservesExecutableAttributes` in `parser/parser_test.go`; assert both type-6 records remain non-executable and retain ImmediatelyEvaluatedName token kind.
- [ ] 1388.6 Validate final source SHA `d0a6f8bcc18203865ef4b8954d5515042bb1ec07` with GitHub Actions; rerun #3552 (run `50599841726`) is queued; inspect all failed steps and repair any failures.

## Implementation finding
- Parser materialization already intentionally computes executable attributes only for BOS type 3 (Name) and type 5 (String); type 6 maps to ImmediatelyEvaluatedName and remains non-executable.
- The implementation was correct; the gap was a missing explicit regression assertion for type 6 with `Executable: true` and `Executable: false`.
- The consolidated test now covers both cases as nested BOS objects referenced by the two top-level array records; it retains `TopLevelCount: 6` and does not accidentally promote the nested records to top-level roots. No production code change and no new test file were needed.

## CI
- Previous queued CI #3550 was cancelled when source development resumed; it never executed test steps and must not be counted as passing.
- Initial test-edit commits were superseded after reviewing the fixture: the Type-6 records must remain nested references, not additional top-level roots. The final fixture was corrected and committed as `d0a6f8bcc18203865ef4b8954d5515042bb1ec07`.
- CI #3552 (run `50599841726`) was rerun against the final source SHA and is queued; no test steps have run yet.

## Guardrails
- Main branch only.
- Keep Parser tests consolidated in `parser/parser_test.go`.
- Do not mark the increment fully accepted until the final source SHA passes required CI validation.
