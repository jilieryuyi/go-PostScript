# Increment 239 — out-of-order BOS inline payload offsets

## Completed
- [x] Reviewed the previous public ParseSource inline UTF-8 test and existing BOS offset validation.
- [x] Added `TestParseSourceBOSOutOfOrderInlineStringOffsets` to `parser/parser_test.go`.
- [x] The fixture stores the first object’s payload after the second object’s payload, reversing physical payload order relative to object-record order.
- [x] Asserted ParseSource preserves top-level AST order, exact string values, String token kinds, and non-executable literal semantics.
- [x] No production change and no additional test file.

## Validation
- [ ] Local gofmt, focused/full tests, Race / Vet, and coverage were not executed; no pass is claimed.
- [ ] CI status for the latest documentation commit remains to be checked.

## Status
Implementation and documentation complete; runtime validation remains pending.
