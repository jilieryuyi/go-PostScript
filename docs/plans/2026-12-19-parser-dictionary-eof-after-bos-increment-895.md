# Increment 895 — Dictionary EOF after nested BOS resolution

- [x] Re-read current `main`, dictionary/composite rollback code, and adjacent BOS failure tests.
- [x] Archive this plan before implementation.
- [x] Added a regression with a dictionary containing an array and valid Type 3 BOS name, but no dictionary closing delimiter before EOF.
- [x] Asserted the valid nested BOS Resolver callback occurs exactly once.
- [x] Asserted unterminated-dictionary error is positioned at EOF and Program is nil.
- [x] Asserted dictionary cursor/depth roll back to entry state and repeated Parse returns cached error without callbacks.
- [x] Kept test in `parser/parser_test.go`.
- [ ] Update this plan, status, total plan, and development log.
- [x] Inspected push workflow lookup; no workflow runs were returned.
- [ ] Do not claim runtime validation unless actually executed.

## Completion
Implementation: regression committed. Runtime validation: pending. CI: no workflow runs returned.
