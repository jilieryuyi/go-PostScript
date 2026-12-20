# Increment 1525 — PLRM 3.14.2 Binary Object Sequence conformance audit

## Objective

Audit the Binary Object Sequence (BOS) decoder and Parser materialization against Adobe *PostScript Language Reference*, Third Edition, Section 3.14.2 (pp. 163–168). Build a token-layout and object-record traceability matrix and distinguish standard interchange rules from deliberately supported extensions or safety limits.

## Scope

- Audit token types 128–131: normal/extended headers, byte-order variants, top-level count, total byte length, and header/record/payload boundaries.
- Audit eight-byte object records: supported object type codes, executable attributes, reserved/unused fields, integer/real representations, boolean values, null/mark, name and immediately evaluated name records.
- Audit string/name character-data offsets and lengths, alignment rules, shared/overlapping character storage, and boundary/overflow safety.
- Audit array-reference offsets, lengths, 8-byte alignment, nested/shared/cyclic references, recursive graph materialization, depth and expansion-budget limits.
- Audit top-level tag handling and subsidiary-tag restrictions.
- Audit native real and byte-order variants, including mixed BOS encodings in a single ASCII source stream.
- Map each rule to implementation symbols and exact tests in lexer/lexer_test.go and parser/parser_test.go. Add tests only for proven missing rules; preserve module-level test consolidation.
- Treat Ghostscript-specific extensions and any unsupported object type explicitly; do not silently claim PLRM conformance for extensions.

## Acceptance checklist

- [x] Archive plan before audit/implementation.
- [x] Produced a PLRM §3.14.2 traceability matrix in docs/SYNTAX_SUPPORT.md.
- [x] Verified header, record, data-region, reference-graph, tag and error-recovery rules.
- [x] No missing PLRM §3.14.2 rule was identified; recorded the no-code-change rationale.
- [ ] Keep Lexer tests in lexer/lexer_test.go and Parser tests in parser/parser_test.go.
- [ ] Run gofmt, go test ./..., 100% Lexer/Parser statement coverage, Race, all three configured Fuzz targets, go vet ./..., and upload coverage/diagnostics.
- [x] Reused CI #3821 / run 50680784590, which passed all gates on unchanged code SHA `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.

## Dependencies and constraints

- Increment 1524 completed the PLRM §3.14.1 Binary Token Encoding audit; its traceability matrix is in docs/SYNTAX_SUPPORT.md.
- Current code SHA `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d` passed CI #3821 / run 50680784590, including all configured test, coverage, race, fuzz and vet gates.
- Continue on `main`; maintain incremental plan/status/log records; do not create separate test files for the same module.


## Audit completion
- [x] PLRM §3.14.2 (pp. 163–168) and relevant §3.14.4 number representation rules mapped to `lexer/binary.go`, `parser/parser.go`, and exact existing tests in `docs/SYNTAX_SUPPORT.md`.
- [x] Verified normal/extended headers, four BOS token encodings, object records, data regions, array-reference graphs, tags, and malformed/truncated recovery.
- [x] All test names cited in the matrix were checked against the current consolidated Lexer/Parser test files.
- [x] No missing rule justified a code/test change. CI #3821 passed all gates on unchanged code SHA `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.
- [x] Increment 1525 is COMPLETED as a traceability audit, not a blanket LanguageLevel 3 conformance claim.
