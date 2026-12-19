# Increment 870 — Verify BOS preflight failure state and cached Parse result

Date: 2026-12-19  
Branch: main  
Status: **Plan archived; implementation in progress**

## Goal
Verify that a BOS preflight error leaves Parser cursor/depth state stable, returns no partial Program, invokes no Resolver callbacks, and is cached consistently on repeated Parse calls.

## Plan
- [x] Archive this plan before implementation.
- [ ] Extend an existing grouped Parser Resolver regression with a malformed later BOS record after an earlier resolvable name.
- [ ] Assert the first failure returns nil Program and leaves cursor/depth at the pre-BOS state.
- [ ] Assert a second Parse returns the identical cached error and does not invoke Resolver callbacks.
- [ ] Preserve existing max-depth and shared-reference coverage; add no new test file.
- [ ] Update development plan, status, and log incrementally.
- [ ] Inspect latest CI jobs; do not block development on runner startup failures.
- [ ] Report runtime validation status without claiming unexecuted tests passed.

## Acceptance
- BOS preflight errors do not advance Parser cursor or leak composite depth.
- Repeated Parse calls return the cached error object without repeating callbacks.
- Resolver call count remains zero for malformed sequences.
