# Increment 873 — Type 6 before Type 3 preflight and Resolver isolation

Date: 2026 12 19  
Branch: main  
Status: **Implementation complete; runtime validation pending**

## Goal
Complete the mixed Type 3/Type 6 validation order matrix by covering the reverse ordering: a valid Type 6 encoded name precedes a malformed Type 3 record. Callback free preflight must validate the complete BOS sequence before invoking any Resolver callback, regardless of name record type ordering.

## Plan
  [x] Archive this plan before implementation.
  [ ] Add a focused subtest beside the existing grouped Resolver/preflight tests in parser/parser_test.go.
  [ ] Build a BOS sequence with a valid Type 6 encoded name followed by a Type 3 name with invalid system name length metadata.
  [ ] Assert the malformed Type 3 SyntaxError has the expected message and BOS source position.
  [ ] Assert no partial Program, zero Resolver calls, and unchanged Parser cursor/depth.
  [ ] Assert repeated Parse returns the identical cached error without callbacks.
  [ ] Add a valid reverse order control case to verify Type 6 then Type 3 callback order and distinct AST token semantics.
  [ ] Keep all tests in parser/parser_test.go; add no new test file.
  [ ] Update cumulative plan/status/log and inspect CI runner diagnostics.
- [ ] Report runtime validation accurately; CI startup failure does not block progress.

## Acceptance
- A Type 6 callback cannot occur before a later malformed Type 3 record is rejected.
- Reverse-order valid Type 6/Type 3 records resolve in materialization order and retain PLRM-specific AST semantics.
- Failure caching and Parser state invariants remain intact.
