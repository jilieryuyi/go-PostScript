# Increment 1529 — Native mixed-encoding PostScript/EPS corpus integration

## Goal
Close the remaining validation gap between a controlled ASCII-to-binary mutation and a natively authored, externally sourced PostScript/EPS document containing mixed ASCII and binary token encodings.

## Scope
- Identify a redistributable/public-domain PostScript or EPS corpus whose original bytes genuinely contain mixed ASCII and binary token encodings.
- Record authoritative source URL, author/license or public-domain evidence, retrieval date, and any required attribution before adding bytes.
- Verify the source contains actual binary token encodings rather than merely high-bit text, image data, or ASCII85 payloads.
- Add the smallest representative fixture under the existing `testdata/postscript/` corpus directory, with provenance documented alongside the fixture.
- Add integration assertions to the existing `parser/parser_test.go`; do not create a separate test file.
- Parse through public `ParseSource`, asserting stable AST structure, decoded values, executable/literal attributes, and byte-accurate source spans for representative ASCII and binary objects.
- Keep corpus size bounded; prefer a minimal extracted sample only when extraction preserves valid framing and license/provenance.

## Acceptance criteria
- [ ] Source provenance and redistribution rights are explicit and reviewable.
- [ ] The fixture is demonstrably natively mixed-encoding; no synthetic token substitution is used to claim native coverage.
- [ ] Public `ParseSource` parses the fixture successfully and expected token values/attributes/spans are asserted.
- [ ] Tests remain consolidated in `parser/parser_test.go`; no new test file is added.
- [ ] `gofmt`, `go test ./...`, Lexer/Parser 100% statement-coverage gates, Race, all three Fuzz targets, and Vet pass.
- [ ] Hosted GitHub Actions CI passes all required gates on the exact final `main` SHA.

## Implementation sequence
1. Research and verify candidate source/license and binary-token composition.
2. Archive source/provenance and add the bounded fixture.
3. Add the public API regression in the existing Parser test file.
4. Run local formatting and complete test suite; fix all failures before pushing.
5. Inspect hosted CI jobs/logs and record exact SHA plus all-gates result.
6. Update the plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with completion evidence.

## Status
PLANNED — no implementation or validation is claimed yet.
