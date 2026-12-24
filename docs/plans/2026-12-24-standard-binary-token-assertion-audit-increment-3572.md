# Increment 3572 — Standard Binary Token BT-01..BT-13 assertion audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Scope

Assertion-level reconciliation of the standard Binary Token Encoding inventory against PLRM §3.14.1, Tables 3.25–3.26, and the current `lexer/binary.go`, Lexer tests and Parser integration tests. No production changes or new tests were justified by this review.

## Findings by requirement

- BT-01 (132/133): signed 32-bit BE/LE decoding, signed endpoints, truncation and stream continuation are asserted. A fixed-seed full-period LCG supplies 65,536 distinct payload samples per byte order. This is deterministic sampling, not exhaustive enumeration of all 2^32 payloads.
- BT-02 (134/135/136): all 65,536 raw 16-bit payloads for each endian encoding and all 256 signed 8-bit payloads are exhaustively checked, including following-token continuity. Truncated headers/payloads are covered separately.
- BT-03 (137): all 96 assigned representation selectors and all 160 unassigned selector bytes are checked. The selector map covers signed 32-/16-bit BE/LE and scale ranges. Payload value assertions are boundary vectors, not exhaustive enumeration of 16-/32-bit domains.
- BT-04 (138/139/140): selected binary32 patterns exercise positive/negative zero, infinities, NaN, subnormal/normal transitions and finite extrema for BE, LE and host-native encodings. Truncation/cursor behavior is checked. The complete 2^32 IEEE bit-pattern domain is not exhaustively tested.
- BT-05/BT-13 (141): all 256 payload bytes are tested; only 0 and 1 decode to false/true. Invalid bytes, token end/cursor and Next/All behavior are checked.
- BT-06 (142/143/144): type 142's complete unsigned length domain 0..255 is tested. Types 143/144 cover zero, one, byte and signed boundaries, and 65535 maximum. Every possible payload byte is tested for all three token types. Opaque payload boundaries, CRLF line accounting, following-token continuity and truncation are asserted.
- BT-07 (145/146): all 256 index bytes are tested for both literal/executable encodings. Without a resolver, encoded index and literal flag are preserved; with the PLRM table, assigned Appendix F entries resolve and unassigned 226..255 reject. Continuation and Next/All parity are checked.
- BT-08/BT-11 (149): all 100 assigned and 156 unassigned representation selector bytes are checked. Tests cover count byte order, representative count and payload boundaries, signed fixed-point extrema, scales, IEEE/native-real vectors, truncation, and Parser AST values/spans. The full numeric payload domains are not exhaustive.
- BT-09: 147/148 are explicitly rejected as unsupported Display PostScript user-name extensions; every unassigned type 150..159 has a direct rejection assertion and Parser propagation coverage.
- BT-10: each introducer byte 128..159 is checked as a terminator for executable/literal/immediately-evaluated names and as opaque data inside strings/comments. Synthetic mixed ASCII/binary Parser programs verify transitions. A real-world mixed-encoding document corpus remains open.
- BT-12 (137): all 96 assigned and 160 unassigned selector bytes are checked, with Next/All diagnostic parity and cursor state.

## Implementation observations

- `scanBinary` uses explicit big/little-endian decoding for the corresponding standard encodings and `binary.NativeEndian` only for the PLRM native-real forms.
- Opaque string and homogeneous-array payloads are consumed without rescanning their bytes as tokens; `advanceOpaque` maintains physical line accounting.
- Fixed-point signed payload interpretation and `math.Ldexp` scale conversion match the assigned selector families in the inspected source and boundary tests.
- Length/count bounds are checked against remaining source before payload slicing/advancement; malformed/truncated input reports a LexError anchored at the binary introducer.

## Remaining evidence limits

1. Full 32-bit integer payload enumeration (BT-01) is impractical in the regular suite; current evidence is endpoints plus reproducible 65,536-sample coverage per endian.
2. Full IEEE binary32 bit-pattern enumeration (BT-04) is not performed; selected special-value and boundary vectors are used.
3. Fixed-point and homogeneous-array numeric payload domains (BT-03/08) are covered by selector exhaustiveness and representative payload boundaries, not all possible payload combinations.
4. Real-world mixed ASCII/Binary Token document corpus remains an external corpus requirement; synthetic fixtures do not close it.

These are evidence-scope statements, not identified implementation defects. Do not inflate sampled/boundary evidence into exhaustive conformance claims.

## Result

- BT-01..BT-13: assertion-level audit complete for the current named requirements; no demonstrated production defect or missing selector/payload-byte-domain test was found.
- Updated `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` with precise per-row assertion scope and remaining limitations.
- Reused `lexer/lexer_test.go` and existing Parser integration tests; no new test file or production code changes.
- User reported latest-main `go test ./... -count=1 -v -timeout 300s` passed; accepted without rerunning. CI ignored.
- This does not close the external mixed-encoding corpus requirement or overall LanguageLevel 3 parsing conformance.

## Next

Proceed to BOS-01..BOS-18 assertion audit against PLRM §3.14.2–§3.14.3 and the BOS format tables. Keep native external-document evidence separate from synthetic fixture coverage.