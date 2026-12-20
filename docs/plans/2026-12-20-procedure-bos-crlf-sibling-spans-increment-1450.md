# Increment 1450 — Procedure BOS siblings across CRLF comments and exact source spans

Date: 2026-12-20
Branch: `main`

## Goal
Complete the public-source parser boundary matrix for BOS operands inside executable procedures. Verify that BOS siblings separated by CRLF comments preserve procedure order and exact wrapper positions, and that parsing resumes at following ASCII siblings and the procedure close delimiter.

## Planned work
- [x] Close Increment 1449 after CI #3644 passed all hosted validation gates.
- [x] Audit existing Parser tests: procedure-contained BOS sibling order and mixed procedure/dictionary/array resolver traversal are covered, but the focused all-four-variant public-source CRLF/span combination is not present.
- [x] Archive this plan before source changes.
- [ ] Add one table-driven regression to existing `parser/parser_test.go` using BOS variants 128–131 as procedure siblings separated by CRLF comments.
- [ ] Assert procedure node kind, child order, decoded integer operands, BOS wrapper byte/line/column spans, and following ASCII sibling spans.
- [ ] Include a nested procedure boundary so inner close and following outer sibling are both verified without changing resolver order.
- [ ] Run hosted CI on the final source SHA; diagnose and fix any formatting, compile, test, coverage, Race, Fuzz, or Vet failure.
- [ ] Update this plan and development plan/status/log with final validation and completion state.

## Constraints
- Work directly on `main`; do not create feature branches.
- Keep related Parser tests in `parser/parser_test.go`; do not add test files.
- No production changes unless the regression demonstrates an implementation defect.
- Hosted CI is the validation source; do not claim local test execution.
- CI failures do not block continued development, but must be diagnosed and corrected.

## Acceptance
- All four BOS variants decode correctly as procedure siblings.
- CRLF comments do not consume, reorder, or merge procedure operands.
- Nested procedure close and following outer ASCII sibling parse correctly.
- BOS wrappers and ASCII siblings retain exact byte/line/column positions.
- Final hosted CI passes gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet.


## Implementation progress
- [x] Added `TestParseSourceNestedProcedureBOSOperandsAcrossCRLFCommentsPreservesSpans` to existing `parser/parser_test.go`.
- [x] Covered BOS variants 128–131 as siblings in a nested executable procedure, separated by CRLF comments.
- [x] Asserted nested/outer procedure structure, integer values 17/29, exact BOS wrapper positions, and inner/outer ASCII sibling positions.
- [x] No production changes and no new test files.
- Source commit: `a4ad1fa3cdbe8640783f3eb37cc3a6168b77ce5a`.
- [ ] Hosted CI validation pending; do not close until all gates pass.


## CI formatting correction
- [x] CI #3645 identified non-gofmt single-line conditional formatting in the new test; test execution was skipped, so this run is not accepted as green.
- [x] Reformatted the regression using standard multiline Go blocks in source commit `351d5f4c6fecdb1c36fafea0466f3cd455207bbd`.
- [ ] Validate the formatting-fix source commit through every hosted CI gate.

## CI compile correction
- [x] CI #3646 exposed a compile-time mismatch in the new assertion helper: `lexer.TokenKind` does not exist (the exported type is `lexer.Kind`), and Parser `Children` are `Node` values rather than `*Node` pointers.
- [x] Confirmed the failure from hosted job logs; gofmt passed, but tests, coverage gate, Race, Parser Fuzz, and Vet failed or could not compile.
- [x] Archived Increment 1451 before applying the correction.
- [x] Corrected the helper signature in existing `parser/parser_test.go` only; no new test file or production change.
- Source correction commit: `b3d84cd314c72194eed5dcbbfd873414fc74acd7`.
- [ ] Hosted CI validation for the correction commit pending.

## Final validation closure
- [x] CI #3647 (run `50638423174`) passed on final correction source SHA `b3d84cd314c72194eed5dcbbfd873414fc74acd7`.
- [x] gofmt, `go test ./...`, Lexer and Parser 100.0% statement coverage plus enforcement gate, Race, Lexer Fuzz, Parser Source Fuzz, arbitrary-token-stream Fuzz, Vet, diagnostics upload, and job completion all passed.
- [x] Increment 1450 is closed; its test remains grouped in `parser/parser_test.go`.
- CI run: https://github.com/jilieryuyi/go-PostScript/actions/runs/50638423174
