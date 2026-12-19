# Increment 862 — BOS resolver side effects and late-record failure recovery

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress; runtime validation pending**

## Goal
Verify the observable boundary when an early BOS system-name resolver call succeeds but a later object record is malformed. The decoder must still leave the lexer payload cursor untouched on failure, while documenting that external resolver callback side effects are not transactional.

## Plan
- [x] Archive this plan before implementation.
- [ ] Extend the existing late-record rollback test in `lexer/lexer_test.go`; do not create a new test file.
- [ ] Add a valid Type 3 system-name record followed by an invalid boolean record.
- [ ] Assert the resolver is called once before the later-record error, the error points to the BOS introducer, and the lexer cursor remains at the payload boundary with all payload bytes intact.
- [ ] Update cumulative development plan, status, and development log.
- [ ] Run formatting and tests if a repository execution environment is available; report honestly.

## Acceptance
- The test explicitly distinguishes callback side effects from lexer cursor rollback.
- The failed BOS payload remains unconsumed after the late-record error.
- Tests remain grouped in the existing lexer test file.
- No claim of transactional rollback for user-supplied resolver side effects.
- Runtime validation is not overstated.
