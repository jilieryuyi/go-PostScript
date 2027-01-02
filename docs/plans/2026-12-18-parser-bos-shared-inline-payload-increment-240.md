# Increment 240 — shared BOS inline payload references

## Completed
- [x] Added `TestParseSourceBOSSharedInlinePayloadAcrossObjectTypes` to `parser/parser_test.go`.
- [x] The fixture makes an executable Type 3 inline name and a literal Type 5 string reference the exact same payload byte range.
- [x] Asserted ParseSource preserves both AST positions, exact values, token kinds, and execution semantics.
- [x] No production change and no additional test file.

## Validation
- [ ] Local gofmt, focused/full tests, Race / Vet, and coverage were not executed; no pass is claimed.
- [ ] Latest GitHub Actions push workflow status remains to be checked.

## Status
Implementation and documentation complete; runtime validation remains pending.
