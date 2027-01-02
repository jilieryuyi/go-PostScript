# Increment 3582 — PLRM §3.14.2 shared object-graph identity audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Normative source

Adobe, *PostScript Language Reference*, Third Edition, §3.14.2, pp. 166–167:
- String and array records refer to values by offsets.
- Multiple references to the same composite value and recursive/self-referential arrays are permitted.
- Multiple name objects referring to the same string value are explicitly encouraged because names are unique by definition.

## Array graph identity

- Lexer preserves array references as offset/length descriptors.
- Parser expands reachable records with path-local cycle detection; cycle-closing references remain array nodes and are subject to the configured depth limit.
- `object.Convert` caches array values by `(BOS sequence pointer, offset, length)`, publishes a placeholder `*object.Array` before converting children, and closes recursive references onto the placeholder.
- Each `object.Object` retains its own executable attribute while references to the same array value share the `*object.Array` payload.
- Existing evidence: `TestParseBinaryObjectSequenceSupportsSharedAndMutualArrayReferences`, `TestParseBinaryObjectSequenceRecursiveArrayReference`, `TestParseBOSArrayReferenceGraphsEndToEnd`, `TestInterpreterPreservesBOSSharedArrayIdentity`, `TestInterpreterPreservesBOSRecursiveAndSharedArrayMutation`, and `TestConvertScopesBOSArrayIdentityCacheToOwningSequence`.

## String character-data identity boundary

- `decodeBinaryObjectSequence` resolves type-5 string offsets directly to Go string contents. `BinaryObject` does not retain original string offset/length identity metadata.
- Parser atom nodes retain only string contents; `object.Convert` emits `StringKind` objects with Go string payloads. The conversion context caches BOS array references but has no corresponding string-reference cache.
- `normalizeRuntimeObject` turns each Go string payload into a fresh `object.String`; two records referring to the same non-empty character-data range therefore do not currently share runtime string backing storage.
- PLRM permits multiple references to the same composite value and specifically encourages multiple name objects to share a string value. Current code does not demonstrate preservation of shared BOS string backing identity.

## Classification

- Lexical byte decoding, string lengths, offsets and bounds remain covered by BOS-05 tests.
- This is a Parser/Object/VM composite-value identity question, not a token-recognition or grammar gap. The 66-row syntax denominator is unchanged.
- Before implementation, create a two-string same-offset fixture and establish observable alias behavior against PLRM. If required, preserve string-reference metadata through Lexer → Parser → object conversion and test whether `put` through one reference is visible through the other.
- No production code or test source changed in this audit.

## Changes

- Added this audit and the identity gap to `docs/SYNTAX_SUPPORT.md`.
- Added a separate VM/object identity item to `docs/POSTSCRIPT_PARSING_100_PERCENT_ROADMAP.md`.
- User-reported full suite pass remains accepted; no rerun. CI ignored.

## Result

Array sharing and cycles are preserved by current Parser/Object conversion paths. Shared string backing identity is not preserved/demonstrated and remains an explicit object/VM gap pending a focused observable-semantics fixture. No parser coverage percentage or conformant status is changed.

## Next

Increment 3583: build the minimal same-offset BOS string-reference fixture at Lexer → Parser → object conversion → VM boundaries, inspect the expected observable semantics, and add a focused regression only if the normative alias contract is confirmed.