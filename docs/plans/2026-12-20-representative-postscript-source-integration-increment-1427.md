# Increment 1427 — Representative PostScript source integration fixtures

Date: 2026-12-20
Branch: `main`

## Goal
Add a small, table-driven integration regression in the existing Parser test file using representative complete PostScript source fragments across common document/program patterns. Exercise the complete Lexer → Parser path, rather than another isolated helper or token fixture.

## Rationale
The syntax support matrix records strong unit coverage for individual lexical forms, composites, binary encodings and parser contracts, but the repository currently contains no checked-in `.ps` / `.eps` sample files. A compact set of authored representative sources can detect integration regressions across DSC comments, operator/name streams, literal strings, arrays, procedures and dictionaries without introducing a separate fixture directory or claiming full LanguageLevel conformance.

## Planned work
- [x] 1427.1 Confirm CI #3605 (run 50610800931) completed successfully for source SHA `615f51702bb4a876f8722ddc2bb06a9b69fafa38`: gofmt, tests, 100% Lexer/Parser coverage, Race, all three Fuzz targets and Vet passed.
- [x] 1427.2 Inspect existing Parser integration helpers and test inventory; confirm no `.ps` / `.eps` fixtures are currently tracked and keep new cases in `parser/parser_test.go`.
- [x] 1427.3 Added `TestParseRepresentativePostScriptSourcePrograms` to the existing `parser/parser_test.go`; it runs three authored Level 1/2/3-style source fragments through `ParseSource` and asserts root counts plus dictionary/array/procedure AST shape.
- [x] 1427.4 Updated `docs/SYNTAX_SUPPORT.md` with the CI #3605 validation snapshot and explicitly distinguished authored representative integration snippets from a licensed real-world PS/EPS corpus.
- [ ] 1427.5 Run gofmt and full tests; preserve 100% Lexer/Parser statement coverage. CI #3606 and #3607 both reported a gofmt gate failure; the first obvious indentation issue was corrected in `59df1a4c1e205676bd8e72627244cb5d572a1731`, but the precise remaining formatter diff is not yet available from the job-log endpoint. #3607 passed both coverage gates and Race was still running; baseline tests were skipped.
- [ ] 1427.6 Verify replacement hosted CI: tests, coverage gate, Race, Fuzz and Vet; fix any concrete regressions.
- [x] 1427.7 Updated the development plan, status, log and syntax support matrix with source/CI evidence; final acceptance remains pending until a clean replacement CI succeeds.

## Constraints
- Work directly on `main`.
- Keep Parser tests consolidated in `parser/parser_test.go`; do not add a new test file or fixture directory.
- Use original, compact PostScript source fragments; do not imply they are certified Adobe conformance fixtures.
- Parser validates structural syntax only. Do not add runtime/operator semantic assertions.
- Preserve 100% Lexer/Parser Go statement coverage and report language-spec coverage separately.

## Acceptance
- Three representative source forms pass through Lexer and Parser together.
- The test asserts expected root counts and composite AST kinds.
- No production behavior changes unless a reproducible defect is found.
- Hosted CI completes successfully before validation is marked complete.

## Validation
Pending. CI #3607 (run `50611246522`) is not green: gofmt failed, tests were skipped, Lexer/Parser coverage gates passed, Race had not completed at last inspection, and Fuzz/Vet had not completed. A later source revision is being validated by CI #3608.
