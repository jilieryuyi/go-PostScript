# Increment 1590 — predefined PostScript literal constants

## Goal
Bootstrap the language-defined `true`, `false`, and `null` values in `systemdict` as values rather than executable operators.

## Work items
- [x] Add the three literal values to the initialized standard system dictionary.
- [x] Include the constants in the system dictionary capacity calculation.
- [x] Verify dictionary lookup returns the correct object kind and payload.
- [x] Verify executable-name resolution evaluates each predefined name to its literal value.
- [x] Verify a userdict definition can shadow a predefined constant through ordinary dictionary lookup.
- [x] Keep all VM regression coverage in the existing `vm/vm_test.go`.
- [ ] Run gofmt, full tests, race, all fuzz targets, Vet, and Lexer/Parser coverage gates; fix any CI failures.

## Semantics
The constants share the normal dictionary lookup namespace with operators and user definitions. They are ordinary values in `systemdict`, so normal dictionary shadowing rules apply. They are not added to the operator registry.

## Progress
Implementation and grouped regression test committed directly to `main`; hosted CI acceptance pending.

## CI follow-up
- [x] CI #4152/#4153 exposed an existing systemdict-size assertion that assumed every entry was an operator. Updated it to account for the three language literal constants while retaining the exact operator-entry checks.
- [ ] Validate latest main CI and address remaining failures.

## Final acceptance
- [x] Hosted CI #4162 (run 50755747463) and #4165 (run 50755795210) completed successfully on the implementation/test and final documentation commits.
- [x] Formatting, full tests, Race Detector, three Fuzz targets, Vet, and 100% Lexer/Parser statement-coverage gates passed.
