# Increment 3657 — Cross-implementation BOS in mixed ASCII streams

## Goal
Strengthen PLRM P5 mixed-stream evidence using the existing independently emitted Ghostscript BOS vectors, without misclassifying synthetic/reference vectors as real-world document corpus.

## Scope
- Reuse the 74-byte Ghostscript 10.05.1 `writeobject` vectors already embedded in the existing Parser test for big- and little-endian formats.
- Place each vector between ordinary ASCII prefix and suffix objects.
- Assert the five top-level roots, nested BOS array preservation, exact opaque BOS source span/text, and correct resumption at the first suffix token.

## Implementation
- Extended `TestParseBinaryObjectSequencePreservesTagMetadata` in existing `parser/parser_test.go`.
- Both independent Ghostscript vectors now also pass through public `ParseSource` as ASCII/BOS/ASCII continuous streams.
- No production changes and no new test files.
- This is cross-implementation integration evidence, not a native external BOS document; CORPUS-03 remains open.

## Validation
- IMPLEMENTED / VALIDATION PENDING / 90%.
- Await user-reported `go test ./... -json -timeout=300s`.
- Ignore CI results.
