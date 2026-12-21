# Increment 1970 — Shared access state across composite aliases

## Scope
Close access-control gaps where a view is created before its parent composite is restricted. Ensure aliases and interval views observe subsequent restrictions instead of retaining a stale permission snapshot.

## Changes
- Introduce shared access-state storage for runtime arrays.
- Make Array.Slice views share the same access state as their parent while retaining their own slice bounds.
- Bind procedure Identity and procedure-backed ArrayView instances to one shared access state.
- Keep legacy procedures without an identity usable; their interval views receive an independent unrestricted state because no stable alias token exists.
- Add regressions proving procedure interval views and ordinary array slices observe later access restrictions.

## Progress
- [x] Add shared access state to runtime arrays.
- [x] Share access state between array slices and their parent.
- [x] Share access state between procedure identities and interval views.
- [x] Preserve getinterval compatibility for legacy procedures with nil identity.
- [x] Add grouped regressions in vm/vm_test.go.
- [ ] Review concurrent access expectations and nested alias semantics.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.
- [x] Initialize shared access state before slicing a zero-value runtime Array, with a regression for subsequent parent restriction.
