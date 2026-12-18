# Increment 511 — Dictionary key equivalence and normalization boundaries

## Goal
Lock down scalar-key equivalence, canonicalization, duplicate normalization order, and CopyFrom atomicity for malformed internal snapshots.

## Checklist
- [x] Inspect key validation, canonicalization, equality, and normalization implementations.
- [ ] Cover String/Name/LiteralName/ImmediateName/EncodedName equivalence.
- [ ] Cover Integer/Real exact boundary and adjacent non-equivalent values.
- [ ] Cover normalization duplicate order: first key position, last value.
- [ ] Cover CopyFrom rejecting malformed source keys without destination mutation.
- [ ] Cover CopyFrom rejecting malformed destination snapshots without mutation.
- [ ] Cover capacity after normalization collapses duplicate aliases.
- [ ] Reuse object/dictionary_test.go; no new test file.
- [ ] Run gofmt and focused/full Go tests.

## Expected semantics
String and name representations with the same character sequence identify one dictionary key; encoded system names resolve to the same canonical name. Exact integral real keys alias equivalent integer keys without rounding. Normalization keeps the first equivalent key's insertion position and canonical key while the last equivalent entry supplies the value. Invalid source/destination snapshots must fail before mutation.

## Validation policy
Do not claim tests passed unless commands execute. CI failures do not block development; record observed metadata without inferring causes from missing logs.
