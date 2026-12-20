# Increment 1476 — Seed exhaustive nested high-bit names in public ParseSource parity fuzzing

Status: COMPLETE

## Goal
Preserve the exhaustive nested high-bit-name regression as a permanent seed in the public ParseSource-vs-explicit-pipeline fuzz target. Increment 1475 added deterministic AST assertions; this increment makes the same byte-domain and nested-composite shape part of ongoing fuzz exploration.

## Audit
- `FuzzParseSourcePublicAPIParity` compares public ParseSource behavior with the explicit Lexer + Parser pipeline, including errors, ASTs, and recursive node invariants.
- Existing seeds include representative non-UTF-8 names but not the complete ordinary high-bit range 0xA0–0xFF nested in both procedures and dictionaries.
- The CI workflow runs this fuzz target for five seconds, so adding a bounded seed ensures it is exercised in every hosted run.
- Keep all fuzz tests in parser/parser_test.go; do not add a test file.

## Implementation
- [x] Build a deterministic nested source seed containing every byte 0xA0–0xFF in executable, literal, and immediately-evaluated procedure names plus dictionary key/value names.
- [x] Add the seed to FuzzParseSourcePublicAPIParity without changing the fuzz oracle or weakening assertions.
- [x] Keep seed length below the fuzz target's 512-byte input cap.
- [x] Keep the change in parser/parser_test.go; no production changes and no new test file.

## Validation
- [x] Run gofmt and go test ./....
- [x] Confirm Lexer and Parser statement coverage gates remain 100.0%.
- [x] Confirm Race Detector, all three configured Fuzz targets, and go vet ./....
- [x] Inspect hosted CI for the exact tested source SHA.
- [x] Mark COMPLETE only after the entire workflow succeeds.

## Constraints
- Development branch: main.
- Preserve byte-oriented name semantics; do not reinterpret bytes as UTF-8.
- Exclude 0x80–0x9F because they are reserved binary-token introducers.
- Tests for the parser remain consolidated in parser/parser_test.go.
- CI failures must be investigated and corrected before closure.


## Implementation update
- [x] Built a deterministic nested source seed containing every ordinary high-bit byte 0xA0–0xFF in executable, literal, and immediately-evaluated procedure names plus dictionary key/value names.
- [x] Added the seed to FuzzParseSourcePublicAPIParity without changing the fuzz oracle or existing assertions.
- [x] Seed is bounded well below the 512-byte fuzz input cap.
- [x] Kept the change in parser/parser_test.go; no production changes or new test file.
- [ ] Full formatting, test, coverage, Race, Fuzz, Vet, and hosted CI validation pending.


## Completion record
- Hosted CI #3712 (run 50654407043) completed successfully on tested source SHA `2ee884a9ea381c2e5573fda59a0db67fba6f80be`.
- Formatting, full tests, Lexer/Parser 100.0% statement coverage, Race Detector, all three Fuzz targets, Vet, artifact upload, and cleanup passed.
- Main has subsequent documentation-only commits; the fuzz implementation in parser/parser_test.go is included in the tested SHA.
