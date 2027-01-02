# Increment 2299 — Nil-identity Array access-scope isolation

## Goal
Verify the documented legacy fallback for `ArrayViewForIdentity(values, nil)`: it creates an ordinary Array view without an identity-wide permission domain.

## Coverage
- Create multiple nil-identity views over the same backing slice.
- Confirm they share element storage but own distinct access states.
- Confirm ordinary child slices get independent access states.
- Verify restricting one child does not restrict its parent or sibling.
- Verify shared data mutations remain visible and rejected writes remain atomic.

## Acceptance
- [x] Nil-identity views do not set `sharedAccess`.
- [x] Separate calls produce independent access-state pointers.
- [x] Child-view restrictions remain local.
- [x] Backing-storage aliasing remains visible across views.
- [x] Keep coverage in existing `object/object_test.go`; no new test file.
- [ ] Run focused and full Go tests locally.
- [x] Ignore CI results.

## Progress
- Test committed on `main`: `890af8f5bcfe5d168dfa943f438b47a573c038e3`.
- Static review confirms the nil-identity branch returns an ordinary view with its own access state; no production change is indicated.
- Local Go execution remains pending.
