# Increment 2301 — Nested Identity Array slice capacity isolation

## Goal
Verify that the full-slice-expression capacity bound remains effective across consecutive slices of an Identity-backed Array, including empty views, so append cannot overwrite adjacent elements in the shared backing storage.

## Coverage
- Create an Identity-backed root, then derive a non-zero-offset outer view and a nested one-element view.
- Assert nested length and capacity are equal.
- Append to the nested view's exposed backing slice and verify the adjacent root/outer element is unchanged.
- Verify append does not change the stored view's length, capacity, or shared Identity access mode.
- Derive an empty view at an interior boundary and a second-level empty view; assert both have zero capacity and append cannot alter adjacent storage.

## Acceptance
- [x] Cover consecutive Identity-backed slices with non-zero offsets.
- [x] Cover append isolation for a non-empty nested view.
- [x] Cover nested empty-view zero capacity and append isolation.
- [x] Keep regression coverage in existing `object/object_test.go`; add no test file.
- [x] Static review confirms `Array.Slice` uses `a.values[start:end:end]`; no production change currently justified.
- [ ] Run focused and full Go tests locally.
- [x] Ignore CI results.

## Progress
- Test committed on `main`: `f5cc76f65074a2bceb90d04bf4f9534a7747479e`.
- Existing capacity tests cover ordinary Array/String sibling slices; this increment adds the missing nested Identity-backed capacity/append regression.
- Local Go execution remains pending.
