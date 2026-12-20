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
- Source commit: a1b3be020fb69d84503526c3f50900fa623bf1ba.
- Matrix includes 12 representative numeric representations, four source contexts, empty payload, invalid representation, truncated payload, and non-finite float rejection.

## Acceptance criteria
- [x] Public ParseSource homogeneous-array matrix added without duplicating low-level tests.
- [ ] gofmt and go test ./... pass.
- [ ] Lexer and Parser statement coverage each remain 100%.
- [ ] go test -race ./..., all three configured fuzz targets, and go vet ./... pass.
- [ ] Hosted CI passes on the exact final source SHA.

## Baseline and CI
- Increment 1515 lexical grammar audit completed; no lexical coverage gap was found.
- CI #3805 / run 50676888838 is running against source SHA a1b3be020fb69d84503526c3f50900fa623bf1ba.

## Status
IN PROGRESS — public ParseSource homogeneous-array matrix committed; final quality gates pending.


## Implementation update — CI reconciliation pending
- [x] Added public ParseSource integration cases in the existing `parser/parser_test.go`.
- [x] Covered 12 homogeneous-number representations (signed 16/32-bit integers, fixed-point, big/little/native-endian float32) across top-level, array, procedure, and dictionary-value contexts.
- [x] Asserted token text, token/child source spans, literal AST shape, numeric kinds and values; added empty-array and malformed representation/truncation/non-finite failure-atomicity cases.
- [x] No production code changes and no new test file.
- [x] Hosted CI run 3805 started on exact source SHA `a1b3be020fb69d84503526c3f50900fa623bf1ba`; coverage collection and the 100.0% Lexer/Parser coverage enforcement step passed.
- [ ] CI gofmt gate failed; full test step was skipped. Race/Fuzz/Vet steps are still running; workflow has not reached a terminal state at the time of this update.
- [ ] Retrieve the completed run diagnostics, identify the exact unformatted file and diff, correct formatting on `main`, then rerun all quality gates on the corrected source SHA before marking this increment COMPLETED.
- Status: IMPLEMENTED — ACCEPTANCE PENDING CI.


### Replacement CI #3806 progress
- [x] Corrected gofmt alignment committed in source SHA 9770ef253c75f03dcfafa3b6df342f106430144f.
- [x] Replacement CI #3806 (run 50677091938) started against that exact source SHA; formatting gate passed.
- [ ] Full `go test ./...` is in progress; remaining coverage, Race, Fuzz, and Vet gates are pending.
- Status remains IMPLEMENTED — ACCEPTANCE PENDING.


### CI #3806 further progress
- [x] gofmt passed.
- [x] `go test ./...` passed.
- [x] Lexer and Parser coverage collection passed; both 100.0% coverage enforcement checks passed.
- [ ] Race detector is running; three Fuzz targets and Vet remain pending.
- Status remains IMPLEMENTED — ACCEPTANCE PENDING.


### CI #3806 fuzz progress
- [x] Race detector passed.
- [x] Lexer grammar fuzz target passed.
- [ ] Parser source grammar fuzz target is running.
- [ ] Parser arbitrary-token-stream fuzz, Vet, and diagnostic artifact upload remain pending.
- Status remains IMPLEMENTED — ACCEPTANCE PENDING.
