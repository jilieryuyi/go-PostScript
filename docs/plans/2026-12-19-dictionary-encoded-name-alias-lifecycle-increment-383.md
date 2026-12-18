# Increment 383 — Encoded system-name alias lifecycle

## Goal
Cover the cross-representation identity between resolved PLRM EncodedName keys and ordinary string/name keys through CopyFrom, Delete, reinsertion, and later reconciliation. Verify encoded literal/executable forms collapse to one identity while destination canonical representation and insertion order remain stable.

## Checklist
- [x] Inspect existing encoded-name identity and rejection tests plus ordinary name alias lifecycle coverage.
- [x] Confirm PLRM system-name index 42 resolves to the ordinary name "currentshared" for this focused integration case.
- [x] Add one regression test to object/object_test.go; do not add another test file.
- [x] Copy a legacy source snapshot containing both EncodedName literal/executable aliases into a destination already holding the ordinary LiteralName key.
- [x] Verify duplicate encoded aliases collapse, last source value wins, and destination key representation/order is retained.
- [x] Delete through EncodedName and reinsert through ordinary Name; verify canonical key moves to the tail.
- [x] Reconcile again through String and EncodedName source aliases without moving the reinserted slot.
- [x] Verify Get across LiteralName, Name, String, and both EncodedName forms, plus detached historical snapshot stability.
- [x] Keep production code unchanged and tests consolidated in object/object_test.go.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified in this environment.
- [x] Inspect push CI: Go CI run 50381886163 and Runner Diagnostic run 50381886317 failed with empty job step lists; no test command executed, classify as runner infrastructure failure and continue.

## Scope
Test-only integration coverage for resolved EncodedName identity interacting with ordinary string/name aliases across the complete mutation lifecycle.
