# Increment 863 — BOS resolver miss fail-fast semantics

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress; runtime validation pending**

## Goal
Specify and regress the fail-fast contract for BOS system-name resolution: once a resolver reports an undefined system-name index, decoding stops at that object and does not invoke the resolver for later records.

## Plan
- [x] Archive this plan before implementation.
- [ ] Add coverage to the existing `lexer/lexer_test.go` module test file; do not create another test file.
- [ ] Construct a mixed Type 3 / Type 6 / Type 3 record sequence, with the second resolver lookup returning false.
- [ ] Assert resolver order includes only the first successful and second failing indices, and never the third.
- [ ] Assert the error identifies the failing object/index and the lexer cursor remains at the BOS payload boundary.
- [ ] Update cumulative development plan, status, and development log.
- [ ] Run formatting/tests if repository execution is available; report actual validation status.

## Acceptance
- The test covers all four BOS byte-order/native-real token variants.
- Resolver failure is fail-fast; later records do not trigger callbacks.
- No new test file; no unsupported transactional claims.
- Runtime validation is reported honestly.
