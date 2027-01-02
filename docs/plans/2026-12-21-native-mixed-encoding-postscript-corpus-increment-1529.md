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
- [x] Source provenance and redistribution rights are explicit and reviewable.
- [x] The fixture is demonstrably natively mixed-encoding; no synthetic token substitution is used to claim native coverage.
- [x] Parser regression using public `ParseSourceWithSystemNameResolver` is added with expected values/attributes/spans; hosted execution remains pending.
- [x] Tests remain consolidated in `parser/parser_test.go`; no new test file is added.
- [x] `gofmt`, `go test ./...`, Lexer/Parser 100% statement-coverage gates, Race, all three Fuzz targets, and Vet pass on CI #3829 (source SHA `0c354d8c51edddaeca913b32bc6b1e1bb3742119`).
- [x] Hosted GitHub Actions CI passes all required gates on the exact source/workflow SHA under test; subsequent progress-only documentation commits do not change code, tests, fixtures, or workflow.

## Implementation sequence
1. Research and verify candidate source/license and binary-token composition.
2. Archive source/provenance and add the bounded fixture.
3. Add the public API regression in the existing Parser test file.
4. Run local formatting and complete test suite; fix all failures before pushing.
5. Inspect hosted CI jobs/logs and record exact SHA plus all-gates result.
6. Update the plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with completion evidence.

## Status
IN PROGRESS — source accepted, fixture and regression added; hosted validation pending.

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


### Research checkpoint 2 — Ghostscript binary-token implementation and test-resource leads
- Current Ghostscript documentation explicitly lists `gs_btokn.ps` as the PostScript support file for the optional `btoken` feature. This confirms the feature is maintained/documented, but the documentation entry is not itself a binary-token fixture. Reference: https://ghostscript.readthedocs.io/en/latest/Psfiles.html
- Ghostscript's developer documentation identifies the binary-token scanner implementation files (`psi/btoken.h`, `psi/ibnum.c`, `psi/ibnum.h`, `psi/inobtokn.c`, `psi/iscanbin.c`, `psi/iscanbin.h`). This is a strong lead for locating implementation-specific regression inputs, but the documentation page does not identify any byte-exact mixed ASCII/binary .ps test asset. Reference: https://ghostscript.readthedocs.io/_/downloads/en/latest/pdf/
- The PostScript Language Reference Third Edition confirms the relevant distinction: binary token types occupy 128–159, the token's following bytes are interpreted according to that token's encoding, and a binary token can terminate a preceding ASCII name/number. Binary object sequences are a separate encoding and must not be conflated with ordinary binary tokens. References: https://printtechnologies.org/standards/files/postsciptlrm.pdf and https://printtechnologies.org/standards/files/postsciptlrm.pdf#page=177
- A Leptonica helper named `ps2png-binary` documents an input restriction that its input PostScript file "must be binary"; however, the script does not establish whether "binary" means PostScript binary token encoding, binary data/image payload, or merely a binary-mode input file. It is not accepted as a fixture without inspecting the actual input bytes and provenance. Reference: https://fossies.org/linux/ghostscript/leptonica/prog/ps2png-binary
- The Ghostscript source mirror is available at https://github.com/ArtifexSoftware/ghostpdl, but the current documentation/repository overview does not prove that any distributed .ps asset is both mixed-token encoded and separately redistributable under an identified license. Ghostscript source releases are distributed under AGPL according to its build documentation; do not import a fixture from that distribution without reviewing the specific file's license and compatibility with this repository's test-fixture policy. Reference: https://github.com/ArtifexSoftware/ghostpdl/blob/master/doc/src/Make.rst

### Result of checkpoint 2
- [x] Located authoritative Ghostscript binary-token implementation documentation and source-file names.
- [x] Identified a possible binary-PostScript test lead, but its terminology is ambiguous and no actual sample bytes have been verified.
- [x] Reconfirmed that binary token encoding and binary object sequence encoding are distinct.
- [ ] No native mixed-encoding source file with verified bytes and rights has yet been identified.
- [ ] No fixture, test, or production-code change made in this checkpoint.
- Status remains **IN PROGRESS — SOURCE DISCOVERY BLOCKED**.


