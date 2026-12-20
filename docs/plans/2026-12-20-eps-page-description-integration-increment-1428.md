# Increment 1428 — EPS page-description integration coverage

Date: 2026-12-20
Branch: `main`

## Goal
Extend the representative source integration regression with an EPS-style page description that exercises DSC page structure and a typical vector path / graphics-state operator stream through the public `ParseSource` API.

## Planned work
- [x] 1428.1 Inspect existing parser integration tests; confirm lexical forms and nested composites already have dedicated grouped coverage.
- [x] 1428.2 Confirm the existing representative test covers Level 1/2/3-style fragments but not a page-oriented EPS path construction.
- [x] 1428.3 Added an EPS-style DSC page/path source case to `TestParseRepresentativePostScriptSourcePrograms` in the existing `parser/parser_test.go`; it asserts 16 top-level atoms and selected graphics/operator names at their expected positions.
- [x] 1428.4 Corrected composite-literal alignment independently per table element in commit `97b981bdcaf4c7cb32c8ce012b43288870ba9645`; the equivalent minimal snippet passes local gofmt. CI #3610 confirmed full-file gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for source SHA `97b981bdcaf4c7cb32c8ce012b43288870ba9645`.
- [ ] 1428.5 Verify hosted CI including Race, all configured Fuzz targets and Vet; fix evidence-backed failures.
- [ ] 1428.6 Close Increment 1427 with actual clean replacement CI evidence; CI #3607 still reports gofmt failure and is not an acceptance run.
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
