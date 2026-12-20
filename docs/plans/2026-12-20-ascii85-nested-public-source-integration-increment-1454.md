# Increment 1454 — ASCII85 strings in nested public-source integration

Date: 2026-12-20
Branch: `main`
Prerequisite: Increment 1453 source CI #3652 passed all configured gates.

## Goal
Close a focused public Lexer → Parser integration evidence gap for ASCII85 strings. Lexer tests already cover ASCII85 decoding and malformed tuple boundaries, but Parser has no dedicated ParseSource regression proving decoded ASCII85 string values survive nested AST construction and exact source-span preservation.

## Planned work
- [x] Inspect existing Lexer ASCII85 partial-tuple, zero-shorthand, terminator, malformed-input, and recovery tests.
- [x] Audit Parser tests; no dedicated ASCII85 public-source/AST integration test exists.
- [x] Archive this incremental plan before source changes.
- [ ] Add one public `ParseSource` test with a standard ASCII85 text payload, zero shorthand, partial tuple, and ASCII85 strings nested in array/procedure/dictionary composites.
- [ ] Assert decoded byte strings, AST order/kinds, exact token spellings, source byte slices and source positions.
- [ ] Assert malformed one-digit ASCII85 is returned as the original `*lexer.LexError` with no partial Program.
- [ ] Add valid and invalid samples to the existing `FuzzParseSourcePublicAPIParity` seed corpus.
- [ ] Run hosted CI on the final source SHA; repair formatting/test/coverage/Race/Fuzz/Vet failures and rerun.
- [ ] Update syntax matrix and cumulative plan/status/log; close only after all gates pass.

## Constraints
- Work directly on `main`; no feature branch.
- Keep Parser tests and fuzz seeds in `parser/parser_test.go`; do not create a separate ASCII85 test file.
- Preserve Lexer and Parser 100% Go statement coverage.
- No production changes unless a reproducible integration defect is found.
- Do not infer full PLRM conformance from this focused test.

## Acceptance
- Valid ASCII85 values decode correctly through public `ParseSource` and nested AST nodes.
- Invalid ASCII85 preserves lexical error type/position and does not publish a partial AST.
- Hosted CI passes every configured gate.
