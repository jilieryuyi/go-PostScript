# Increment 511 — Dictionary key equivalence and normalization boundaries

## Goal
Lock down scalar-key equivalence, canonicalization, duplicate normalization order, and CopyFrom atomicity for malformed internal snapshots.

## Checklist
- [x] Inspect key validation, canonicalization, equality, and normalization implementations.
- [x] Cover String/Name/LiteralName/ImmediateName equivalence. EncodedName equivalence remains untested in this increment.
- [x] Cover Integer/Real exact boundary and adjacent non-equivalent values.
- [x] Cover normalization duplicate order: first key position, last value.
- [x] Cover CopyFrom rejecting malformed source keys without destination mutation.
- [x] Cover CopyFrom rejecting malformed destination snapshots without mutation.
- [x] Cover capacity after normalization collapses duplicate aliases.
- [x] Reuse object/dictionary_test.go; no new test file.
- [ ] Run gofmt and focused/full Go tests.

## Expected semantics
String and name representations with the same character sequence identify one dictionary key; encoded system names resolve to the same canonical name. Exact integral real keys alias equivalent integer keys without rounding. Normalization keeps the first equivalent key's insertion position and canonical key while the last equivalent entry supplies the value. Invalid source/destination snapshots must fail before mutation.

## Validation policy
Do not claim tests passed unless commands execute. CI failures do not block development; record observed metadata without inferring causes from missing logs.

## Progress
- Added TestDictionaryKeyNormalizationBoundaries.
- EncodedName construction was not added because its concrete payload declaration was not located in the inspected lexer source files; this case remains open rather than being guessed.

- CI for test commit e5ae88763a8f0486e5d04914827ae696b1b16d16: Go CI Run 50413678353 and Runner Diagnostic Run 50413678267 both failed. Job records expose steps=null and logs_url=null; root cause is unknown.
