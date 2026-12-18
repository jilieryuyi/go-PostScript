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
- [ ] Add grouped regression test to `object/object_test.go`.
- [ ] Run gofmt, focused object tests, and `go test ./...`; record actual outcomes.
- [ ] Inspect push CI; CI failure does not block progress.
- [ ] Update `docs/DEVELOPMENT_STATUS.md` and `docs/DEVELOPMENT_LOG.md`.

## Test organization
Keep the test with existing Dictionary.CopyFrom atomicity tests in `object/object_test.go`.

## Validation policy
Do not report tests as passing unless actually executed. Distinguish unavailable CI from a passing workflow.
