# Increment 2304 — Nested Identity Array PutRange offset overflow

## Goal
Prove that extreme integer offsets are rejected safely and atomically by nested Identity-backed Array.PutRange.

## Coverage
- Negative one, minimum int, and maximum int offsets.
- Both nil/empty and non-empty source slices at invalid offsets.
- Valid empty write at the exact end boundary.
- Non-empty write at the end boundary is rejected.
- Backing storage and shared Identity permissions remain unchanged.
- Keep tests in existing `object/object_test.go`; no new test file.

## Acceptance
- [x] Add extreme-offset regression coverage.
- [x] Check empty and non-empty writes for every invalid offset.
- [x] Verify invalid operations are atomic.
- [x] Verify valid empty boundary operation remains accepted in ReadWrite mode.
- [x] Statically review validation order and integer arithmetic.
- [ ] Run focused and full Go tests locally.
- [x] Ignore CI results.

## Progress
- Test committed on `main`: `4a974daff02598b545e76bf5a21d65eb6bb5df76`.
- Static review: short-circuit checks reject negative and over-length starts before evaluating `len(values) > len(a.values)-start`; subtraction is therefore bounded and safe.
- Local Go execution remains pending.
