# Increment 3578 — PLRM §3.14.1 Table 3.25 / Table 3.26 field-by-field audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Normative source

Adobe, *PostScript Language Reference*, Third Edition:
- §3.14, pp. 156–163: mixed encoding and binary token context.
- §3.14.1, Table 3.25, pp. 158–160: token type, additional byte count and interpretation.
- Figure 3.2 and Table 3.26, pp. 161–162: homogeneous number array header, selector, count and element representation.
- §3.14.3 / Appendix F: encoded system names.
- §3.14.4: numeric representation conventions.

## Field-by-field result

- 128–131 route to the BOS scanner, with the four BOS forms separately inventoried.
- 132/133 decode signed 32-bit integers with high-/low-order byte first.
- 134/135 decode signed 16-bit integers with high-/low-order byte first; 136 decodes signed 8-bit integer.
- 137 selector mapping is 0–31 = 32-bit BE fixed point, 32–47 = 16-bit BE fixed point, 128–159 = 32-bit LE fixed point, 160–175 = 16-bit LE fixed point. Scale zero returns Integer; nonzero scale returns Real; other selector values reject.
- 138/139/140 distinguish IEEE binary32 BE, IEEE binary32 LE and host-native real.
- 141 accepts only false/true payload bytes 0/1.
- 142/143/144 use unsigned 8-/16-bit string lengths with correct BE/LE interpretation; payload is consumed opaquely.
- 145/146 preserve literal/executable system-name index semantics and the optional resolver boundary.
- 147/148 remain explicitly unsupported Display PostScript extensions; 150–159 reject as unassigned.
- 149 uses the four-byte total header: type byte, selector byte, unsigned 16-bit count. Selector 0–31/32–47 are 32-/16-bit BE fixed point; 48/49 are IEEE/native real; 128–177 map to the corresponding low-order-first forms, with native-real selectors retaining host-native representation. Count byte order follows selector high bit. The scanner materializes a literal array; scale-zero fixed point values are integers and the other representations are reals.

## Evidence quality and limits

- Type 137 and type 149 selector domains: all 256 selector bytes tested.
- Type 141 boolean payload: all 256 bytes tested.
- Type 142 length domain and all 256 payload byte values: exhaustive.
- Type 143/144 16-bit length: boundary/maximum and opaque-payload coverage.
- Type 134/135 raw 16-bit values and type 136 raw 8-bit values: exhaustive.
- Type 132/133 32-bit payloads: signed endpoints plus 65,536 deterministic samples per byte order; not full 2^32 enumeration.
- IEEE binary32: selected special values and representation boundaries; not full 2^32 enumeration.
- All named tests already exist in lexer/lexer_test.go and Parser integration tests. No demonstrated production defect or additional assertion gap; no redundant tests added.

## Changes

- Added exact PLRM references to all BT-01..BT-13 rows in docs/POSTSCRIPT_PARSING_REQUIREMENTS.md.
- Added the field-by-field implementation and evidence mapping to docs/SYNTAX_SUPPORT.md.
- No production code or test source changed.
- User-reported latest-main go test ./... -count=1 -v -timeout 300s pass accepted without rerun; CI ignored.

## Result

The implementation branches correspond to the normative Table 3.25 / Table 3.26 field definitions for standard Binary Tokens. This closes the field-by-field assertion audit for this slice, not final LanguageLevel 3 conformance. External mixed/BOS corpus, actual sustained fuzz execution and final cross-section normative closure remain open.

## Next

Increment 3579: field-by-field audit of PLRM §3.14.2 / Table 3.27 BOS header and object-record fields, with explicit separation of first-record tag metadata, subsidiary unused bytes, unused fields and object-type-dependent value constraints.