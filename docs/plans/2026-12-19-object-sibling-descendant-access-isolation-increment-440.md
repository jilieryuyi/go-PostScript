# Increment 440 — Sibling and descendant access isolation

## Goal
Lock down the local, creation-time access semantics of Array/String views. A restriction on one view must not silently rewrite the access state of its parent, siblings, or already-created descendants; newly-created descendants inherit the current access of their immediate source view.

## Changes
- Add TestCompositeSiblingAndDescendantAccessRestrictions to object/object_test.go.
- For Array and String, create a root, overlapping sibling views, and an existing descendant while access is ReadWrite.
- Restrict one view to ReadOnly and create a new descendant; verify the new descendant inherits ReadOnly.
- Tighten the restricted view further to NoAccess; verify it cannot create more views, while sibling and previously-created descendants retain their independent access snapshots.
- Verify root and sibling writes still flow through shared backing storage to the pre-existing descendant.
- Verify the ReadOnly descendant rejects writes and access elevation.
- No production code changes and no new test files.

## Checklist
- [x] Inspect existing composite access behavior and avoid duplicating earlier ancestor tests.
- [x] Add symmetric Array/String local restriction tests.
- [x] Verify new descendants inherit the immediate source view's current access.
- [x] Verify existing siblings and descendants retain independent access.
- [x] Verify backing-storage aliasing remains active across independent access states.
- [x] Keep tests centralized in object/object_test.go.
- [x] Archive this incremental plan.
- [ ] Update cumulative plan, status, and development log.
- [ ] Run gofmt, focused object tests, and go test ./...; not executed in this environment.
- [ ] Inspect push CI runs and logs; pending.

## Validation policy
Do not mark tests as passing without execution evidence. CI failures do not block development.
