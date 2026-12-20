# Increment 1503 — BOS fixed-point invalid-scale ParseSource boundary matrix

## Goal
Verify that malformed Type 2 fixed-point scale metadata is rejected consistently by the public ParseSource API, across BOS byte-order variants and surrounding PostScript composite contexts.

## Audit
- Increment 1502 validates valid nonzero scales 1–31 and signed mantissas through ParseSource.
- The BOS decoder explicitly rejects Type 2 records whose nonzero/zero scale field exceeds 31, but the latest ParseSource matrix concentrates on valid records.
- Existing parser tests already centralize BOS integration coverage in parser/parser_test.go; extend that file rather than creating another test file.

## Planned work
- [x] Archive this plan before source changes.
- [ ] Add malformed scale boundary values 32, 255, 256, and 65535 to one consolidated ParseSource test.
- [ ] Exercise BOS token types 128–131 and top-level, ASCII array, procedure, and dictionary-value contexts.
- [ ] Assert deterministic rejection, useful scale-specific error text, and error location at the BOS introducer.
- [ ] Keep the test in parser/parser_test.go; no production changes unless a reproducible decoder defect is found.
- [ ] Run focused tests and full hosted CI, including formatting, full tests, 100% Lexer/Parser coverage, Race, all Fuzz targets, and Vet.

## Acceptance criteria
Every invalid scale is rejected through ParseSource for all four BOS variants and all four contexts; errors identify the invalid fixed-point scale and point to the BOS token start. Full hosted CI succeeds on the final source SHA.

## Constraints
- Branch: main only.
- Keep tests grouped in parser/parser_test.go.
- Do not add redundant test files or alter production code for a test-only coverage gap.

## Baseline
- Increment 1502 source SHA: 73ef1075b8173209a180b68a44d5ffe8b166a1b5.
- CI #3766 (run 50668374662) passed all steps, including gofmt, full tests, 100% Lexer/Parser coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
