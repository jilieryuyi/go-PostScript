# Increment 1954 — parsed-source forall snapshot with aliased array mutation

## Scope
Verify snapshot iteration semantics through the complete PostScript source pipeline while the procedure mutates the same array through a dictionary alias.

## Changes
Added `TestParsedSourceForallSnapshotWithAliasedArrayMutationEndToEnd` to the existing `vm/vm_test.go`:
- Parse and convert `/items [10 20] def items { items 0 99 put } forall`.
- Verify `forall` delivers the original iteration snapshot (10, 20) even though the procedure mutates the aliased source array on each pass.
- Verify the shared array reference stored in userdict reflects the mutation (first element becomes 99).
- Verify execution stack cleanup.

No new test file was created. Existing lower-level tests already cover array and dictionary snapshot mutation; this adds source parsing, name lookup, alias identity, and procedure execution to the same scenario.

## Validation
- Test commit: `3a11d7cb32c7a3cf9a6220a909db4d2b96ace432`.
- Hosted CI lookup pending.
- No local Go tests, gofmt, Race, Fuzz, or Vet execution is claimed.

## Status
Parsed-source alias/snapshot integration regression added; hosted CI acceptance pending.
