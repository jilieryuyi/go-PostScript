# Increment 1498 — BOS primitive atoms through ParseSource composite contexts

## Goal
Close the remaining end-to-end integration gap for Binary Object Sequence primitive records: Boolean (Type 4), Null (Type 0), and Mark (Type 10), parsed through the public ParseSource API while nested in ASCII arrays, procedures, and dictionary values.

## Audit
- Increment 1497 covers standalone PostScript binary Boolean tokens (introducer 141), but that is distinct from BOS Type 4 object records.
- Existing parser tests cover BOS Boolean and Null/Mark conversion through pre-tokenized Parser input, not the public ParseSource entry point in all enclosing ASCII contexts.
- Existing helpers `bosParserSource` and `bosParserObject` already construct endian-aware BOS fixtures; reuse them.
- Keep all tests in `parser/parser_test.go`; do not add another test file or duplicate Lexer record decoding tests.

## Planned work
- [x] Archive this detailed plan before implementation.
- [ ] Build a compact BOS fixture containing Type 4 true/false, Type 0 Null, and Type 10 Mark records.
- [ ] Parse the fixture as a top-level atom and as a value nested in an ASCII array, procedure, and dictionary.
- [x] Assert BOS wrapper/array AST shape, primitive token kinds and values, executable attributes, child ordering, and exact byte-offset spans. End-line assertions were removed because binary payload bytes may include LF (0x0A), which legitimately advances Lexer line coordinates.
- [ ] Cover both big-endian and little-endian BOS encodings if both existing token introducers support the same fixture.
- [ ] Run gofmt, full tests, 100% Lexer and Parser statement coverage gates, race detector, all three Fuzz targets, and go vet via hosted CI after correcting the byte-span assertion.
- [x] Diagnosed CI #3758 test and race failures: all eight failing subtests shared the incorrect assumption that BOS end positions remain on line 1; actual byte offsets were correct. Corrected the test to assert byte offsets only. Retry CI is pending.

## Acceptance criteria
All supported BOS primitive records retain their parser semantics through ParseSource in all selected contexts and byte orders. Tests remain consolidated in `parser/parser_test.go`; no production changes unless a reproducible defect is found. Hosted CI must pass every step.

## Constraints
- Branch: `main` only.
- No new test files.
- Increment 1497 is considered complete only after its corrected CI run #3757 succeeds; record that result in the running plan/status/log alongside this increment.
