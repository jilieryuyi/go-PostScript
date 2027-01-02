# Increment 385 — VM dictionary copy with encoded system-name identities

## Goal
Connect the object-layer EncodedName identity contract to the PostScript VM `copy` operator. Ensure literal/executable encodings of each resolved system name collapse to one dictionary key, distinct indices remain independent, and successful operator execution leaves the destination dictionary as the sole operand.

## Audit
- The object-layer Dictionary tests cover PLRM indices 42 (currentshared) and 75 (get), including literal/executable alias collapse and cross-index independence.
- The VM dictionary-copy tests already cover basic replacement, permissions, capacity, malformed operands, and failure atomicity.
- The missing integration boundary is a VM `copy` operation whose source keys are EncodedName values and whose destination uses ordinary LiteralName keys.

## Scope
- Add one integration test to the existing `vm/vm_test.go`; do not create a separate test file.
- Build a source dictionary with both EncodedName representations for indices 42 and 75.
- Verify source normalization yields two identities, with last-value-wins for each same-index pair.
- Copy into a destination containing ordinary `currentshared` and `get` keys.
- Verify both ordinary and encoded lookup forms resolve to the copied values, the destination remains at its original capacity, and the operand stack contains only the original destination dictionary.
- No production-code changes unless the integration test exposes a defect.

## Checklist
- [x] Inspect current main HEAD, previous Increment 384, Dictionary alias behavior, and VM dictionary-copy coverage.
- [x] Add the integration regression to `vm/vm_test.go`; keep VM tests grouped in the existing module test file.
- [x] Cover same-index literal/executable deduplication and distinct-index independence through the VM operator.
- [x] Verify successful result-stack shape and destination identity.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution is unavailable through the repository connector, so validation remains unverified.
- [x] Update the incremental plan, development status, and development log.
- [ ] Inspect push CI after the commit; CI/runner failures remain non-blocking.

## Validation targets
- Source contains exactly two entries after four encoded-key Put operations.
- Destination retains exactly two entries and resolves both encoded forms and ordinary names to the expected final values.
- Successful `copy` leaves exactly one operand, referencing the original destination Dictionary.
- No additional test file and no production-code modification.
