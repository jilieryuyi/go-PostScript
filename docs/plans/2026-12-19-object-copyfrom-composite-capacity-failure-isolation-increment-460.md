# Increment 460 — CopyFrom composite capacity-failure isolation

## Goal
Strengthen the atomicity contract for Dictionary.CopyFrom when a merge would exceed capacity and the candidate includes mutable composite payloads.

## Scope
- Add one focused regression test to existing `object/object_test.go`.
- Seed destination with an existing composite value under a key also present in source.
- Include a source-only composite entry that makes the merge exceed destination capacity.
- Confirm failed CopyFrom leaves destination's original composite identity and content unchanged, installs no source-only composite edge, and does not couple destination to source payload mutations.
- Confirm source remains unchanged by the failed operation.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect existing CopyFrom capacity, cyclic-reference, payload-alias, and atomicity tests.
- [x] Identify missing direct assertion: failed candidate replacement must not leak mutable composite payload aliases into destination.
- [x] Archive incremental plan.
- [x] Add `TestDictionaryCopyFromCompositeCapacityFailureDoesNotLeakAliases` to `object/object_test.go`.
- [ ] Run gofmt, focused object tests, and `go test ./...`; record actual outcomes.
- [x] Inspect push workflow lookup for the test commit; no workflow runs were returned.
- [x] Update `docs/DEVELOPMENT_STATUS.md` and `docs/DEVELOPMENT_LOG.md`.

## Test organization
Keep the test with existing Dictionary.CopyFrom atomicity tests in `object/object_test.go`.

## Validation policy
Do not report tests as passing unless actually executed. Distinguish unavailable CI from a passing workflow.

## Implementation record
- Added `TestDictionaryCopyFromCompositeCapacityFailureDoesNotLeakAliases` to `object/object_test.go`.
- The test attempts to replace a destination Array and add a source-only Array in a merge that exceeds capacity.
- It verifies the failure preserves the destination's original Array identity and value, installs no source-only key, and leaves source membership intact.
- It mutates source and destination Arrays independently after failure to ensure the rejected candidate did not leak aliases.
- It then verifies a fresh destination with sufficient capacity can successfully copy both original source Array identities.
- Test commit: `ca46740a84ae8b34e9a8f37b881cd2bc81854371`.
- No production changes and no new test files.
- Local gofmt, `go test ./object`, and `go test ./...` were not executed; validation remains unverified.
- Push workflow lookup returned no workflow runs; CI status is unavailable, not passed.
