# Increment 3561 — Ghostscript BOS mixed-object reference vectors

## Goal
Add independent implementation evidence for Binary Object Sequence parsing without treating synthetic vectors as real-world corpus documents.

## Independent generator
- Ghostscript 10.05.1.
- Level 2 writeobject operator, implemented in ArtifexSoftware/ghostpdl Resource/Init/gs_btokn.ps at pinned commit 08c174469786167ef285beaf72906a4a3b38abf8.
- Generator source:
  1 setobjectformat
  /out (/tmp/gsbos.bin) (w) file def
  out [42 /foo (bar) [true false] null] 7 writeobject
  out closefile
- Repeat with setobjectformat 1 and 2.

## Reference vectors
- Two exact 74-byte outputs.
- Format 1: token type 0x80, big-endian header/records.
- Format 2: token type 0x81, little-endian header/records.
- Tag 7; one top-level array containing five values: integer 42, literal name foo, string bar, subsidiary array [true false], and null.
- Both vectors are embedded in existing parser/parser_test.go test TestParseBinaryObjectSequencePreservesTagMetadata.

## Scope boundaries
- This is cross-implementation reference-vector evidence.
- It is not a real-world external PS/EPS document and does not close CORPUS-03.
- No new test file or fixture file is created; the existing Parser test and corpus README are reused.

## Acceptance
- [x] Generate vectors with Ghostscript 10.05.1.
- [x] Capture exact bytes for both byte orders.
- [x] Assert lexer acceptance and parser AST/metadata.
- [x] Record reproducible generation procedure and upstream writer provenance.
- [x] Add REFVEC-02 inventory row.
- [ ] User-reported go test ./... -count=1 -v -timeout 300s passes.
- [x] CI ignored.

## Status
IMPLEMENTED / REFERENCE BYTES GENERATED AND REVIEWED / LOCAL VALIDATION PENDING.

## Next
Continue native external BOS corpus acquisition or the next uncovered PLRM syntax requirement. Never count generated vectors as external corpus.
