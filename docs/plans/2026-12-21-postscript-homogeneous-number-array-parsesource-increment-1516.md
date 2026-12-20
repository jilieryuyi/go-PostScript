# Increment 1516 — Homogeneous Number Array ParseSource integration

## Goal
Verify the public ParseSource path for LanguageLevel 2/3 homogeneous-number-array binary tokens (type 149). Assert decoded element values/kinds, AST shape, source spans, and failure atomicity rather than relying only on Lexer tests, parser-token tests, or a generic fuzz seed.

## Existing coverage audit
- [x] Lexer tests cover representation classes, byte order, fixed-point scales, float32/native-real forms, count bounds, truncation, and empty payloads.
- [x] Parser unit tests cover homogeneous-array AST construction, integer/real element kinds, malformed payloads, empty arrays, and composite depth.
- [x] FuzzParseSourcePublicAPIParity contains one binary homogeneous-array seed, but it does not assert an explicit expected AST/value/source-span matrix.
- [x] Added a focused ParseSource matrix for representative big-endian, little-endian, native-real, signed integer, fixed-point, and float32 representations.
- [x] Exercised top-level, array, procedure, and dictionary-value contexts.
- [x] Asserted token kind/text/span, ArrayNode shape, child numeric kinds/values, and no partial Program for malformed/truncated/non-finite inputs.
- [x] Covered zero-element homogeneous array through ParseSource.

## Changes
- Test-only change in parser/parser_test.go; no new test file and no production changes.
- Matrix commit: a1b3be020fb69d84503526c3f50900fa623bf1ba.
- gofmt correction: 9770ef253c75f03dcfafa3b6df342f106430144f.
- Matrix includes 12 representative numeric representations, four source contexts, empty payload, invalid representation, truncated payload, and non-finite float rejection.

## Acceptance criteria
- [x] Public ParseSource homogeneous-array matrix added without duplicating low-level tests.
- [x] gofmt and go test ./... pass.
- [x] Lexer and Parser statement coverage each remain 100%.
- [x] go test -race ./... passes.
- [x] All three configured fuzz targets pass.
- [x] go vet ./... passes.
- [x] Hosted CI passes on the exact final source SHA.

## CI acceptance
- CI #3806, run 50677091938, passed all workflow steps on source SHA 9770ef253c75f03dcfafa3b6df342f106430144f: gofmt, full tests, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- The current main HEAD 93017fe090f7ea782c0e12731e9d9e927f31f42d is 15 documentation-only commits ahead of the tested source SHA; no source files changed after CI #3806.

## Status
COMPLETED — homogeneous-number-array ParseSource integration is covered and all hosted quality gates pass.


### Final acceptance — CI #3806
- [x] gofmt passed on source SHA 9770ef253c75f03dcfafa3b6df342f106430144f.
- [x] `go test ./...` passed.
- [x] Lexer and Parser statement coverage each passed the 100.0% enforcement gate.
- [x] `go test -race ./...` passed.
- [x] Lexer grammar fuzz passed.
- [x] Parser source grammar fuzz passed.
- [x] Parser arbitrary-token-stream fuzz passed.
- [x] `go vet ./...` passed.
- [x] Hosted GitHub Actions CI #3806 / run 50677091938 completed with conclusion SUCCESS on the exact source SHA.
- Status: COMPLETED — all acceptance gates passed.
