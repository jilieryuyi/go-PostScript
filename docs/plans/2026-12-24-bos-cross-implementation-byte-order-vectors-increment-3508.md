# Increment 3508 — Cross-implementation BOS byte-order reference vectors

## Goal
Strengthen independent evidence for PLRM §3.14.2 BOS normal-header and object-record byte-order handling without claiming a native external BOS document corpus.

## Evidence source
- PSCatLabs/pscat `tests/binobj.rs::bytes_for_a_known_object`, pinned at commit `cea3fdc0f357480aefc929c267d68c99aa380f58`.
- Upstream test explicitly compares format 1 and format 2 `printobject` bytes for integer 42 with tag 7.
- Upstream license is MIT OR Apache-2.0. Only the short byte vectors and test intent are independently represented here; no third-party source code is copied.

## Changes
- Extend `parser.TestParseBinaryObjectSequencePreservesTagMetadata` with the independent little-endian format-2 vector alongside the existing big-endian format-1 vector.
- Validate Lexer and Parser acceptance, token type, top-level tag, count, total byte length, object type, executable attribute, length field, and integer value.
- Add the little-endian vector to `testdata/postscript/manifest.json` as an inline-only reference vector, not a document.
- Extend manifest category count expectation from one to two independent reference vectors.
- Keep tests consolidated in `parser/parser_test.go`; no new test file or dependency.

## Validation
- Static review verifies the format-2 bytes match the independently published upstream expected array: `81 01 0c 00 01 07 00 00 2a 00 00 00`.
- Full Go test validation is pending user feedback for this increment; no test command was run here.
- This improves cross-implementation BOS evidence but does not close the native external BOS document gap or claim overall 100% conformance.

## Commits
- Parser regression: `6a9c08e45d8c582c49c55493f2c67ed5205afdfd`
- Manifest vector: `24750d74159d947be4ed06b1314ed01dc245a170`
- Manifest count: `978685f574af4f098f9303e08b698b237a12b727`

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING.
