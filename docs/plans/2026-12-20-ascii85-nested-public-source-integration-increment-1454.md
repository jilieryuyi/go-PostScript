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

## Implementation progress
- [x] Added `TestParseASCII85StringsPreserveNestedValuesAndSourceSpans` to existing `parser/parser_test.go`.
- [x] Covered a standard ASCII85 text payload decoding to `Hello, world!`, zero shorthand `z`, a two-digit partial tuple, and a four-digit tuple.
- [x] Exercised ASCII85 strings in array, procedure, and dictionary AST positions; asserted decoded bytes, exact token spelling, source slices, and positions.
- [x] Added `TestParseSourceRejectsMalformedASCII85WithoutPartialProgram` to verify the public API returns the original lexical error and no partial AST.
- [x] Added valid and malformed ASCII85 cases to existing `FuzzParseSourcePublicAPIParity` seeds.
- [x] Tests remain grouped in `parser/parser_test.go`; no production code or new test file.
- Source commits: `9fa8a5f7b10344669bf18c3cf433e41e74ad441f`, formatting normalization `88af509f516e72078bfd30b93ff9e6e1c3f39322`.
- [ ] Hosted CI validation pending.

## CI progress
- [x] CI #3654 gofmt passed.
- [x] CI #3654 `go test ./...` passed.
- [x] CI #3654 Lexer and Parser coverage reports and both 100.0% statement-coverage gates passed.
- [ ] Race, all three Fuzz targets, Vet, diagnostics upload, and job completion are still pending/running.

## Final validation closure
- [x] CI #3654 (run `50639957108`) passed on final source SHA `88af509f516e72078bfd30b93ff9e6e1c3f39322`.
- [x] gofmt and `go test ./...` passed.
- [x] Lexer and Parser statement coverage reports and both 100.0% gates passed.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz, Parser source grammar Fuzz, and Parser arbitrary-token-stream Fuzz passed.
- [x] Vet passed; diagnostics uploaded and job completed.
- [x] Increment 1454 is closed.
- CI run: https://github.com/jilieryuyi/go-PostScript/actions/runs/50639957108
