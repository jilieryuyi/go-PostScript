# Increment 1428 — EPS page-description integration coverage

Date: 2026-12-20
Branch: `main`

## Goal
Extend the representative source integration regression with an EPS-style page description that exercises DSC page structure and a typical vector path / graphics-state operator stream through the public `ParseSource` API.

## Planned work
- [x] 1428.1 Inspect existing parser integration tests; confirm lexical forms and nested composites already have dedicated grouped coverage.
- [x] 1428.2 Confirm the existing representative test covers Level 1/2/3-style fragments but not a page-oriented EPS path construction.
- [ ] 1428.3 Add an EPS-style source case to `TestParseRepresentativePostScriptSourcePrograms` in `parser/parser_test.go`; assert root count, atom kinds and selected operator-name positions.
- [ ] 1428.4 Run gofmt, full tests and preserve 100% Lexer/Parser statement coverage.
- [ ] 1428.5 Verify hosted CI including Race, all configured Fuzz targets and Vet; fix evidence-backed failures.
- [ ] 1428.6 Close Increment 1427 with the actual replacement CI #3607 result and update the plan/status/log.
- [ ] 1428.7 Update syntax support matrix and this plan with final validation evidence.

## Constraints
- Directly on `main`.
- Keep all Parser tests in `parser/parser_test.go`; no extra fixture/test file.
- Use a small authored EPS-like fragment; it is representative regression material, not an Adobe-certified corpus.
- Do not infer graphics/operator semantic support from parser acceptance.
- Do not mark CI validation complete before the hosted workflow succeeds.

## Acceptance
- EPS-like DSC/page/path source parses through `ParseSource`.
- The test checks stable root count and selected atom/operator tokens.
- Existing Lexer/Parser coverage gates remain at 100%.
