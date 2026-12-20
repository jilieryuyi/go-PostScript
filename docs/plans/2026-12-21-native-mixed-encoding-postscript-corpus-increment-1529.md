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

## Research checkpoint — 2026-12-21

### Candidate review
- Reviewed the Code Golf Stack Exchange answer “Tips for golfing in Postscript?” (https://codegolf.stackexchange.com/questions/8835/tips-for-golfing-in-postscript/8849). It documents binary token prefix 0x92 and shows a compact program using visible placeholders such as `<92>` and editor keystroke notation. The page also explicitly reports that the attempted compact program did not work in Ghostscript and discusses UTF-8 corruption risk. The rendered page is an explanatory transcription, not a downloadable byte-exact source fixture. **Rejected as a fixture source**: no authoritative original byte stream or independent successful parse evidence.
- Reviewed the associated `luser-dr00g/G` GitHub repository (https://github.com/luser-dr00g/G). Its README describes loading a text library and using strings to dispatch operators by numeric system-name codes; the listed repository assets are not evidence of a natively mixed binary-token PostScript source. **Rejected for this increment**: it does not establish the required raw mixed-encoding source bytes, and no explicit repository fixture license was established in the inspected page.
- Reviewed the Adobe PostScript Language Reference, Third Edition, §3.14.1 and §3.14.2 (https://paulbourke.net/dataformats/postscript/psref.pdf). It confirms that binary token types occupy the 128–159 range and that binary tokens may be mixed with ASCII tokens. This is the normative encoding reference, not a sample corpus.
- Existing `testdata/postscript/doretree.ps` remains an independently rights-cleared public-domain ASCII source. Increment 1527 and 1528 already document its ASCII-only origin and controlled binary-token mutation; neither is relabeled as native mixed-encoding evidence.

### Result
- [x] Normative binary-token specification reference identified.
- [x] One community example and its associated code repository reviewed.
- [x] Candidate sources rejected where byte-exact native mixed-encoding provenance or redistribution rights could not be verified.
- [ ] A qualifying natively mixed-encoding external source has **not** yet been found.
- [ ] No fixture or test was added; no source-code behavior change was justified by this research checkpoint.

Status remains **IN PROGRESS — SOURCE DISCOVERY BLOCKED**, not completed. Continue searching for a byte-preserved, rights-cleared source (for example, an explicitly licensed test corpus or a source archive that distributes binary PostScript files as binary assets). Do not convert escaped textual descriptions into a purported original fixture.
