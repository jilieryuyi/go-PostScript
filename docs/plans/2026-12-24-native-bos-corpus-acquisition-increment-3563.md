# Increment 3563 — Native external BOS corpus acquisition audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Target branch: main

## Goal

Close the remaining native external Binary Object Sequence (BOS) corpus evidence gap, tracked as CORPUS-03 and BOS-10, without weakening provenance, licensing, or byte-level acceptance criteria.

## Acceptance criteria

A candidate is admissible only when all of the following are established:

1. It is an actual independently authored PostScript/EPS document, not source code, syntax-highlighting data, an implementation test snippet, or a generated reference vector.
2. Its bytes are available reproducibly and contain a native BOS token sequence (token types 128–131), rather than only ASCII PostScript or a DOS EPS preview wrapper.
3. Source location, author/project, version or immutable revision, and redistribution license are recorded.
4. The BOS header, byte order, token type, declared sequence size, top-level count/tag, and parsed object graph can be independently inspected.
5. A corpus manifest entry records the source, license, hash, and expected parser assertions.

## Work performed

- Searched public GitHub code for setobjectformat/writeobject PostScript terms, Binary Object Sequence PostScript fixtures, and BOS byte-signature-oriented terms.
- Results surfaced PostScript operator lists, syntax-highlighting definitions, and interpreter implementation code; none was an independently authored BOS-containing PS/EPS document with verifiable redistribution rights.
- The Ghostscript 10.05.1 74-byte vectors accepted in Increment 3562 remain cross-implementation reference vectors only. They are not promoted to real-world corpus fixtures.

## Additional search evidence

- The PLRM Third Edition §3.14 describes binary encodings as intended for machine-generated programs and distinguishes ASCII as preferred for archiving; this explains why native BOS-bearing archival documents may be uncommon, but does not waive the corpus requirement. Reference: https://printtechnologies.org/standards/files/postsciptlrm.pdf (Chapter 3, §3.14).
- Official Ghostscript documentation lists `gs_btokn.ps` as support for binary tokens, and Ghostscript source contains the `writeobject`/`setobjectformat` implementation. These are implementation evidence, not independent document corpus evidence: https://ghostscript.readthedocs.io/en/gs10.08.1/Psfiles.html and https://github.com/ArtifexSoftware/ghostpdl/blob/08c174469786167ef285beaf72906a4a3b38abf8/psi/zbseq.c.
- Public searches also surfaced PLRM mirrors and binary-format descriptions, not candidate `.ps`/`.eps` bytes that meet the provenance and license criteria.

## Remaining tasks

- [x] Expand search to official Ghostscript source/docs and the PLRM Third Edition binary-encoding discussion; no qualifying document found. Ghostscript results identify the BOS writer/scanner implementation and operator support, not a distributable native-BOS corpus sample.
- [x] Expand search to public PostScript interpreter test suites and document archives via indexed source/document searches; results yielded specifications and implementation fixtures, but no native BOS-bearing PS/EPS document with independently verifiable bytes and redistribution license.
- [ ] Inspect candidate file bytes, not just filenames or text-search hits.
- [ ] Verify provenance and license before copying any candidate into testdata.
- [ ] If accepted, add the fixture and manifest entry, then extend existing Parser corpus tests in parser/parser_test.go.
- [x] Record the completed search scope and keep CORPUS-03/BOS-10 explicitly open as an external-evidence blocker; move to the separate PLRM requirement audit.

## Constraints

- Work directly on main.
- Keep Lexer tests in lexer/lexer_test.go and Parser tests in parser/parser_test.go; avoid unnecessary test files.
- Do not count generated vectors as native corpus documents.
- Ignore CI results. Use user-reported local full-suite feedback; do not rerun a suite the user has already reported passing.

## Status

SEARCH PASS COMPLETED — no qualifying document identified; CORPUS-03/BOS-10 remain OPEN pending an externally supplied or discoverable admissible sample.
