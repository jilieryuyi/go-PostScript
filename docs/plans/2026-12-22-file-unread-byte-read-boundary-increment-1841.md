# Increment 1841 — enforce UnreadByte call boundaries

## Goal
Specify the one-UnreadByte-per-successful-Read contract, including replaying a pushed-back byte.

## Changes
- Reuse bytes.Buffer and object/object_test.go.
- Verify a second consecutive UnreadByte fails.
- Verify reading the pushed-back byte re-enables exactly one UnreadByte.
- Verify repeated replay does not skip or reorder the following underlying byte.
- No production change and no additional test file.

## Progress
- [x] Add the regression to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: regression committed; validation pending.