### Research checkpoint 3 — upstream tree and community sample rejection
- Audited the recursive tree of the upstream `ArtifexSoftware/ghostpdl` repository. The tree contains PostScript examples and the `Resource/Init/gs_btokn.ps` support file, plus scanner implementation under `psi/`; it does not expose a dedicated PostScript interpreter regression-fixture directory containing an obvious byte-preserved binary-token sample. The `tiff/test/refs/o-tiff2ps-*.ps` files are TIFF-to-PostScript reference outputs, not evidence of binary-token encoding.
- Re-opened the Code Golf binary-token example. The answer's own author reports that the constructed sample fails in Ghostscript with `undefined` and `syntaxerror`; a comment also warns that UTF-8 editor handling can insert an extra 0xC2 before high-bit bytes. The answer displays editor keystroke notation and placeholders such as `<92>`, not a downloadable byte-exact source file. Reject it as a parser corpus candidate.
- The upstream Ghostscript tree audit and community-example audit are discovery results only; neither supplies a verified, working, rights-cleared mixed ASCII/binary token fixture.
- [x] Upstream source tree inspected for PostScript samples and binary-token implementation resources.
- [x] Community example's execution caveat and byte-preservation risk verified.
- [ ] Native mixed-encoding sample with exact bytes, working parse expectations, provenance, and redistribution terms found.
- [ ] Add fixture and grouped Parser regression only after all acceptance conditions are met.
- Status remains **IN PROGRESS — SOURCE DISCOVERY BLOCKED**.


### CI observation — latest documentation-only revision
- Latest inspected `main` HEAD: `fbd185966c8419b6390cc413a23ec3c72a636bbd`.
- The canonical `.github/workflows/ci.yml` push trigger is path-filtered to Go files, `go.mod`, `go.sum`, and workflow files. The current commits only update Markdown documentation, so the absence of a new CI run is expected from the configured path filter, not evidence of a failed build.
- Latest successful canonical CI still visible is run #3827 on source SHA `28adea6ad4e7bcd40d19deef042e2987d2318387`; it is not a validation of the later docs-only HEAD. No code/test changes were made, so do not manufacture a Go source edit merely to force CI.


### Research checkpoint 4 — native binary-token sample accepted
- Candidate: Thomas W., Code Golf Stack Exchange answer “Emulate a 7-segment display”, PostScript entry, https://codegolf.stackexchange.com/questions/9266/emulate-a-7-segment-display/9278 (answer published 2012-12-25). The answer provides a complete 52-byte hexdump and a direct `lcd_binary.ps` download link; the MediaFire listing reports a 52-byte file uploaded 2012-12-27. The original downloadable asset could not be retrieved by the automation environment, so the fixture is reconstructed byte-for-byte from the answer's complete hexdump; the displayed file size corroborates the length, not a separately downloaded binary comparison.
- The 52-byte hexdump contains ordinary ASCII text/procedure delimiters and eight `0x92 <index>` executable system-name binary tokens. The indices resolve through this repository's PLRM table to `forall, not, and, setgray, moveto, lineto, stroke, forall`. This is a native example published as binary-token PostScript, not an ASCII file modified by this project.
- Attribution: Thomas W.; source answer above. Stack Exchange's licensing help lists contributions from 2011-04-08 through 2018-05-02 as CC BY-SA 3.0: https://stackapps.com/help/licensing. The fixture is kept as a separate third-party asset with attribution and the original source link; do not imply the rest of the repository is licensed under that asset license.
- [x] Complete source hexdump and matching 52-byte download listing located.
- [x] Confirmed binary-token indices against the existing PLRM system-name table.
- [x] Added `testdata/postscript/lcd_binary.ps` as the exact byte sequence represented by the published hexdump.
- [x] Added attribution/provenance/licensing note to `testdata/postscript/README.md`.
- [x] Added the regression to existing `parser/parser_test.go`; no additional test file.
- [ ] Run hosted CI on the exact final `main` SHA and repair any failures.
- Status: **IN PROGRESS — FIXTURE AND TEST ADDED; CI PENDING**.


### CI reconciliation and trigger hardening — 2026-12-21
- CI #3828 on the first fixture commit was cancelled after the gofmt step failed because of an extra blank line. The parser coverage step, race detector, both completed Fuzz steps, and Vet reported success before the newer push cancelled the run. This run is not treated as a pass.
- Removed the extra blank line and committed formatting correction as `0c354d8c51edddaeca913b32bc6b1e1bb3742119`.
- CI #3829 completed with conclusion `success` on that exact source SHA. Gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage enforcement, Race, all three Fuzz targets, Vet, and diagnostic artifact upload all succeeded.
- Hardened push and pull-request path filters to include PostScript corpus files, provenance/readme files, development plans/status/logs, and the root README. Previously, documentation-only or fixture-only changes could bypass the canonical CI trigger.
- [x] CI formatting failure fixed.
- [x] Full canonical CI passed on source SHA `0c354d8c51edddaeca913b32bc6b1e1bb3742119`.
- [x] CI path filters expanded to cover regression corpus and development records.
- [x] Final canonical CI #3831 passed on source/workflow SHA `42c7b5494b63303209553b8cfc7f083d05f5a922`.
- [x] Verified final run conclusion `success`; gofmt, `go test ./...`, Lexer/Parser 100.0% coverage enforcement, Race, all three Fuzz targets, Vet, and diagnostics upload succeeded.
- Final plan status: **COMPLETED**. Later progress-log updates do not alter the validated source, test, fixture, or CI workflow files.
