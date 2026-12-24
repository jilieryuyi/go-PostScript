# Increment 3658 — CORPUS-03 external BOS evidence re-audit

## Goal
Reassess the open native external BOS-containing LanguageLevel 2/3 document requirement without weakening provenance or licensing standards.

## Search and evidence
- Web search terms: PostScript/EPS samples containing `setobjectformat`, `writeobject`, and binary object sequence/BOS.
- GitHub code search terms: `writeobject`, `printobject`, `setobjectformat`.
- Normative source: PostScript Language Reference, Third Edition, §3.14 and operator details for `writeobject` / `setobjectformat`.
- Ghostscript `Resource/Init/gs_btokn.ps` is structured-output generator implementation, not an external document.
- Search results did not identify original, redistributable PS/EPS document bytes with verifiable provenance and rights.

## Decision
- Do not add any candidate as corpus data without original bytes, source provenance and redistributable rights.
- Keep `testdata/postscript/manifest.json` counts unchanged: 2 external documents, 1 reconstructed external sample, 2 independent reference vectors, 0 native external BOS documents.
- CORPUS-03 remains OPEN / BLOCKED ON EXTERNAL EVIDENCE / 90%; generated vectors remain reference vectors, not documents.

## Validation
- No code or test changes in this evidence-only increment.
- User-reported latest-main full-suite result remains accepted for Increment 3657; no tests rerun.
- Ignore CI results.
