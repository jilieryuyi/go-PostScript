# Increment 1503 — BOS fixed-point invalid-scale ParseSource boundary matrix

## Goal
Verify that malformed Type 2 fixed-point scale metadata is rejected consistently by the public ParseSource API, across BOS byte-order variants and surrounding PostScript composite contexts.

## Audit
- Increment 1502 validates valid nonzero scales 1–31 and signed mantissas through ParseSource.
- The BOS decoder explicitly rejects Type 2 records whose nonzero/zero scale field exceeds 31, but the latest ParseSource matrix concentrates on valid records.
- Existing parser tests already centralize BOS integration coverage in parser/parser_test.go; extend that file rather than creating another test file.

## Planned work
- [x] Archive this plan before source changes.
- [x] Added malformed scale boundary values 32, 255, 256, and 65535 to one consolidated ParseSource test.
- [x] Exercise BOS token types 128–131 and top-level, ASCII array, procedure, and dictionary-value contexts.
- [x] Assert deterministic rejection, useful scale-specific error text, and error location at the BOS introducer.
- [x] Keep the test in parser/parser_test.go; no production changes unless a reproducible decoder defect is found.
- [x] Run focused tests and full hosted CI, including formatting, full tests, 100% Lexer/Parser coverage, Race, all Fuzz targets, and Vet.

## Acceptance criteria
Every invalid scale is rejected through ParseSource for all four BOS variants and all four contexts; errors identify the invalid fixed-point scale and point to the BOS token start. Full hosted CI succeeds on the final source SHA.

## Constraints
- Branch: main only.
- Keep tests grouped in parser/parser_test.go.
- Do not add redundant test files or alter production code for a test-only coverage gap.

## Baseline
- Increment 1502 source SHA: 73ef1075b8173209a180b68a44d5ffe8b166a1b5.
- CI #3766 (run 50668374662) passed all steps, including gofmt, full tests, 100% Lexer/Parser coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.


## Implementation update — CI pending
- [x] Added one consolidated ParseSource integration test in `parser/parser_test.go`; no new test file or production change.
- [x] Source commit: `679bd27d9f73f392775ea482e6ec8b0353af1b86`.
- [ ] Focused and hosted CI validation pending; increment remains IN PROGRESS until all gates pass.


## CI follow-up
- [x] CI #3767 (run `50668735967`) detected a Go formatting failure; inspection of the authored diff identified the standard-library import ordering in `parser/parser_test.go`.
- [x] Corrected import ordering in commit `b95bbac61b9644aeb38d203ee027c9edac596a09` without changing test behavior.
- [ ] Full hosted CI on the formatting fix commit is required; Increment 1503 remains IN PROGRESS.


## CI follow-up — second formatting correction
- [x] CI #3768 (run `50668804049`) again reported a Go formatting failure. Inspection showed the previous correction had reversed the two standard-library imports; Go formatting requires `encoding/binary` before `errors`.
- [x] Restored the correct standard import order in commit `4888a3f4278521e8f316759cbd85d47e052e0663`.
- [ ] Full CI on this corrected commit is pending; Increment 1503 remains IN PROGRESS.


## CI follow-up — EOF formatting correction
- [x] CI #3769 (run `50668961308`) exposed the exact gofmt diff: `parser/parser_test.go` had one extra blank line after the final closing brace; the import order was already correct.
- [x] Removed the trailing blank line, preserving exactly one final newline, in commit `bc1c044369b83ebac33df46a151e1c204443f13d`.
- [ ] Full hosted CI on this corrected commit is pending; Increment 1503 remains IN PROGRESS.


## Final validation — COMPLETED
- [x] CI #3770 (run `50669269806`) completed successfully on exact source SHA `bc1c044369b83ebac33df46a151e1c204443f13d`.
- [x] gofmt passed; `go test ./...` passed.
- [x] Lexer and Parser coverage collection passed; both 100% statement coverage gates passed.
- [x] Race detector passed.
- [x] Lexer Grammar Fuzz, Parser Source Fuzz, and Parser Arbitrary Token Stream Fuzz all passed.
- [x] `go vet`, diagnostics upload, and job cleanup passed.
- [x] Increment 1503 is COMPLETED.
