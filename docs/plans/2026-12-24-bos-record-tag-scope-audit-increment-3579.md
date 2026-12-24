# Increment 3579 — PLRM §3.14.2 / Table 3.27 BOS record and tag-scope audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Normative source

Adobe, *PostScript Language Reference*, Third Edition:
- §3.14.2, printed pp. 163–167.
- Figure 3.3, p. 164: normal/extended headers and eight-byte records.
- Table 3.27, p. 166: object type, length and value fields.
- Structured output (`printobject` / `writeobject`), pp. 173–174: one-element top-level array and tag placement.

## Field audit

- Header: normal limits (255 top-level objects / 65,535 bytes) and extended form already covered by BOS-02.
- Record layout: 8-byte records; type/executable bit in byte 0, second byte, 16-bit length, 32-bit value; byte order follows BOS variant.
- Type byte: high bit executable, low 7 bits type; exhaustive 128-code × attribute × four-encoding tests already cover assigned and unassigned values.
- Table 3.27 fields: null/mark unused fields zero; integer length unused and signed 32-bit value; real scale selector; name signed length/index; boolean 0/1; string/array unsigned count, offsets and zero-length disregard. Existing tests cover these cases.

## Defect found

The decoder previously treated the second byte of record 0 as a tag for every BOS, regardless of top-level count. PLRM pp. 173–174 limits the tag to the one object in the one-element top-level array emitted by `printobject` / `writeobject`. In a multi-object top-level array, the first record's second byte is unused and must be zero.

## Fix

- Updated `lexer/binary.go`: preserve first-record second byte as `Tag` only when `topCount == 1`; otherwise validate it as zero, like every other record.
- Added `TestLexBinaryObjectSequenceTagOnlyForSingleTopLevelObject` in the existing `lexer/lexer_test.go`. For all four BOS token variants, it verifies that a multi-object root rejects a nonzero first-record second byte and accepts zero.
- Existing 256-value tag-domain test remains correct for one-object structured-output BOS.
- Updated BOS-08, BOS-11 and BOS-12 descriptions in `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` to state the single-object scope precisely.
- Added the complete normative mapping and correction rationale to `docs/SYNTAX_SUPPORT.md`.

## Validation status

- User-reported pre-change `go test ./... -count=1 -v -timeout 300s` pass is accepted as the baseline; no rerun was performed.
- The new regression and production fix have not yet been run locally in this session. Await a post-change local full-suite result before marking this fix validated.
- No CI used.

## Result

One real BOS tag-scope defect was corrected. The overall LL3 parsing target remains incomplete; BOS-10 / CORPUS-03 external native BOS evidence and the sustained fuzz campaign remain open.

## Next

Increment 3580: audit BOS semantic consequences beyond byte decoding—immediate execution versus deferred contexts (`token`, procedure/composite nesting), parser representation and error-object behavior—against §3.14.2. Keep runtime semantics distinct from lexical syntax coverage and do not claim a complete VM implementation from parser assertions.