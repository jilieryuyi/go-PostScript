# Increment 1504 — BOS fixed-point truncated-record ParseSource matrix

## Goal
Strengthen malformed binary-object handling by exercising truncated Type 2 fixed-point BOS records through the public `ParseSource` API. Cover truncation at each byte boundary in the BOS header and fixed-point record, all four BOS byte-order/native-real token variants, and representative top-level/composite contexts.

## Planned work
- [ ] Inspect existing BOS framing helpers and lexer truncation diagnostics before defining exact expected positions; do not duplicate already-covered lexer-only cases.
- [ ] Add one consolidated ParseSource integration test to `parser/parser_test.go` for progressively truncated fixed-point BOS inputs.
- [ ] Cover token types 128–131 and top-level, array, procedure, and dictionary-value contexts where the input remains structurally meaningful.
- [ ] Assert no partial Program is returned, error type/diagnostic is stable, and source position identifies the malformed/truncated BOS input according to existing lexer contract.
- [ ] Keep tests grouped in `parser/parser_test.go`; no new test file.
- [ ] Run focused tests, then full hosted CI: gofmt, `go test ./...`, Lexer/Parser 100% coverage gates, Race, all three Fuzz targets, and Vet.

## Acceptance criteria
All planned truncation boundaries are rejected deterministically by `ParseSource`, with no partial Program and accurate source positions. Existing valid BOS decoding behavior remains unchanged. Full hosted CI passes on the final source SHA.

## Constraints
- Branch: `main` only.
- Test-only unless a reproducible production defect is exposed.
- Consolidate coverage in the existing parser module test file; avoid additional test files.

## Baseline
- Increment 1503 source SHA: `bc1c044369b83ebac33df46a151e1c204443f13d`.
- CI #3770 (run `50669269806`) passed all steps: gofmt, full tests, Lexer/Parser coverage collection and both 100% gates, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.


## Implementation update — CI pending
- [x] Added a consolidated ParseSource integration matrix to `parser/parser_test.go` covering every strict prefix of a complete 12-byte Type 2 fixed-point BOS object (incomplete header and each truncated record boundary), all token types 128–131, and top-level/array/procedure/dictionary-value contexts.
- [x] Asserted lexical error type, no partial Program, non-empty diagnostic, and exact BOS introducer position.
- [x] Kept the change in the existing parser test file; no new test files and no production changes.
- [x] Source commit: `62e9e3f7649d55d5df030d675fd405556e0156d7`.
- [ ] Focused and full hosted CI validation pending.


## CI follow-up — EOF formatting correction
- [x] CI #3771 (run `50669611213`) rejected formatting before running the full tests. The new test append operation had left one extra blank line at EOF in `parser/parser_test.go`.
- [x] Normalized the file to exactly one final newline in commit `fa0b91b099fa5d38d0f01a3e14bbd0950b37739b`.
- [ ] Full hosted CI on the corrected source SHA is pending.
